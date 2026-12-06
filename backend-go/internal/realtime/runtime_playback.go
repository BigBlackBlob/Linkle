package realtime

import (
	"context"
	"database/sql"
	"errors"
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"
	"time"

	mediasource "github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/media"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/google/uuid"
)

func (r *RoomRuntime) TogglePause(ctx context.Context, mutation ...ControlMutation) (ControlResult, error) {
	return r.TogglePauseAs(ctx, false, mutation...)
}

// TogglePauseAs accepts administrator authority from the authenticated session.
func (r *RoomRuntime) TogglePauseAs(ctx context.Context, admin bool, mutation ...ControlMutation) (ControlResult, error) {
	value, err := r.executeControl(ctx, "control.toggle-pause", 0, nil, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if !admin && runtime.state.PauseLocked && !runtime.state.Paused {
			return nil, ErrControlLocked
		}
		if runtime.state.CurrentMusic == nil {
			if len(runtime.queue) == 0 {
				return nil, ErrControlDenied
			}
			if err := runtime.advance(ctx); err != nil {
				return nil, err
			}
			return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
		}
		if err := runtime.mutateStateDirect(ctx, func(s *storesqlite.PlaybackState) {
			now := time.Now().UnixMilli()
			if !s.Paused {
				s.PositionAnchor = position(*s, now)
			}
			s.Paused = !s.Paused
			s.TimestampAnchor = now
			s.PositionUpdatedAt = now
		}); err != nil {
			return nil, err
		}
		runtime.sessionStateSince = time.Now()
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

func (r *RoomRuntime) ToggleShuffle(ctx context.Context, mutation ...ControlMutation) (ControlResult, error) {
	return r.ToggleShuffleAs(ctx, false, mutation...)
}

// ToggleShuffleAs allows administrators to bypass the room shuffle lock.
func (r *RoomRuntime) ToggleShuffleAs(ctx context.Context, admin bool, mutation ...ControlMutation) (ControlResult, error) {
	return r.mutateStateChecked(ctx, "control.toggle-shuffle", 0, nil, mutation, func(s storesqlite.PlaybackState) error {
		if !admin && s.ShuffleLocked {
			return ErrControlLocked
		}
		return nil
	}, func(s *storesqlite.PlaybackState) { s.Shuffle = !s.Shuffle })
}
func (r *RoomRuntime) Seek(ctx context.Context, requested int64, publicID string, _ bool, expectedEpoch *int64, mutation ...ControlMutation) (ControlResult, error) {
	return r.mutateStateChecked(WithControlActor(ctx, publicID), "control.seek", requested, expectedEpoch, mutation, func(s storesqlite.PlaybackState) error {
		if expectedEpoch != nil && *expectedEpoch != s.PlayEpoch {
			return ErrPreconditionFailed
		}
		if s.CurrentMusic == nil {
			return ErrControlDenied
		}
		return nil
	}, func(s *storesqlite.PlaybackState) {
		positionMS := max(0, requested)
		if s.CurrentMusic != nil && s.CurrentMusic.Duration > 0 {
			positionMS = min(positionMS, s.CurrentMusic.Duration)
		}
		s.PositionAnchor = positionMS
		s.TimestampAnchor = time.Now().UnixMilli()
		s.PositionUpdatedAt = s.TimestampAnchor
		s.PlayEpoch++
	})
}
func (r *RoomRuntime) Like(ctx context.Context, publicID string, expectedEpoch *int64, mutation ...ControlMutation) (ControlResult, error) {
	value, err := r.executeControl(ctx, "control.like", 0, expectedEpoch, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if expectedEpoch != nil && *expectedEpoch != runtime.state.PlayEpoch {
			return nil, ErrPreconditionFailed
		}
		if runtime.state.CurrentMusic == nil {
			return ControlResult{Committed: runtime.watermark()}, nil
		}
		if _, exists := runtime.state.LikedUserIDs[publicID]; exists {
			return ControlResult{Committed: runtime.watermark()}, nil
		}
		music := playedMusic(runtime.state.CurrentMusic)
		next := clonePlaybackState(runtime.state)
		if next.LikedUserIDs == nil {
			next.LikedUserIDs = map[string]struct{}{}
		}
		next.LikedUserIDs[publicID] = struct{}{}
		next.LikeMarkers = append(next.LikeMarkers, position(next, time.Now().UnixMilli()))
		next.StateVersion++
		next.LastPersistedAt = time.Now().UnixMilli()
		if err := runtime.realtimeRepo.CommitRoomLike(ctx, next, publicID, music, true); err != nil {
			return nil, err
		}
		runtime.state = next
		runtime.broadcastState()
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

// Unlike withdraws only the caller's like, so another member's stays. A client
// that never liked the track gets the same noop as a repeated like: canceling
// twice is as safe as liking twice.
func (r *RoomRuntime) Unlike(ctx context.Context, publicID string, expectedEpoch *int64, mutation ...ControlMutation) (ControlResult, error) {
	value, err := r.executeControl(ctx, "control.unlike", 0, expectedEpoch, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if expectedEpoch != nil && *expectedEpoch != runtime.state.PlayEpoch {
			return nil, ErrPreconditionFailed
		}
		if runtime.state.CurrentMusic == nil {
			return ControlResult{Committed: runtime.watermark()}, nil
		}
		if _, exists := runtime.state.LikedUserIDs[publicID]; !exists {
			return ControlResult{Committed: runtime.watermark()}, nil
		}
		music := playedMusic(runtime.state.CurrentMusic)
		next := clonePlaybackState(runtime.state)
		delete(next.LikedUserIDs, publicID)
		// LikeMarkers carries one entry per outstanding like without saying who
		// made which one, so the newest marker leaves with the newest like.
		if len(next.LikeMarkers) > 0 {
			next.LikeMarkers = next.LikeMarkers[:len(next.LikeMarkers)-1]
		}
		next.StateVersion++
		next.LastPersistedAt = time.Now().UnixMilli()
		if err := runtime.realtimeRepo.CommitRoomLike(ctx, next, publicID, music, false); err != nil {
			return nil, err
		}
		runtime.state = next
		runtime.broadcastState()
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

const (
	// A member's own liked list is one row of the existing `user_playlist` system
	// playlist table, the same one /api/me/liked-songs maintains for the web.
	LikedSongsSystemKey = storesqlite.LikedSongsSystemKey
	LikedSongsName      = storesqlite.LikedSongsName
)

func playedMusic(music *storesqlite.PlayableMusic) storesqlite.Music {
	return storesqlite.Music{ID: music.ID, Name: music.Name, Artists: slices.Clone(music.Artists), Duration: music.Duration, Platform: music.Platform, CoverURL: music.CoverURL}
}

// EnsureLikedSongs returns the member's own liked list, creating it on first use.
func (r *RoomRuntime) EnsureLikedSongs(ctx context.Context, publicID string) (storesqlite.Playlist, error) {
	playlist, err := r.playlistRepo.FindSystemPlaylist(ctx, publicID, LikedSongsSystemKey)
	if err == nil {
		return *playlist, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return storesqlite.Playlist{}, err
	}
	return r.playlistRepo.CreateSystemPlaylist(ctx, publicID, LikedSongsName, LikedSongsSystemKey)
}

func (r *RoomRuntime) Next(ctx context.Context, mutation ...ControlMutation) (ControlResult, error) {
	return r.NextAs(ctx, "", true, mutation...)
}

// NextAs lets an administrator skip any track while a DJ can skip only the
// track they enqueued. Authorization runs inside the room actor against its
// current committed playback state.
func (r *RoomRuntime) NextAs(ctx context.Context, publicID string, admin bool, mutation ...ControlMutation) (ControlResult, error) {
	return r.NextFor(ctx, publicID, admin, nil, "", mutation...)
}

func (r *RoomRuntime) NextFor(ctx context.Context, publicID string, admin bool, epoch *int64, queueID string, mutation ...ControlMutation) (ControlResult, error) {
	value, err := r.executeControl(ctx, "control.next", 0, epoch, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if epoch != nil && (*epoch != runtime.state.PlayEpoch || queueID != runtime.currentQueueID) {
			return ControlResult{Committed: runtime.watermark()}, nil
		}
		if !admin && (runtime.state.CurrentEnqueuerID == nil || *runtime.state.CurrentEnqueuerID != publicID) {
			return nil, ErrForbidden
		}
		if !admin && runtime.state.SkipLocked {
			return nil, ErrControlLocked
		}
		if err := runtime.advance(ctx); err != nil {
			return nil, err
		}
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

// Previous replays the newest not-yet-walked-back history entry without
// touching the queue. Walking back is reset by any advance (next or natural
// end), which starts taking from the queue again; the walked-past entries
// remain reachable as history. Shuffle only affects advance's queue pick.
func (r *RoomRuntime) Previous(ctx context.Context, expectedEpoch *int64, mutation ...ControlMutation) (ControlResult, error) {
	return r.PreviousAs(ctx, false, expectedEpoch, mutation...)
}

// PreviousAs allows administrators to bypass skip locks; epoch checks still apply.
func (r *RoomRuntime) PreviousAs(ctx context.Context, admin bool, expectedEpoch *int64, mutation ...ControlMutation) (ControlResult, error) {
	return r.PreviousFor(ctx, admin, expectedEpoch, "", mutation...)
}

func (r *RoomRuntime) PreviousFor(ctx context.Context, admin bool, expectedEpoch *int64, queueID string, mutation ...ControlMutation) (ControlResult, error) {
	value, err := r.executeControl(ctx, "control.previous", 0, expectedEpoch, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if expectedEpoch != nil && (*expectedEpoch != runtime.state.PlayEpoch || (queueID != "" && queueID != runtime.currentQueueID)) {
			return nil, ErrPreconditionFailed
		}
		if !admin && runtime.state.SkipLocked {
			return nil, ErrControlLocked
		}
		if runtime.state.CurrentMusic == nil {
			return nil, ErrControlDenied
		}
		if runtime.historyCursor() == 0 {
			return nil, ErrNoHistory
		}
		entry := runtime.history[runtime.historySkipped]
		if err := runtime.mutateStateDirect(ctx, func(s *storesqlite.PlaybackState) {
			now := time.Now().UnixMilli()
			s.CurrentMusic = runtime.startingMusic(entry.Music)
			s.CurrentEnqueuerID = entry.EnqueuerPublicID
			s.CurrentEnqueuerName = nil
			s.Paused = false
			s.PositionAnchor = 0
			s.TimestampAnchor = now
			s.PositionUpdatedAt = now
			s.PlayEpoch++
			s.LikedUserIDs = map[string]struct{}{}
			s.LikeMarkers = []int64{}
		}); err != nil {
			return nil, err
		}
		runtime.historySkipped++
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

func (r *RoomRuntime) TogglePauseFor(ctx context.Context, admin bool, context PlaybackContext, mutation ...ControlMutation) (ControlResult, error) {
	return r.mutateStateChecked(ctx, "control.toggle-pause", context.PositionMS, &context.PlayEpoch, mutation, func(s storesqlite.PlaybackState) error {
		if context.PlayEpoch != r.state.PlayEpoch {
			return ErrPreconditionFailed
		}
		if context.QueueID != r.currentQueueID {
			return ErrPreconditionFailed
		}
		if !admin && s.PauseLocked && !s.Paused {
			return ErrControlLocked
		}
		if s.CurrentMusic == nil {
			return ErrControlDenied
		}
		return nil
	}, func(s *storesqlite.PlaybackState) {
		now := time.Now().UnixMilli()
		if !s.Paused {
			s.PositionAnchor = r.currentPosition(now)
		}
		s.Paused = !s.Paused
		s.TimestampAnchor = now
		s.PositionUpdatedAt = now
	})
}

func (r *RoomRuntime) SeekFor(ctx context.Context, requested int64, admin bool, context PlaybackContext, mutation ...ControlMutation) (ControlResult, error) {
	return r.mutateStateChecked(ctx, "control.seek", requested, &context.PlayEpoch, mutation, func(s storesqlite.PlaybackState) error {
		if context.PlayEpoch != r.state.PlayEpoch {
			return ErrPreconditionFailed
		}
		if context.QueueID != r.currentQueueID {
			return ErrPreconditionFailed
		}
		if s.CurrentMusic == nil {
			return ErrControlDenied
		}
		return nil
	}, func(s *storesqlite.PlaybackState) {
		positionMS := max(0, requested)
		if s.CurrentMusic != nil && s.CurrentMusic.Duration > 0 {
			positionMS = min(positionMS, s.CurrentMusic.Duration)
		}
		s.PositionAnchor = positionMS
		s.TimestampAnchor = time.Now().UnixMilli()
		s.PositionUpdatedAt = s.TimestampAnchor
		// Every seek bumps the epoch so every client re-seeks. Admin status only
		// decides whether a locked control is allowed, not whether the jump is real.
		s.PlayEpoch++
	})
}

func (r *RoomRuntime) historyCursor() int {
	return max(0, len(r.history)-r.historySkipped)
}

func (r *RoomRuntime) advance(ctx context.Context) error {
	nextQueue := slices.Clone(r.queue)
	nextState := clonePlaybackState(r.state)
	nextQueueID, nextSessionState := "", "ended"
	var history *storesqlite.HistoryEntry
	removed := []string{}
	if r.state.CurrentMusic != nil {
		music := storesqlite.Music{ID: r.state.CurrentMusic.ID, Name: r.state.CurrentMusic.Name, Artists: r.state.CurrentMusic.Artists, Duration: r.state.CurrentMusic.Duration, Platform: r.state.CurrentMusic.Platform, CoverURL: r.state.CurrentMusic.CoverURL}
		history = &storesqlite.HistoryEntry{ID: uuid.NewString(), RoomID: r.roomID, Music: music, EnqueuerPublicID: r.state.CurrentEnqueuerID, PlayedAt: time.Now().UnixMilli()}
	}
	if len(nextQueue) == 0 {
		nextState.CurrentMusic = nil
		nextState.CurrentEnqueuerID = nil
		nextState.CurrentEnqueuerName = nil
		nextState.Paused = true
	} else {
		item := takeNext(&nextState, &nextQueue)
		nextQueueID, nextSessionState = item.QueueID, "ready"
		removed = append(removed, item.QueueID)
		nextState.CurrentMusic = r.startingMusic(item.Music)
		nextState.CurrentEnqueuerID = &item.EnqueuedBy.PublicID
		nextState.CurrentEnqueuerName = &item.EnqueuedBy.Name
		nextState.Paused = false
		nextState.PlayEpoch++
	}
	now := time.Now().UnixMilli()
	nextState.PositionAnchor = 0
	nextState.TimestampAnchor = now
	nextState.PositionUpdatedAt = now
	// Likes are statements about the track that was playing, so a new track starts
	// with an empty set; without this the heart never goes out and `likedUserIds`
	// keeps answering "someone liked something this session".
	nextState.LikedUserIDs = map[string]struct{}{}
	nextState.LikeMarkers = []int64{}
	nextState.StateVersion++
	nextState.LastPersistedAt = now
	if err := r.realtimeRepo.CommitRoomState(ctx, r.roomID, nextQueue, nextState, history); err != nil {
		r.advancePending = false
		return err
	}
	r.queue = nextQueue
	r.state = nextState
	r.currentQueueID, r.sessionState = nextQueueID, nextSessionState
	r.sessionStateSince = time.Now()
	r.clockOwner = ""
	r.advancePending = false
	if history != nil {
		r.history = append([]storesqlite.HistoryEntry{*history}, r.history...)
		if len(r.history) > r.limits.HistorySize {
			r.history = r.history[:r.limits.HistorySize]
		}
	}
	r.historySkipped = 0
	r.queueVersion++
	r.broadcast("queue.patch", map[string]any{"operation": "remove", "queueEpoch": r.controlScope, "queueVersion": r.queueVersion, "queueIds": removed})
	r.broadcastState()
	r.logEvent("playback.advanced", r.currentQueueID, "applied", "", nil)
	return nil
}

func (r *RoomRuntime) mutateStateChecked(ctx context.Context, kind string, positionMS int64, expectedEpoch *int64, mutation []ControlMutation, check func(storesqlite.PlaybackState) error, mutate func(*storesqlite.PlaybackState)) (ControlResult, error) {
	value, err := r.executeControl(ctx, kind, positionMS, expectedEpoch, mutation, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if check != nil {
			if checkErr := check(runtime.state); checkErr != nil {
				return nil, checkErr
			}
		}
		if err := runtime.mutateStateDirect(ctx, mutate); err != nil {
			return nil, err
		}
		return ControlResult{Applied: true, Committed: runtime.watermark()}, nil
	})
	if err != nil {
		return controlResultValue(value), err
	}
	return value.(ControlResult), nil
}

func (r *RoomRuntime) mutateStateDirect(ctx context.Context, mutate func(*storesqlite.PlaybackState)) error {
	nextState := clonePlaybackState(r.state)
	mutate(&nextState)
	now := time.Now().UnixMilli()
	nextState.StateVersion++
	nextState.LastPersistedAt = now
	if err := r.stateRepo.Upsert(ctx, nextState); err != nil {
		return err
	}
	r.state = nextState
	r.broadcastState()
	return nil
}

func (r *RoomRuntime) watermark() *CommittedWatermark {
	return &CommittedWatermark{StateVersion: r.state.StateVersion, PlayEpoch: r.state.PlayEpoch, QueueVersion: r.queueVersion}
}

func consumedQueueIDs(id string) []string {
	if id == "" {
		return []string{}
	}
	return []string{id}
}

// startFirst returns the queue ID consumed when starting an idle player.
func (r *RoomRuntime) startFirst(state *storesqlite.PlaybackState, queue *[]storesqlite.QueueItem) string {
	if state.CurrentMusic != nil || len(*queue) == 0 {
		return ""
	}
	item := takeNext(state, queue)
	now := time.Now().UnixMilli()
	state.CurrentMusic = r.startingMusic(item.Music)
	state.CurrentEnqueuerID = &item.EnqueuedBy.PublicID
	state.CurrentEnqueuerName = &item.EnqueuedBy.Name
	state.Paused = false
	state.PositionAnchor = 0
	state.TimestampAnchor = now
	state.PositionUpdatedAt = now
	state.PlayEpoch++
	state.LikedUserIDs = map[string]struct{}{}
	state.LikeMarkers = []int64{}
	state.StateVersion++
	state.LastPersistedAt = now
	return item.QueueID
}

// takeNext consumes explicit priority before shuffle while preserving the
// visible order of the remaining queue.
func takeNext(state *storesqlite.PlaybackState, queue *[]storesqlite.QueueItem) storesqlite.QueueItem {
	index, priority := prioritizedTrack(*queue)
	if priority == 0 && state.Shuffle {
		index = rand.IntN(len(*queue))
	}
	item := (*queue)[index]
	*queue = slices.Delete(*queue, index, index+1)
	return item
}

func prioritizedTrack(queue []storesqlite.QueueItem) (index int, priority int64) {
	for i, item := range queue {
		if item.PlaybackPriority > priority {
			index, priority = i, item.PlaybackPriority
		}
	}
	return index, priority
}

func (r *RoomRuntime) startingMusic(music storesqlite.Music) *storesqlite.PlayableMusic {
	track := playableMusic(music)
	if track.Platform == "youtube" && track.PreferredStream != mediasource.PreferredStreamVideo && r.youtubeReady != nil && r.youtubeReady(track.ID) {
		track.PlayerType = "audio"
		track.URL = "/api/youtube/stream/" + url.PathEscape(track.ID)
	}
	// A cached SoundCloud track plays through the host, which supports seeking.
	// Tracks that are not cached keep using the widget.
	if track.Platform == "soundcloud" {
		if r.soundCloudReady != nil && r.soundCloudReady(track.ID) {
			track.PlayerType = "audio"
			track.URL = "/api/soundcloud/stream/" + url.PathEscape(track.ID)
			track.EmbedID = ""
		} else {
			// The session cache may have expired or been wiped, so the widget
			// remains the only engine that can play the track.
			track.PlayerType = "soundcloud-widget"
			track.URL = ""
			track.EmbedID = track.ID
		}
	}
	return track
}

// refreshCurrentEngine re-derives the playback engine of the current track.
// A restored room may still name a host stream whose session cache has since
// expired, so the engine must follow the cache rather than the stored value.
func (r *RoomRuntime) refreshCurrentEngine() {
	if r.state.CurrentMusic == nil {
		return
	}
	if r.state.CurrentMusic.Platform != "soundcloud" {
		return
	}
	if r.soundCloudReady != nil && r.soundCloudReady(r.state.CurrentMusic.ID) {
		r.state.CurrentMusic.PlayerType = "audio"
		r.state.CurrentMusic.URL = "/api/soundcloud/stream/" + url.PathEscape(r.state.CurrentMusic.ID)
		r.state.CurrentMusic.EmbedID = ""
		return
	}
	r.state.CurrentMusic.PlayerType = "soundcloud-widget"
	r.state.CurrentMusic.URL = ""
	r.state.CurrentMusic.EmbedID = r.state.CurrentMusic.ID
}

func playableMusic(music storesqlite.Music) *storesqlite.PlayableMusic {
	escapedID := url.PathEscape(music.ID)
	streamURL := ""
	switch {
	case music.Platform == "netease":
		streamURL = "/api/netease/stream/" + escapedID
	case music.Platform == "bilibili":
		streamURL = "/api/bilibili/stream/" + escapedID
	case music.Platform == "local":
		streamURL = "/api/local/media/" + escapedID
	case music.Platform == "navidrome":
		streamURL = "/api/navidrome/stream/" + escapedID
	case strings.HasPrefix(music.Platform, "subsonic-"):
		sourceAndRoom := strings.TrimPrefix(music.Platform, "subsonic-")
		sourceID, roomID, found := strings.Cut(sourceAndRoom, "@")
		if found && sourceID != "" && roomID != "" {
			streamURL = "/api/subsonic/" + url.PathEscape(roomID) + "/" + url.PathEscape(sourceID) + "/stream/" + escapedID
		} else if sourceID != "" {
			streamURL = "/api/subsonic/" + url.PathEscape(sourceID) + "/stream/" + escapedID
		}
	}
	playerType := music.PlayerType
	embedID := music.EmbedID
	videoURL := ""
	switch {
	case music.Platform == "youtube":
		if music.PreferredStream == mediasource.PreferredStreamVideo {
			playerType, embedID = "video-embed", music.ID
		} else {
			playerType, embedID = "youtube-embed", music.ID
		}
	case music.Platform == "bilibili" && music.PreferredStream == mediasource.PreferredStreamVideo:
		// Bilibili splits picture and sound into separate DASH tracks, so the
		// video track carries no sound of its own. The audio track keeps
		// playing under the native audio engine, and the picture rides
		// alongside it in a plain <video> element.
		playerType = "native-video"
		videoURL = "/api/bilibili/video/" + escapedID
	case playerType == "" && music.Platform == "soundcloud":
		playerType, embedID = "soundcloud-widget", music.ID
	}
	// The embed engines carry their own media, so they need no host URL.
	// native-video is deliberately absent: it plays alongside the audio
	// track, which keeps the host URL.
	if playerType == "youtube-embed" || playerType == "video-embed" || playerType == "soundcloud-widget" {
		streamURL = ""
	}
	kind := music.Kind
	if kind == "" {
		kind = mediasource.DeriveKind(music.Platform)
	}
	return &storesqlite.PlayableMusic{ID: music.ID, Name: music.Name, Artists: slices.Clone(music.Artists), Duration: music.Duration, Platform: music.Platform, URL: streamURL, VideoURL: videoURL, CoverURL: music.CoverURL, Kind: kind, PreferredStream: music.PreferredStream, PlayerType: playerType, EmbedID: embedID}
}

func clonePlaybackState(state storesqlite.PlaybackState) storesqlite.PlaybackState {
	clone := state
	if state.CurrentMusic != nil {
		music := *state.CurrentMusic
		music.Artists = slices.Clone(state.CurrentMusic.Artists)
		clone.CurrentMusic = &music
	}
	clone.LikedUserIDs = map[string]struct{}{}
	for id := range state.LikedUserIDs {
		clone.LikedUserIDs[id] = struct{}{}
	}
	clone.LikeMarkers = slices.Clone(state.LikeMarkers)
	return clone
}

func position(state storesqlite.PlaybackState, now int64) int64 {
	if state.Paused || state.CurrentMusic == nil {
		return max(0, state.PositionAnchor)
	}
	return max(0, state.PositionAnchor+now-state.TimestampAnchor)
}
func (r *RoomRuntime) currentPosition(now int64) int64 {
	if r.sessionState == "ready" || r.sessionState == "stalled" || r.sessionState == "resolving" {
		return max(0, r.state.PositionAnchor)
	}
	return position(r.state, now)
}
