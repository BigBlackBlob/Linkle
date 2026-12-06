package realtime

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/google/uuid"
)

func (r *RoomRuntime) Enqueue(ctx context.Context, session account.Session, music storesqlite.Music, mutationID string) (storesqlite.QueueItem, error) {
	value, err := r.executeQueue(ctx, mutationID, []any{"enqueue", session.PublicID, music.Platform, music.ID}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		item := storesqlite.QueueItem{QueueID: uuid.NewString(), Music: music, EnqueuedBy: storesqlite.UserSummary{PublicID: session.PublicID, Name: session.DisplayName, Guest: session.Guest}, Status: "PENDING"}
		next := append(slices.Clone(runtime.queue), item)
		nextState := clonePlaybackState(runtime.state)
		startedID := runtime.startFirst(&nextState, &next)
		started := startedID != ""
		if err := runtime.checkQueueCapacity(session.PublicID, next); err != nil {
			return nil, err
		}
		if started {
			if err := runtime.realtimeRepo.CommitRoomState(ctx, runtime.roomID, next, nextState, nil); err != nil {
				return nil, err
			}
		} else if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		if started {
			runtime.currentQueueID = startedID
			runtime.sessionState = "ready"
			runtime.sessionStateSince = time.Now()
			runtime.clockOwner = ""
		}
		runtime.queue = next
		runtime.state = nextState
		runtime.queueVersion++
		if started {
			runtime.prepareStartedYouTube()
			runtime.prepareStartedSoundCloud()
		}
		pending := []storesqlite.QueueItem{item}
		if item.QueueID == startedID {
			pending = []storesqlite.QueueItem{}
		}
		runtime.broadcast("queue.patch", map[string]any{"operation": "append", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "items": pending, "queueIds": consumedQueueIDs(startedID)})
		runtime.broadcastState()
		return item, nil
	})
	if err != nil {
		return storesqlite.QueueItem{}, err
	}
	return value.(storesqlite.QueueItem), nil
}

