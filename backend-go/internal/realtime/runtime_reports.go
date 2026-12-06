package realtime

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/platform"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
)

type PlaybackReport struct {
	Code       string `json:"code"`
	PlayEpoch  int64  `json:"playEpoch"`
	QueueID    string `json:"queueId"`
	PositionMS int64  `json:"positionMs"`
	ClientTime int64  `json:"clientTime"`
	DurationMS int64  `json:"durationMs"`
}

type PlaybackContext struct {
	PlayEpoch    int64
	QueueID      string
	StateVersion int64
	PositionMS   int64
	ClientTime   int64
}

func (r *RoomRuntime) ReportPlayback(ctx context.Context, kind string, report PlaybackReport, actor *string, connectionID ...string) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if report.PlayEpoch != runtime.state.PlayEpoch || report.QueueID == "" || report.QueueID != runtime.currentQueueID {
			return nil, nil
		}
		now := time.Now().UnixMilli()
		connection := ""
		if len(connectionID) > 0 {
			connection = connectionID[0]
		}
		nextState := clonePlaybackState(runtime.state)
		var nextSessionState string
		switch kind {
		case "playback.error":
			if runtime.state.CurrentMusic == nil || runtime.failedEpoch == report.PlayEpoch || (runtime.sessionState != "ready" && (connection == "" || runtime.clockOwner != connection)) {
				runtime.logEvent(kind, report.QueueID, "ignored", "not_owner_or_state", actor)
				return nil, nil
			}
			if report.Code == "retries-exhausted" && runtime.sessionState == "ready" && runtime.clockOwner == "" {
				runtime.logEvent(kind, report.QueueID, "ignored", "no_owner", actor)
				return nil, nil
			}
			if report.Code == "stream-trial-only" || report.Code == "stream-unavailable" {
				runtime.verifyPlaybackError(report.PlayEpoch, report.QueueID, actor)
				return nil, nil
			}
			reason, message := "unknown", "Playback failed after retrying"
			switch report.Code {
			case "retries-exhausted":
			default:
				return nil, nil
			}
			music := runtime.state.CurrentMusic
			payload := map[string]string{"queueId": report.QueueID, "musicId": music.ID, "name": music.Name, "platform": music.Platform, "reason": reason, "message": message}
			epoch := runtime.state.PlayEpoch
			if err := runtime.advance(ctx); err != nil {
				return nil, err
			}
			runtime.failedEpoch = epoch
			runtime.broadcast("player.failed", payload)
			runtime.logEventAt(kind, report.QueueID, epoch, "applied", reason, actor)
			return nil, nil
		case "playback.started":
			validDuration := report.DurationMS > 0 && report.DurationMS < 24*60*60*1000
			// A slow embed can start after ready_timeout has already started the
			// clock. Fill missing metadata without moving that clock or its owner.
			if runtime.sessionState == "playing" && nextState.CurrentMusic != nil && nextState.CurrentMusic.Duration <= 0 && validDuration {
				nextState.CurrentMusic.Duration = report.DurationMS
				nextSessionState = "playing"
				break
			}
			if runtime.sessionState != "ready" && runtime.sessionState != "stalled" {
				runtime.logEvent(kind, report.QueueID, "ignored", "state", actor)
				return nil, nil
			}
			if runtime.sessionState == "stalled" && runtime.clockOwner != "" && runtime.clockOwner != connection {
				runtime.logEvent(kind, report.QueueID, "ignored", "not_owner", actor)
				return nil, nil
			}
			position := max(0, report.PositionMS)
			if validDuration && (runtime.sessionState == "ready" || nextState.CurrentMusic.Duration <= 0) {
				nextState.CurrentMusic.Duration = report.DurationMS
			}
			// Anchor at "now" so the clock starts when playback actually starts.
			// Backdating by positionMs or by a slow client clock makes progress
			// jump forward before any client has produced sound.
			nextState.PositionAnchor = position
			nextState.TimestampAnchor = now
			nextState.PositionUpdatedAt = now
			nextState.Paused = false
			nextSessionState = "playing"
			runtime.clockOwner = connection
		case "playback.stalled":
			if runtime.sessionState != "playing" {
				return nil, nil
			}
			if runtime.clockOwner != "" && runtime.clockOwner != connection {
				runtime.logEvent(kind, report.QueueID, "ignored", "not_owner", actor)
				return nil, nil
			}
			nextState.PositionAnchor = max(0, report.PositionMS)
			nextState.TimestampAnchor = now
			nextState.PositionUpdatedAt = now
			nextSessionState = "stalled"
		case "playback.ended":
			if runtime.sessionState != "playing" {
				runtime.logEvent(kind, report.QueueID, "ignored", "state", actor)
				return nil, nil
			}
			currentPosition := runtime.currentPosition(now)
			// Reject only reports that arrive before the track could have ended.
			// A late report (slow client, stalled network) is still a real end;
			// the server fallback only fires at duration+fallbackGraceMS, so a
			// report in between must count or the track waits out the grace.
			if runtime.state.CurrentMusic == nil || runtime.state.CurrentMusic.Duration <= 0 || currentPosition < runtime.state.CurrentMusic.Duration-endedToleranceMS {
				runtime.logEvent(kind, report.QueueID, "rejected", "too_early", actor)
				return nil, nil
			}
			endedEpoch := runtime.state.PlayEpoch
			if err := runtime.advance(ctx); err != nil {
				return nil, err
			}
			runtime.logEventAt(kind, report.QueueID, endedEpoch, "applied", "", actor)
			return nil, nil
		default:
			return nil, nil
		}
		nextState.StateVersion++
		nextState.LastPersistedAt = now
		if err := runtime.realtimeRepo.CommitRoomState(ctx, runtime.roomID, runtime.queue, nextState, nil); err != nil {
			return nil, err
		}
		runtime.state = nextState
		runtime.sessionState = nextSessionState
		runtime.sessionStateSince = time.Now()
		runtime.broadcastState()
		runtime.logEvent(kind, report.QueueID, "applied", "", actor)
		if kind == "playback.started" {
			runtime.prepareNextTrack()
		}
		return nil, nil
	})
	return err
}

