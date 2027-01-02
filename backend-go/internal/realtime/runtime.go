package realtime

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/google/uuid"
)

var (
	ErrCommandQueueFull   = errors.New("room command queue is full")
	ErrStaleQueue         = errors.New("stale queue mutation")
	ErrControlLocked      = errors.New("playback control is locked")
	ErrControlDenied      = errors.New("playback control is denied")
	ErrForbidden          = errors.New("room operation is forbidden")
	ErrSeekForbidden      = errors.New("playback seek is forbidden")
	ErrPreconditionFailed = errors.New("playback precondition failed")
	ErrNoHistory          = errors.New("no playback history available")
)

const (
	endedToleranceMS = int64(3000)
	fallbackGraceMS  = int64(5000)
	readyGrace       = 8000 * time.Millisecond
	stallGrace       = 15000 * time.Millisecond
)

type Broadcaster interface {
	BroadcastRoom(string, string, any)
	BroadcastAll(string, any)
}

type CommittedWatermark struct {
	StateVersion int64
	PlayEpoch    int64
	QueueVersion int64
}

// ControlResult.Committed captures the accepted state inside the serial command,
// after persistence for applied mutations or without mutation for a noop.
type ControlResult struct {
	Applied    bool
	Committed  *CommittedWatermark
	MutationID string
	Replayed   bool
}

type Manager struct {
	store          *storesqlite.Store
	queueSize      int
	timeout        time.Duration
	idle           time.Duration
	broadcaster    Broadcaster
	mu             sync.Mutex
	runtimes       map[string]*RoomRuntime
	loading        map[string]*roomLoad
	closed         bool
	limits         QueueLimits
	chat           *chatPolicy
	preResolve     func(context.Context, storesqlite.Music)
	youtubeReady   func(string) bool
	prepareYouTube func(context.Context, string)
	// soundCloudReady reports whether a SoundCloud track is already cached
	// locally, and prepareSoundCloud warms that cache for the next track.
	soundCloudReady   func(string) bool
	prepareSoundCloud func(context.Context, string)
	verifyStream      func(context.Context, storesqlite.Music) error
}

