package realtime

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/google/uuid"
)

func (r *RoomRuntime) AppendChat(ctx context.Context, session account.Session, content string, public bool) (storesqlite.ChatMessage, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return storesqlite.ChatMessage{}, errors.New("chat message is empty")
	}
	if len([]rune(content)) > r.chat.limits.MaxMessageLength {
		return storesqlite.ChatMessage{}, errors.New("chat message is too long")
	}
	stream := r.roomID
	if public {
		stream = ""
	}
	key := chatKey{stream: stream, user: session.PublicID}
	reservation, err := r.chat.reserve(key)
	if err != nil {
		return storesqlite.ChatMessage{}, err
	}
	message := storesqlite.ChatMessage{ID: uuid.NewString(), UserID: session.PublicID, UserName: session.DisplayName, Content: content, Timestamp: reservation.UnixMilli(), Type: "CHAT"}
	var room *string
	messageType := "public-chat.message"
	if !public {
		room = &r.roomID
		messageType = "chat.message"
	}
	if err := r.chatRepo.AppendMessageRetaining(ctx, room, message, r.chat.limits.MaxHistorySize); err != nil {
		if ctx.Err() == nil && !errors.Is(err, storesqlite.ErrClosed) {
			r.chat.release(key, reservation)
		}
		return storesqlite.ChatMessage{}, err
	}
	if public {
		r.broadcaster.BroadcastAll(messageType, message)
	} else {
		r.broadcast(messageType, message)
	}
	return message, nil
}

// AppendSystemMessage persists and broadcasts a room-scoped SYSTEM notice (e.g. danmaku events).
func (r *RoomRuntime) AppendSystemMessage(ctx context.Context, content string) (storesqlite.ChatMessage, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return storesqlite.ChatMessage{}, errors.New("system message is empty")
	}
	message := storesqlite.ChatMessage{
		ID:        uuid.NewString(),
		UserID:    "system",
		UserName:  "System",
		Content:   content,
		Timestamp: time.Now().UnixMilli(),
		Type:      "SYSTEM",
	}
	if err := r.chatRepo.AppendMessageRetaining(ctx, &r.roomID, message, r.chat.limits.MaxHistorySize); err != nil {
		return storesqlite.ChatMessage{}, err
	}
	r.broadcast("chat.message", message)
	return message, nil
}

func (r *RoomRuntime) ChatHistory(ctx context.Context, offset, limit int, public bool) ([]storesqlite.ChatMessage, error) {
	var room *string
	if !public {
		room = &r.roomID
	}
	return r.chatRepo.FetchMessages(ctx, room, max(0, offset), min(100, max(1, limit)))
}

const (
	defaultHistoryPageLimit = 50
	maxHistoryPageLimit     = 200
)

// PlaybackHistoryItem is one played track. `music` is the metadata the queue item carried (the
// same shape as QueueItem.music); no stream URL is persisted with it, so replaying an entry means
// enqueuing platform + music id again rather than opening an old address.
type PlaybackHistoryItem struct {
	ID               string            `json:"id"`
	Music            storesqlite.Music `json:"music"`
	EnqueuerPublicID *string           `json:"enqueuerPublicId"`
	EnqueuerName     *string           `json:"enqueuerName"`
	PlayedAt         int64             `json:"playedAt"`
}

// PlaybackHistoryPage answers `history.list`: the whole session, newest first, one page at a time.
// Total counts every row the room ever wrote, which is deliberately larger than the
// configured history window the runtime keeps for control.previous.
type PlaybackHistoryPage struct {
	RoomID string                `json:"roomId"`
	Total  int                   `json:"total"`
	Offset int                   `json:"offset"`
	Items  []PlaybackHistoryItem `json:"items"`
}

// PlaybackHistory reads straight from the store instead of queueing behind playback: it is a read
// for whoever already got into the room, so it stays out of the mutation and idempotency channels.
func (r *RoomRuntime) PlaybackHistory(ctx context.Context, offset, limit int) (PlaybackHistoryPage, error) {
	page := PlaybackHistoryPage{RoomID: r.roomID, Offset: max(0, offset), Items: []PlaybackHistoryItem{}}
	if limit <= 0 {
		limit = defaultHistoryPageLimit
	}
	limit = min(maxHistoryPageLimit, limit)
	total, err := r.queueRepo.CountHistory(ctx, r.roomID)
	if err != nil {
		return page, err
	}
	entries, err := r.queueRepo.LoadHistoryPage(ctx, r.roomID, page.Offset, limit)
	if err != nil {
		return page, err
	}
	page.Total = total
	for _, entry := range entries {
		page.Items = append(page.Items, PlaybackHistoryItem{ID: entry.ID, Music: entry.Music, EnqueuerPublicID: entry.EnqueuerPublicID, EnqueuerName: entry.EnqueuerName, PlayedAt: entry.PlayedAt})
	}
	return page, nil
}