// EnqueueMany admits a whole batch or rejects it without changes. Collection
// identifies the authorized source request so metadata and playlist edits do not
// turn an identical retry into a new mutation.
func (r *RoomRuntime) EnqueueMany(ctx context.Context, session account.Session, musics []storesqlite.Music, mutationID string, collection ...string) ([]storesqlite.QueueItem, error) {
	fingerprint := []any{"enqueue-many", session.PublicID, musics}
	if len(collection) > 0 {
		fingerprint = []any{"enqueue-collection", session.PublicID, collection}
	}
	value, err := r.executeQueue(ctx, mutationID, fingerprint, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if len(musics) == 0 {
			return nil, errors.New("playlist is empty")
		}
		items := make([]storesqlite.QueueItem, 0, len(musics))
		for _, music := range musics {
			items = append(items, storesqlite.QueueItem{QueueID: uuid.NewString(), Music: music, EnqueuedBy: storesqlite.UserSummary{PublicID: session.PublicID, Name: session.DisplayName, Guest: session.Guest}, Status: "PENDING"})
		}
		next := append(slices.Clone(runtime.queue), items...)
		nextState := clonePlaybackState(runtime.state)
		startedID := runtime.startFirst(&nextState, &next)
		started := startedID != ""
		if err := runtime.checkQueueCapacity(session.PublicID, next); err != nil {
			return nil, err
		}
		if started {
			if err := runtime.realtimeRepo.CommitRoomState(ctx, runtime.roomID, next, nextState, nil); err != nil {
				return nil, err
			}
		} else if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		if started {
			runtime.currentQueueID = startedID
			runtime.sessionState = "ready"
			runtime.sessionStateSince = time.Now()
			runtime.clockOwner = ""
		}
		runtime.queue = next
		runtime.state = nextState
		runtime.queueVersion++
		if started {
			runtime.prepareStartedYouTube()
			runtime.prepareStartedSoundCloud()
		}
		pending := slices.DeleteFunc(slices.Clone(items), func(item storesqlite.QueueItem) bool { return item.QueueID == startedID })
		runtime.broadcast("queue.patch", map[string]any{"operation": "append", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "items": pending, "queueIds": consumedQueueIDs(startedID)})
		runtime.broadcastState()
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	return value.([]storesqlite.QueueItem), nil
}

func (r *RoomRuntime) Remove(ctx context.Context, ids []string, mutationID string) error {
	_, err := r.executeQueue(ctx, mutationID, []any{"remove", ids}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		remove := map[string]struct{}{}
		for _, id := range ids {
			remove[id] = struct{}{}
		}
		next := slices.DeleteFunc(slices.Clone(runtime.queue), func(item storesqlite.QueueItem) bool { _, ok := remove[item.QueueID]; return ok })
		if len(next) == len(runtime.queue) {
			return nil, ErrStaleQueue
		}
		if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "remove", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queueIds": ids})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) Top(ctx context.Context, ids []string, mutationID string) error {
	_, err := r.executeQueue(ctx, mutationID, []any{"top", ids}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		selected := []storesqlite.QueueItem{}
		rest := []storesqlite.QueueItem{}
		wanted := map[string]struct{}{}
		for _, id := range ids {
			wanted[id] = struct{}{}
		}
		for _, item := range runtime.queue {
			if _, ok := wanted[item.QueueID]; ok {
				selected = append(selected, item)
			} else {
				rest = append(rest, item)
			}
		}
		if len(selected) == 0 {
			return nil, ErrStaleQueue
		}
		var priority int64
		for _, item := range runtime.queue {
			priority = max(priority, item.PlaybackPriority)
		}
		for i := range selected {
			selected[i].PlaybackPriority = priority + int64(len(selected)-i)
		}
		next := append(selected, rest...)
		if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "snapshot", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queue": next})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) Reorder(ctx context.Context, oldIndex, newIndex int, mutationID string) error {
	_, err := r.executeQueue(ctx, mutationID, []any{"reorder", oldIndex, newIndex}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if oldIndex < 0 || oldIndex >= len(runtime.queue) || newIndex < 0 || newIndex >= len(runtime.queue) {
			return nil, ErrStaleQueue
		}
		next := slices.Clone(runtime.queue)
		item := next[oldIndex]
		next = slices.Delete(next, oldIndex, oldIndex+1)
		next = slices.Insert(next, newIndex, item)
		if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "snapshot", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queue": next})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) ReorderByID(ctx context.Context, queueID, targetQueueID, placement, mutationID string) error {
	_, err := r.executeQueue(ctx, mutationID, []any{"reorder-id", queueID, targetQueueID, placement}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if queueID == "" || targetQueueID == "" || queueID == targetQueueID {
			return nil, ErrStaleQueue
		}
		oldIndex, targetIndex := -1, -1
		for index, item := range runtime.queue {
			if item.QueueID == queueID {
				oldIndex = index
			}
			if item.QueueID == targetQueueID {
				targetIndex = index
			}
		}
		if oldIndex < 0 || targetIndex < 0 {
			return nil, ErrStaleQueue
		}
		next := slices.Clone(runtime.queue)
		item := next[oldIndex]
		next = slices.Delete(next, oldIndex, oldIndex+1)
		if oldIndex < targetIndex {
			targetIndex--
		}
		insertIndex := targetIndex
		if strings.EqualFold(placement, "after") {
			insertIndex++
		}
		insertIndex = min(max(0, insertIndex), len(next))
		if insertIndex == oldIndex {
			return nil, ErrStaleQueue
		}
		next = slices.Insert(next, insertIndex, item)
		if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "move", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queueId": queueID, "targetQueueId": targetQueueID, "position": placement})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) Clear(ctx context.Context, mutationID string) error {
	_, err := r.executeQueue(ctx, mutationID, []any{"clear"}, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if len(runtime.queue) == 0 {
			return nil, ErrStaleQueue
		}
		next := []storesqlite.QueueItem{}
		if err := runtime.queueRepo.SynchronizeQueue(ctx, runtime.roomID, next); err != nil {
			return nil, err
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "clear", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queue": next})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

// ReloadQueue replaces the runtime queue with the persisted one. The queue version only moves
// forward: clients treat a version of zero or less as invalid, so it is never rewritten.
func (r *RoomRuntime) ReloadQueue(ctx context.Context, removedTrackID string) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		next, err := runtime.queueRepo.LoadQueue(ctx, runtime.roomID)
		if err != nil {
			return nil, err
		}
		if removedTrackID != "" {
			history := make([]storesqlite.HistoryEntry, 0, len(runtime.history))
			skipped := 0
			for index, entry := range runtime.history {
				if entry.Music.Platform == "local" && entry.Music.ID == removedTrackID {
					continue
				}
				history = append(history, entry)
				if index < runtime.historySkipped {
					skipped++
				}
			}
			runtime.history, runtime.historySkipped = history, skipped
		}
		if removedTrackID != "" && runtime.isCurrentTrack(removedTrackID) {
			return nil, runtime.dropCurrentTrack(ctx, next)
		}
		runtime.queue = next
		runtime.queueVersion++
		runtime.broadcast("queue.patch", map[string]any{"operation": "snapshot", "queueEpoch": runtime.controlScope, "queueVersion": runtime.queueVersion, "queue": next})
		runtime.broadcastState()
		return nil, nil
	})
	return err
}

// isCurrentTrack reports whether the named local track is the room's current music.
func (r *RoomRuntime) isCurrentTrack(trackID string) bool {
	current := r.state.CurrentMusic
	return current != nil && current.Platform == "local" && current.ID == trackID
}

// dropCurrentTrack forgets a current track whose file is gone and starts the next queued item. Queue
// and playback state land in one write, and no history entry is written for the removed track: the
// point of the reload is that a deleted row is never referenced again.
func (r *RoomRuntime) dropCurrentTrack(ctx context.Context, queue []storesqlite.QueueItem) error {
	nextQueue := slices.Clone(queue)
	nextState := clonePlaybackState(r.state)
	nextQueueID := ""
	nextState.CurrentMusic = nil
	nextState.CurrentEnqueuerID = nil
	nextState.CurrentEnqueuerName = nil
	nextState.LikedUserIDs = map[string]struct{}{}
	nextState.LikeMarkers = []int64{}
	// A removal ignores shuffle but still honors explicitly prioritized tracks.
	skipShuffle := nextState.Shuffle
	nextState.Shuffle = false
	if len(nextQueue) > 0 {
		item := takeNext(&nextState, &nextQueue)
		nextQueueID = item.QueueID
		nextState.CurrentMusic = r.startingMusic(item.Music)
		nextState.CurrentEnqueuerID = &item.EnqueuedBy.PublicID
		nextState.CurrentEnqueuerName = &item.EnqueuedBy.Name
		nextState.Paused = false
		nextState.PlayEpoch++
	} else {
		nextState.Paused = true
	}
	nextState.Shuffle = skipShuffle
	now := time.Now().UnixMilli()
	nextState.PositionAnchor = 0
	nextState.TimestampAnchor = now
	nextState.PositionUpdatedAt = now
	nextState.StateVersion++
	nextState.LastPersistedAt = now
	if err := r.realtimeRepo.CommitRoomState(ctx, r.roomID, nextQueue, nextState, nil); err != nil {
		return err
	}
	r.queue = nextQueue
	r.state = nextState
	if nextQueueID != "" && nextState.CurrentMusic != nil {
		r.currentQueueID = nextQueueID
		r.sessionState = "ready"
		r.sessionStateSince = time.Now()
		r.clockOwner = ""
	} else {
		r.currentQueueID = ""
		r.sessionState = "ended"
		r.sessionStateSince = time.Now()
		r.clockOwner = ""
	}
	r.queueVersion++
	r.broadcast("queue.patch", map[string]any{"operation": "snapshot", "queueEpoch": r.controlScope, "queueVersion": r.queueVersion, "queue": nextQueue})
	r.broadcastState()
	return nil
}

type clientQueueItem struct {
	PlaybackPriority int64                      `json:"playbackPriority,omitempty"`
	QueueID          string                     `json:"queueId"`
	Music            *storesqlite.PlayableMusic `json:"music"`
	EnqueuedBy       storesqlite.UserSummary    `json:"enqueuedBy"`
	Status           string                     `json:"status"`
}

func clientQueue(queue []storesqlite.QueueItem) []clientQueueItem {
	items := make([]clientQueueItem, len(queue))
	for index, item := range queue {
		items[index] = clientQueueItem{PlaybackPriority: item.PlaybackPriority, QueueID: item.QueueID, Music: playableMusic(item.Music), EnqueuedBy: item.EnqueuedBy, Status: item.Status}
	}
	return items
}