// SetYouTubeCache installs the local readiness check and nonblocking cache submission.
// Configure it before loading rooms.
func (m *Manager) SetYouTubeCache(ready func(string) bool, prepare func(context.Context, string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.youtubeReady, m.prepareYouTube = ready, prepare
}

// SetSoundCloudCache installs the readiness check and cache submission for
// SoundCloud tracks. Configure it before loading rooms.
func (m *Manager) SetSoundCloudCache(ready func(string) bool, prepare func(context.Context, string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.soundCloudReady, m.prepareSoundCloud = ready, prepare
}

// SetPreResolver installs best-effort media preparation for the next queued track.
// It must be configured before rooms are loaded.
func (m *Manager) SetPreResolver(resolve func(context.Context, storesqlite.Music)) {
	m.mu.Lock()
	m.preResolve = resolve
	m.mu.Unlock()
}

// SetStreamVerifier installs the platform resolver used to verify client failure claims.
func (m *Manager) SetStreamVerifier(verify func(context.Context, storesqlite.Music) error) {
	m.mu.Lock()
	m.verifyStream = verify
	m.mu.Unlock()
}

func NewManager(store *storesqlite.Store, queueSize int, timeout, idle time.Duration, broadcaster Broadcaster, limits ...QueueLimits) *Manager {
	queueLimits := QueueLimits{MaxSize: 1000, MaxUserSongs: 100, HistorySize: 50}
	if len(limits) > 0 {
		queueLimits = limits[0]
	}
	return &Manager{chat: newChatPolicy(ChatLimits{MinInterval: time.Second, MaxHistorySize: 1000, MaxMessageLength: 200}), limits: queueLimits, store: store, queueSize: max(1, queueSize), timeout: timeout, idle: idle, broadcaster: broadcaster, runtimes: map[string]*RoomRuntime{}, loading: map[string]*roomLoad{}}
}

type roomLoad struct {
	done   chan struct{}
	err    error
	cancel context.CancelFunc
}

func (m *Manager) Room(ctx context.Context, roomID string) (*RoomRuntime, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Cached runtimes must obey the same admission check as a new load. Keep
	// this read outside the manager lock so other rooms remain independent.
	var active bool
	if err := m.store.Reader().QueryRowContext(ctx, "select exists(select 1 from room where id=? and deleted_at is null)", roomID).Scan(&active); err != nil {
		return nil, err
	}
	if !active {
		return nil, storesqlite.ErrRoomGone
	}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		m.mu.Lock()
		if m.closed {
			m.mu.Unlock()
			return nil, context.Canceled
		}
		if rt := m.runtimes[roomID]; rt != nil && rt.ctx.Err() == nil {
			m.mu.Unlock()
			return rt, nil
		}
		if load := m.loading[roomID]; load != nil {
			m.mu.Unlock()
			select {
			case <-load.done:
				if load.err != nil {
					return nil, load.err
				}
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), m.timeout)
		load := &roomLoad{done: make(chan struct{}), cancel: cancel}
		m.loading[roomID] = load
		m.mu.Unlock()
		var active bool
		err := m.store.Reader().QueryRowContext(loadCtx, "select exists(select 1 from room where id=? and deleted_at is null)", roomID).Scan(&active)
		if err == nil && !active {
			err = storesqlite.ErrRoomGone
		}
		var rt *RoomRuntime
		if err == nil {
			rt, err = newRoomRuntime(loadCtx, m.store, roomID, m.queueSize, m.timeout, m.idle, m.broadcaster, m.release, m.limits, m.chat)
			if rt != nil {
				rt.preResolve = m.preResolve
				rt.youtubeReady, rt.prepareYouTube = m.youtubeReady, m.prepareYouTube
				rt.soundCloudReady, rt.prepareSoundCloud = m.soundCloudReady, m.prepareSoundCloud
				rt.verifyStream = m.verifyStream
				// A restored track may point at a host stream whose session
				// cache no longer holds the audio, so its engine is derived
				// again from the cache instead of the persisted value.
				rt.refreshCurrentEngine()
				rt.prepareNextYouTube()
				rt.prepareNextSoundCloud()
				go rt.loop()
			}
		}
		m.mu.Lock()
		if err == nil && (m.closed || loadCtx.Err() != nil) {
			err = context.Canceled
		}
		if err == nil {
			m.runtimes[roomID] = rt
		}
		if err != nil && rt != nil {
			m.mu.Unlock()
			rt.Close()
			m.mu.Lock()
			rt = nil
		}
		load.err = err
		delete(m.loading, roomID)
		close(load.done)
		m.mu.Unlock()
		cancel()
		return rt, err
	}
}

func (m *Manager) release(rt *RoomRuntime) {
	m.mu.Lock()
	if m.runtimes[rt.roomID] == rt {
		delete(m.runtimes, rt.roomID)
	}
	m.mu.Unlock()
}

// CloseRoom stops an existing runtime without creating a replacement for a deleted room.
func (m *Manager) CloseRoom(roomID string) {
	m.mu.Lock()
	runtime := m.runtimes[roomID]
	load := m.loading[roomID]
	if load != nil {
		load.cancel()
	}
	m.mu.Unlock()
	if load != nil {
		<-load.done
	}
	if runtime != nil {
		runtime.Close()
	}
}

func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	loads := make([]*roomLoad, 0, len(m.loading))
	for _, load := range m.loading {
		load.cancel()
		loads = append(loads, load)
	}
	runtimes := make([]*RoomRuntime, 0, len(m.runtimes))
	for _, runtime := range m.runtimes {
		runtimes = append(runtimes, runtime)
	}
	m.mu.Unlock()
	for _, load := range loads {
		<-load.done
	}
	for _, runtime := range runtimes {
		runtime.Close()
	}
}

// ReloadQueue refreshes the in-memory queue of a room that is already loaded, so rows removed
// outside the realtime layer stop being served from memory and written back. removedTrackID names
// the track that triggered the reload: when it is still the room's current music, the runtime drops
// it instead of persisting a reference to a row that no longer exists. Rooms that were never loaded
// are skipped: removing a track must not spawn a runtime just to broadcast to nobody.
func (m *Manager) ReloadQueue(ctx context.Context, roomID, removedTrackID string) error {
	m.mu.Lock()
	runtime := m.runtimes[roomID]
	closed := m.closed
	m.mu.Unlock()
	if closed || runtime == nil {
		return nil
	}
	return runtime.ReloadQueue(ctx, removedTrackID)
}

