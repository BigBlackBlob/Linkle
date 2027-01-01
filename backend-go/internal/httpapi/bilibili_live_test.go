package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/bililive"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	roomdomain "github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/room"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/observability"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/realtime"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	wsruntime "github.com/BigBlackBlob/MusicParty/backend-go/internal/ws"
	"github.com/stretchr/testify/require"
)

type noopBiliLiveConnector struct{}

func (noopBiliLiveConnector) ConnectAndStream(ctx context.Context, roomID int64, onConnected func(bililive.SessionInfo), _ func(bililive.Danmaku)) error {
	if onConnected != nil {
		onConnected(bililive.SessionInfo{RealRoomID: roomID, AnchorUID: 10000})
	}
	<-ctx.Done()
	return ctx.Err()
}

func TestBilibiliLiveRoomConfigEndpoints(t *testing.T) {
	store := httpStore(t)
	accounts := account.New(store)
	insertStage5User(t, store, "admin-token", "admin-user", "ADMIN")
	insertStage5User(t, store, "owner-token", "owner-user", "MEMBER")
	insertStage5User(t, store, "guest-token", "guest-user", "MEMBER")

	rooms := roomdomain.New(store, accounts)
	created, err := rooms.Create(context.Background(), "owner-token", roomdomain.CreateInput{Name: "Live Stage"})
	require.NoError(t, err)

	cfg := testConfig(t)
	hub := wsruntime.NewHub(64)
	defer hub.Close()
	rtManager := realtime.NewManager(store, 16, time.Second, time.Minute, hub)
	defer rtManager.Close()

	biliManager := bililive.NewManager(
		storesqlite.NewSiteSettingRepository(store),
		rtManager,
		NewPlatformAPI(cfg),
		noopBiliLiveConnector{},
		nil,
	)
	defer biliManager.Close()

	api := NewRoomAPI(rooms, cfg)
	api.SetAuthService(accounts)
	api.SetBilibiliLive(biliManager)
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), api)

	// 1. Non-owner member cannot read or update room binding
	forbiddenGet := batch2Request(handler, http.MethodGet, "/api/rooms/"+created.RoomID+"/bilibili-live", "", "guest-token", "")
	require.Equal(t, http.StatusForbidden, forbiddenGet.Code)

	forbiddenPut := batch2Request(handler, http.MethodPut, "/api/rooms/"+created.RoomID+"/bilibili-live", `{"enabled":true,"liveRoomId":223344,"defaultPlatform":"netease","cooldownSeconds":45}`, "guest-token", "")
	require.Equal(t, http.StatusForbidden, forbiddenPut.Code)

	// 2. Room owner cannot use unsupported platform (only netease / bilibili allowed)
	badPlatform := batch2Request(handler, http.MethodPut, "/api/rooms/"+created.RoomID+"/bilibili-live", `{"enabled":true,"liveRoomId":223344,"defaultPlatform":"youtube","cooldownSeconds":45}`, "owner-token", "")
	require.Equal(t, http.StatusBadRequest, badPlatform.Code)

	// 3. Room owner can bind their own room
	okPut := batch2Request(handler, http.MethodPut, "/api/rooms/"+created.RoomID+"/bilibili-live", `{"enabled":true,"liveRoomId":223344,"defaultPlatform":"bilibili","cooldownSeconds":30}`, "owner-token", "")
	require.Equal(t, http.StatusOK, okPut.Code, okPut.Body.String())

	var status bililive.RoomStatus
	require.NoError(t, json.Unmarshal(okPut.Body.Bytes(), &status))
	require.True(t, status.Config.Enabled)
	require.Equal(t, int64(223344), status.Config.LiveRoomID)
	require.Equal(t, "bilibili", status.Config.DefaultPlatform)
	require.Equal(t, 30, status.Config.CooldownSeconds)

	// 4. Platform admin can configure system room "lounge", while regular member cannot
	memberLounge := batch2Request(handler, http.MethodGet, "/api/rooms/lounge/bilibili-live", "", "owner-token", "")
	require.Equal(t, http.StatusForbidden, memberLounge.Code)

	adminLounge := batch2Request(handler, http.MethodPut, "/api/rooms/lounge/bilibili-live", `{"enabled":true,"liveRoomId":667788,"defaultPlatform":"netease","cooldownSeconds":45}`, "admin-token", "")
	require.Equal(t, http.StatusOK, adminLounge.Code, adminLounge.Body.String())
}