// PlaybackConnectionClosed releases clock ownership when its websocket leaves.
func (r *RoomRuntime) PlaybackConnectionClosed(ctx context.Context, connectionID string) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, ctx context.Context) (any, error) {
		if runtime.clockOwner != connectionID {
			return nil, nil
		}
		runtime.clockOwner = ""
		if runtime.sessionState == "stalled" && runtime.state.CurrentMusic != nil && !runtime.state.Paused {
			now := time.Now().UnixMilli()
			next := clonePlaybackState(runtime.state)
			next.TimestampAnchor = now
			next.PositionUpdatedAt = now
			next.StateVersion++
			next.LastPersistedAt = now
			if err := runtime.realtimeRepo.CommitRoomState(ctx, runtime.roomID, runtime.queue, next, nil); err != nil {
				return nil, err
			}
			runtime.state = next
			runtime.sessionState = "playing"
			runtime.sessionStateSince = time.Now()
			runtime.broadcastState()
			runtime.logEvent("playback.started", runtime.currentQueueID, "server", "owner_disconnected", nil)
		}
		return nil, nil
	})
	return err
}

// PlaybackFailed sends a sanitized failure notice for a track that cannot be resolved.
func (r *RoomRuntime) PlaybackFailed(ctx context.Context, queueID, musicID, name, platformName, reason, message string) error {
	_, err := r.Execute(ctx, func(runtime *RoomRuntime, _ context.Context) (any, error) {
		payload := map[string]string{"queueId": queueID, "musicId": musicID, "name": name, "platform": platformName, "reason": reason, "message": message}
		runtime.broadcast("player.failed", payload)
		runtime.logEvent("player.failed", queueID, "applied", reason, nil)
		return nil, nil
	})
	return err
}

// prepareNextTrack resolves and cache-submits one queued item without blocking the room actor.
func (r *RoomRuntime) prepareNextTrack() {
	r.prepareNextYouTube()
	if r.preResolve == nil || r.preResolveBusy || len(r.queue) == 0 {
		return
	}
	item := r.queue[0]
	// SoundCloud audio may only be cached for the session that requested it,
	// so it uses its own short-lived cache and is prepared separately.
	if item.Music.Platform == "youtube" || item.Music.Platform == "soundcloud" {
		return
	}
	r.preResolveBusy = true
	go func() {
		defer func() {
			_, _ = r.Execute(context.Background(), func(runtime *RoomRuntime, _ context.Context) (any, error) {
				runtime.preResolveBusy = false
				return nil, nil
			})
		}()
		r.preResolve(r.ctx, item.Music)
	}()
}