type command struct {
	ctx    context.Context
	apply  func(*RoomRuntime, context.Context) (any, error)
	result chan commandResult
}
type commandResult struct {
	value any
	err   error
}

type RoomRuntime struct {
	roomID              string
	queueRepo           *storesqlite.QueueRepository
	stateRepo           *storesqlite.PlaybackStateRepository
	realtimeRepo        *storesqlite.RealtimeRepository
	chatRepo            *storesqlite.ChatRepository
	playlistRepo        *storesqlite.UserPlaylistRepository
	queue               []storesqlite.QueueItem
	state               storesqlite.PlaybackState
	history             []storesqlite.HistoryEntry
	historySkipped      int
	queueVersion        int64
	commands            chan command
	ctx                 context.Context
	cancel              context.CancelFunc
	done                chan struct{}
	timeout             time.Duration
	broadcaster         Broadcaster
	mutations           map[string]queueMutationRecord
	mutationOrder       []string
	mutationCounts      map[string]int
	limits              QueueLimits
	chat                *chatPolicy
	controlScope        string
	controlMutations    map[controlKey]controlRecord
	controlOrder        []controlKey
	controlCounts       map[string]int
	idle                time.Duration
	lastActivity        time.Time
	clients             int
	advancePending      bool
	advanceFailures     int
	advanceRetryAt      time.Time
	currentQueueID      string
	sessionState        string
	sessionStateSince   time.Time
	failedEpoch         int64
	clockOwner          string
	timeoutStartPending bool
	eventWake           chan struct{}
	eventLogMu          sync.Mutex
	eventLogQueue       []playbackEvent
	eventLogGen         uint64
	preResolve          func(context.Context, storesqlite.Music)
	youtubeReady        func(string) bool
	prepareYouTube      func(context.Context, string)
	preparedYouTube     string
	// soundCloudReady reports whether a SoundCloud track is already cached
	// locally, and prepareSoundCloud warms that cache for the next track.
	soundCloudReady    func(string) bool
	prepareSoundCloud  func(context.Context, string)
	preparedSoundCloud string
	preResolveBusy     bool
	verifyStream       func(context.Context, storesqlite.Music) error
	verificationEpochs map[int64]struct{}
	onClose            func(*RoomRuntime)
	closeOnce          sync.Once
}

type playbackEvent struct {
	roomID                        string
	at                            int64
	kind, queueID, result, reason string
	epoch                         int64
	actor                         *string
}

func newRoomRuntime(ctx context.Context, store *storesqlite.Store, roomID string, capacity int, timeout, idle time.Duration, broadcaster Broadcaster, onClose func(*RoomRuntime), limits QueueLimits, chat *chatPolicy) (*RoomRuntime, error) {
	queueRepo := storesqlite.NewQueueRepository(store, time.Now)
	queue, err := queueRepo.LoadQueue(ctx, roomID)
	if err != nil {
		return nil, err
	}
	stateRepo := storesqlite.NewPlaybackStateRepository(store)
	state, err := stateRepo.FindByRoomID(ctx, roomID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) && !strings.Contains(err.Error(), sql.ErrNoRows.Error()) {
			return nil, err
		}
		now := time.Now().UnixMilli()
		state = &storesqlite.PlaybackState{RoomID: roomID, LikedUserIDs: map[string]struct{}{}, LikeMarkers: []int64{}, LastPersistedAt: now}
	}
	runtimeCtx, cancel := context.WithCancel(context.Background())
	r := &RoomRuntime{roomID: roomID, queueRepo: queueRepo, stateRepo: stateRepo, realtimeRepo: storesqlite.NewRealtimeRepository(store, time.Now), chatRepo: storesqlite.NewChatRepository(store), playlistRepo: storesqlite.NewUserPlaylistRepository(store, time.Now, nil), queue: queue, state: *state, commands: make(chan command, capacity), ctx: runtimeCtx, cancel: cancel, done: make(chan struct{}), timeout: timeout, broadcaster: broadcaster, queueVersion: 1, limits: limits, chat: chat, mutations: map[string]queueMutationRecord{}, mutationCounts: map[string]int{}, idle: idle, lastActivity: time.Now(), onClose: onClose, sessionState: "ready", sessionStateSince: time.Now(), eventWake: make(chan struct{}, 1)}
	go r.writeEventLog(store)
	if history, historyErr := queueRepo.LoadHistory(ctx, roomID, limits.HistorySize); historyErr == nil {
		r.history = history
	}
	r.controlScope = uuid.NewString()
	if r.state.CurrentMusic != nil {
		r.currentQueueID = uuid.NewString()
		r.sessionState = "ready"
		r.sessionStateSince = time.Now()
	}
	r.controlMutations = make(map[controlKey]controlRecord)
	r.controlCounts = make(map[string]int)
	return r, nil
}

func (r *RoomRuntime) Execute(ctx context.Context, apply func(*RoomRuntime, context.Context) (any, error)) (any, error) {
	request := command{ctx: ctx, apply: apply, result: make(chan commandResult, 1)}
	timer := time.NewTimer(r.timeout)
	defer timer.Stop()
	select {
	case r.commands <- request:
	case <-timer.C:
		return nil, ErrCommandQueueFull
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		return nil, context.Canceled
	}
	select {
	case result := <-request.result:
		return result.value, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		return nil, context.Canceled
	}
}

// OverlayTrack is the read-only track projection exposed to OBS/secondary-screen overlays.
type OverlayTrack struct {
	QueueID           string   `json:"queueId,omitempty"`
	ID                string   `json:"id,omitempty"`
	Name              string   `json:"name"`
	Artists           []string `json:"artists"`
	CoverURL          string   `json:"coverUrl,omitempty"`
	Platform          string   `json:"platform"`
	DurationMs        int64    `json:"durationMs"`
	CurrentPositionMs int64    `json:"currentPositionMs,omitempty"`
	EnqueuedByName    string   `json:"enqueuedByName,omitempty"`
}

// OverlayState is a safe, read-only room playback snapshot for standalone overlay pages.
type OverlayState struct {
	ServerTimestamp int64          `json:"serverTimestamp"`
	IsPaused        bool           `json:"isPaused"`
	NowPlaying      *OverlayTrack  `json:"nowPlaying"`
	Queue           []OverlayTrack `json:"queue"`
}

// OverlaySnapshot reads the current now-playing track, playback position, and queue safely.
func (r *RoomRuntime) OverlaySnapshot(ctx context.Context) (OverlayState, error) {
	value, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		now := time.Now().UnixMilli()
		out := OverlayState{
			ServerTimestamp: now,
			IsPaused:        runtime.state.Paused,
			Queue:           make([]OverlayTrack, 0, len(runtime.queue)),
		}
		if runtime.state.CurrentMusic != nil {
			m := runtime.state.CurrentMusic
			enqueuedBy := ""
			if runtime.state.CurrentEnqueuerName != nil {
				enqueuedBy = *runtime.state.CurrentEnqueuerName
			}
			out.NowPlaying = &OverlayTrack{
				QueueID:           runtime.currentQueueID,
				ID:                m.ID,
				Name:              m.Name,
				Artists:           m.Artists,
				CoverURL:          m.CoverURL,
				Platform:          m.Platform,
				DurationMs:        m.Duration,
				CurrentPositionMs: runtime.currentPosition(now),
				EnqueuedByName:    enqueuedBy,
			}
		}
		for _, item := range runtime.queue {
			out.Queue = append(out.Queue, OverlayTrack{
				QueueID:        item.QueueID,
				ID:             item.Music.ID,
				Name:           item.Music.Name,
				Artists:        item.Music.Artists,
				CoverURL:       item.Music.CoverURL,
				Platform:       item.Music.Platform,
				DurationMs:     item.Music.Duration,
				EnqueuedByName: item.EnqueuedBy.Name,
			})
		}
		return out, nil
	})
	if err != nil {
		return OverlayState{}, err
	}
	return value.(OverlayState), nil
}

func (r *RoomRuntime) Snapshot(ctx context.Context) (map[string]any, error) {
	value, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) { return runtime.snapshot(), nil })
	if err != nil {
		return nil, err
	}
	return value.(map[string]any), nil
}

func (r *RoomRuntime) Attach(ctx context.Context) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		runtime.clients++
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) Detach(ctx context.Context) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if runtime.clients > 0 {
			runtime.clients--
		}
		return nil, nil
	})
	return err
}