// prepareStartedYouTube warms the YouTube audio cache for currently playing tracks.
// video-embed tracks are intentionally excluded because their iframe playback does
// not need a cached audio stream; only youtube-embed tracks use that cache.
func (r *RoomRuntime) prepareStartedYouTube() {
	if track := r.state.CurrentMusic; r.prepareYouTube != nil && track != nil && track.PlayerType == "youtube-embed" {
		r.prepareYouTube(r.ctx, track.ID)
	}
}

// Queue changes can bring a YouTube track up next after playback.started.
func (r *RoomRuntime) prepareNextYouTube() {
	if r.prepareYouTube == nil || len(r.queue) == 0 {
		r.preparedYouTube = ""
		return
	}
	index, _ := prioritizedTrack(r.queue)
	item := r.queue[index]
	if item.Music.Platform != "youtube" {
		r.preparedYouTube = ""
		return
	}
	if item.QueueID != r.preparedYouTube {
		r.preparedYouTube = item.QueueID
		r.prepareYouTube(r.ctx, item.Music.ID)
	}
}

// An idle room starts immediately. Warm the missed track for a later replay.
func (r *RoomRuntime) prepareStartedSoundCloud() {
	if track := r.state.CurrentMusic; r.prepareSoundCloud != nil && track != nil && track.Platform == "soundcloud" {
		r.prepareSoundCloud(r.ctx, track.ID)
	}
}

// Queue changes can bring a SoundCloud track up next after playback.started.
func (r *RoomRuntime) prepareNextSoundCloud() {
	if r.prepareSoundCloud == nil || len(r.queue) == 0 {
		r.preparedSoundCloud = ""
		return
	}
	index, _ := prioritizedTrack(r.queue)
	item := r.queue[index]
	if item.Music.Platform != "soundcloud" {
		r.preparedSoundCloud = ""
		return
	}
	if item.QueueID != r.preparedSoundCloud {
		r.preparedSoundCloud = item.QueueID
		r.prepareSoundCloud(r.ctx, item.Music.ID)
	}
}

// verifyPlaybackError resolves media off-actor, then sends the result back through the actor.
func (r *RoomRuntime) verifyPlaybackError(epoch int64, queueID string, actor *string) {
	if r.verifyStream == nil || r.state.CurrentMusic == nil {
		r.logEventAt("playback.error", queueID, epoch, "ignored", "unconfirmed", actor)
		return
	}
	if _, exists := r.verificationEpochs[epoch]; exists {
		return
	}
	if r.verificationEpochs == nil {
		r.verificationEpochs = make(map[int64]struct{})
	}
	music := storesqlite.Music{ID: r.state.CurrentMusic.ID, Name: r.state.CurrentMusic.Name, Artists: slices.Clone(r.state.CurrentMusic.Artists), Duration: r.state.CurrentMusic.Duration, Platform: r.state.CurrentMusic.Platform, CoverURL: r.state.CurrentMusic.CoverURL}
	r.verificationEpochs[epoch] = struct{}{}
	go func() {
		err := r.verifyStream(r.ctx, music)
		_, _ = r.Execute(context.Background(), func(runtime *RoomRuntime, ctx context.Context) (any, error) {
			delete(runtime.verificationEpochs, epoch)
			if runtime.state.PlayEpoch != epoch || runtime.currentQueueID != queueID || runtime.state.CurrentMusic == nil || runtime.failedEpoch == epoch {
				runtime.logEventAt("playback.error", queueID, epoch, "ignored", "stale_verification", actor)
				return nil, nil
			}
			var streamErr *platform.StreamResolutionError
			if !errors.As(err, &streamErr) || (streamErr.Kind != platform.StreamTrialOnly && streamErr.Kind != platform.StreamUnavailable) {
				runtime.logEventAt("playback.error", queueID, epoch, "ignored", "unconfirmed", actor)
				return nil, nil
			}
			reason, message := "unavailable", "This track is unavailable for streaming"
			if streamErr.Kind == platform.StreamTrialOnly {
				reason, message = "preview_only", "Only a preview is available for this track"
			}
			music := runtime.state.CurrentMusic
			payload := map[string]string{"queueId": queueID, "musicId": music.ID, "name": music.Name, "platform": music.Platform, "reason": reason, "message": message}
			if err := runtime.advance(ctx); err != nil {
				return nil, err
			}
			runtime.failedEpoch = epoch
			runtime.broadcast("player.failed", payload)
			runtime.logEventAt("playback.error", queueID, epoch, "applied", reason, actor)
			return nil, nil
		})
	}()
}