func (r *RoomRuntime) snapshot() map[string]any {
	var nowPlaying any
	if r.state.CurrentMusic != nil {
		sessionState := r.sessionState
		if r.state.Paused {
			sessionState = "ready"
		}
		nowPlaying = map[string]any{
			"music":             r.state.CurrentMusic,
			"currentPosition":   r.currentPosition(time.Now().UnixMilli()),
			"enqueuedById":      r.state.CurrentEnqueuerID,
			"enqueuedByName":    r.state.CurrentEnqueuerName,
			"likedUserIds":      setValues(r.state.LikedUserIDs),
			"likeMarkers":       r.state.LikeMarkers,
			"playEpoch":         r.state.PlayEpoch,
			"positionUpdatedAt": r.state.PositionUpdatedAt,
			"sessionState":      sessionState,
			"queueId":           r.currentQueueID,
			"media":             map[string]any{"durationMs": r.state.CurrentMusic.Duration, "seekable": true},
		}
	}
	return map[string]any{"nowPlaying": nowPlaying, "queue": clientQueue(r.queue), "isShuffle": r.state.Shuffle, "isPaused": r.state.Paused, "isPauseLocked": r.state.PauseLocked, "isSkipLocked": r.state.SkipLocked, "isShuffleLocked": r.state.ShuffleLocked, "isLoading": r.state.Loading, "serverTimestamp": time.Now().UnixMilli(), "stateVersion": r.state.StateVersion, "playEpoch": r.state.PlayEpoch, "queueVersion": r.queueVersion, "queueEpoch": r.controlScope, "historyCursor": r.historyCursor(), "idempotencyScopeId": r.controlScope, "idempotencyTtlMs": ControlMutationTTL.Milliseconds()}
}
func (r *RoomRuntime) broadcastState() {
	state := r.snapshot()
	delete(state, "queue")
	r.broadcast("player.state", state)
}
func (r *RoomRuntime) broadcast(kind string, payload any) {
	if kind == "queue.patch" {
		r.prepareNextYouTube()
		r.prepareNextSoundCloud()
		if fields, ok := payload.(map[string]any); ok {
			for _, key := range []string{"items", "queue"} {
				if items, ok := fields[key].([]storesqlite.QueueItem); ok {
					fields[key] = clientQueue(items)
				}
			}
		}
	}
	if r.broadcaster != nil {
		r.broadcaster.BroadcastRoom(r.roomID, kind, payload)
	}
}
func (r *RoomRuntime) loop() {
	defer close(r.done)
	defer r.onClose(r)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if r.timeoutStartPending {
			r.timeoutStartPending = false
			if r.state.CurrentMusic != nil && !r.state.Paused && (r.sessionState == "ready" || r.sessionState == "stalled") {
				reason := "ready_timeout"
				if r.sessionState == "stalled" {
					reason = "stall_timeout"
				}
				ctx, cancel := context.WithTimeout(r.ctx, r.timeout)
				now := time.Now().UnixMilli()
				next := clonePlaybackState(r.state)
				next.PositionAnchor = r.currentPosition(now)
				next.TimestampAnchor = now
				next.PositionUpdatedAt = now
				next.StateVersion++
				next.LastPersistedAt = now
				if err := r.realtimeRepo.CommitRoomState(ctx, r.roomID, r.queue, next, nil); err == nil {
					r.state = next
					r.sessionState = "playing"
					r.sessionStateSince = time.Now()
					r.clockOwner = ""
					r.broadcastState()
					r.logEvent("playback.started", r.currentQueueID, "server", reason, nil)
				}
				cancel()
			}
		}
		// Process a pending advance before blocking so DB-write latency does not delay subsequent ticks.
		if r.advancePending && !time.Now().Before(r.advanceRetryAt) {
			ctx, cancel := context.WithTimeout(r.ctx, r.timeout)
			err := r.advance(ctx)
			cancel()
			if err != nil {
				r.advanceFailures++
				r.advanceRetryAt = time.Now().Add(min(30*time.Second, time.Second<<min(r.advanceFailures, 5)))
				slog.Warn("auto advance failed", "room", r.roomID, "attempt", r.advanceFailures, "error", err)
			} else {
				r.advanceFailures = 0
				r.advanceRetryAt = time.Time{}
			}
		}
		select {
		case <-r.ctx.Done():
			r.rejectPending()
			return
		case now := <-ticker.C:
			r.onTick(now)
			if r.idle > 0 && r.clients == 0 && now.Sub(r.lastActivity) >= r.idle {
				r.cancel()
			}
		case command := <-r.commands:
			if command.ctx.Err() != nil {
				command.result <- commandResult{err: command.ctx.Err()}
				continue
			}
			opCtx, cancel := context.WithTimeout(context.WithoutCancel(command.ctx), r.timeout)
			stop := context.AfterFunc(r.ctx, cancel)
			value, err := command.apply(r, opCtx)
			stop()
			cancel()
			r.lastActivity = time.Now()
			command.result <- commandResult{value: value, err: err}
			if errors.Is(err, storesqlite.ErrRoomGone) {
				r.cancel()
			}
		}
	}
}

func (r *RoomRuntime) onTick(now time.Time) {
	if r.state.CurrentMusic == nil || r.state.Paused {
		return
	}
	if (r.sessionState == "ready" && now.Sub(r.sessionStateSince) >= readyGrace) || (r.sessionState == "stalled" && now.Sub(r.sessionStateSince) >= stallGrace) {
		r.timeoutStartPending = true
		return
	}
	if r.sessionState != "playing" {
		return
	}
	current := r.currentPosition(now.UnixMilli())
	if r.state.CurrentMusic.Duration > 0 && current >= r.state.CurrentMusic.Duration+fallbackGraceMS && !r.advancePending && !now.Before(r.advanceRetryAt) {
		r.advancePending = true
	}
}

func (r *RoomRuntime) writeEventLog(store *storesqlite.Store) {
	var drained uint64
	for {
		r.eventLogMu.Lock()
		gen, pending := r.eventLogGen, len(r.eventLogQueue)
		r.eventLogMu.Unlock()
		select {
		case <-r.ctx.Done():
			// Room is closing. Drain whatever was queued, then exit even if a
			// write failed — otherwise this goroutine waits forever on a channel
			// nobody signals after the room loop has stopped.
			if pending == 0 || gen == drained {
				return
			}
			drained = gen
		case <-r.eventWake:
			drained = 0
		}
		for {
			r.eventLogMu.Lock()
			if len(r.eventLogQueue) == 0 {
				r.eventLogMu.Unlock()
				break
			}
			event := r.eventLogQueue[0]
			r.eventLogQueue = r.eventLogQueue[1:]
			r.eventLogMu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_ = store.Write(ctx, func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, `insert into playback_event_log(room_id, server_time_ms, event_type, play_epoch, queue_id, actor_public_id, result, reason) values(?,?,?,?,?,?,?,?)`, event.roomID, event.at, event.kind, event.epoch, event.queueID, event.actor, event.result, event.reason)
				if err != nil {
					return err
				}
				_, err = tx.ExecContext(ctx, `delete from playback_event_log where server_time_ms < ?`, time.Now().Add(-14*24*time.Hour).UnixMilli())
				return err
			})
			cancel()
		}
	}
}

func (r *RoomRuntime) logEvent(kind, queueID, result, reason string, actor *string) {
	r.logEventAt(kind, queueID, r.state.PlayEpoch, result, reason, actor)
}

func (r *RoomRuntime) logEventAt(kind, queueID string, epoch int64, result, reason string, actor *string) {
	event := playbackEvent{roomID: r.roomID, at: time.Now().UnixMilli(), kind: kind, epoch: epoch, queueID: queueID, actor: actor, result: result, reason: reason}
	r.eventLogMu.Lock()
	r.eventLogQueue = append(r.eventLogQueue, event)
	r.eventLogGen++
	r.eventLogMu.Unlock()
	select {
	case r.eventWake <- struct{}{}:
	default:
	}
}

func (r *RoomRuntime) rejectPending() {
	for {
		select {
		case command := <-r.commands:
			command.result <- commandResult{err: context.Canceled}
		default:
			return
		}
	}
}
func (r *RoomRuntime) Close() { r.closeOnce.Do(func() { r.cancel(); <-r.done }) }
func setValues(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	slices.Sort(result)
	return result
}
