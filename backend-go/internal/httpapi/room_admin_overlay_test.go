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

func TestAdminRoomOrderOverviewAndReadOnlyLiveOverlay(t *testing.T) {
	ctx := context.Background()
	store := httpStore(t)
	accounts := account.New(store)
	insertStage5User(t, store, "admin-token", "admin-user", "ADMIN")
	insertStage5User(t, store, "member-token", "member-user", "MEMBER")

	rooms := roomdomain.New(store, accounts)
	r1, err := rooms.Create(ctx, "admin-token", roomdomain.CreateInput{Name: "Private Room #1", Private: true, Password: "secret"})
	require.NoError(t, err)
	r2, err := rooms.Create(ctx, "admin-token", roomdomain.CreateInput{Name: "Private Room #2", Private: true, Password: "secret"})
	require.NoError(t, err)
	r3, err := rooms.Create(ctx, "admin-token", roomdomain.CreateInput{Name: "Private Room #3", Private: true, Password: "secret"})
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
	api.SetRealtime(rtManager)
	api.SetOnlineCounter(func(roomID string) int { return len(hub.Online(roomID)) })
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), api)

	// 1. Non-admin cannot reorder rooms or view admin overview
	require.Equal(t, http.StatusForbidden, batch2Request(handler, http.MethodPut, "/api/admin/rooms/order", `{"roomIds":["`+r3.RoomID+`"]}`, "member-token", "").Code)
	require.Equal(t, http.StatusForbidden, batch2Request(handler, http.MethodGet, "/api/admin/rooms/overview", "", "member-token", "").Code)

	// 2. Admin reorders rooms into #2 -> #1 -> #3 and GET /api/rooms reflects exact order (Lounge system room stays first)
	reorderBody := `{"roomIds":["` + r2.RoomID + `","` + r1.RoomID + `","` + r3.RoomID + `"]}`
	reorderResp := batch2Request(handler, http.MethodPut, "/api/admin/rooms/order", reorderBody, "admin-token", "")
	require.Equal(t, http.StatusOK, reorderResp.Code, reorderResp.Body.String())

	listResp := batch2Request(handler, http.MethodGet, "/api/rooms", "", "admin-token", "")
	require.Equal(t, http.StatusOK, listResp.Code)
	var listed []roomdomain.Info
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &listed))
	require.Len(t, listed, 3)
	require.Equal(t, r2.RoomID, listed[0].RoomID)
	require.Equal(t, r1.RoomID, listed[1].RoomID)
	require.Equal(t, r3.RoomID, listed[2].RoomID)

	// 3. Admin overview returns overlayToken for each room (including private rooms)
	overviewResp := batch2Request(handler, http.MethodGet, "/api/admin/rooms/overview", "", "admin-token", "")
	require.Equal(t, http.StatusOK, overviewResp.Code, overviewResp.Body.String())
	var overview []struct {
		RoomID       string               `json:"roomId"`
		BilibiliLive *bililive.RoomStatus `json:"bilibiliLive"`
	}
	require.NoError(t, json.Unmarshal(overviewResp.Body.Bytes(), &overview))
	var privateToken string
	for _, entry := range overview {
		if entry.RoomID == r1.RoomID && entry.BilibiliLive != nil {
			privateToken = entry.BilibiliLive.Config.OverlayToken
		}
	}
	require.NotEmpty(t, privateToken)

	// 4. Enqueue two tracks into the private room so overlay has nowPlaying + queue
	rt, err := rtManager.Room(ctx, r1.RoomID)
	require.NoError(t, err)
	viewer := account.Session{PublicID: "bili-live:1001", DisplayName: "观众小明", Guest: true}
	_, err = rt.Enqueue(ctx, viewer, storesqlite.Music{ID: "ne-1", Name: "晴天", Artists: []string{"周杰伦"}, Duration: 269000, Platform: "netease"}, "")
	require.NoError(t, err)
	_, err = rt.Enqueue(ctx, viewer, storesqlite.Music{ID: "ne-2", Name: "夜曲", Artists: []string{"周杰伦"}, Duration: 226000, Platform: "netease"}, "")
	require.NoError(t, err)

	// 5. Overlay rejects missing/wrong token with 401
	require.Equal(t, http.StatusUnauthorized, batch2Request(handler, http.MethodGet, "/api/overlay/rooms/"+r1.RoomID, "", "", "").Code)
	require.Equal(t, http.StatusUnauthorized, batch2Request(handler, http.MethodGet, "/api/overlay/rooms/"+r1.RoomID+"?token=wrong", "", "", "").Code)

	// 6. Valid token works WITHOUT session cookie even on private room and returns nowPlaying + queue
	ovResp := batch2Request(handler, http.MethodGet, "/api/overlay/rooms/"+r1.RoomID+"?token="+privateToken, "", "", "")
	require.Equal(t, http.StatusOK, ovResp.Code, ovResp.Body.String())
	var payload struct {
		RoomID     string `json:"roomId"`
		RoomName   string `json:"roomName"`
		NowPlaying *struct {
			Name           string `json:"name"`
			EnqueuedByName string `json:"enqueuedByName"`
		} `json:"nowPlaying"`
		Queue []struct {
			Name           string `json:"name"`
			EnqueuedByName string `json:"enqueuedByName"`
		} `json:"queue"`
	}
	require.NoError(t, json.Unmarshal(ovResp.Body.Bytes(), &payload))
	require.Equal(t, r1.RoomID, payload.RoomID)
	require.Equal(t, "Private Room #1", payload.RoomName)
	require.NotNil(t, payload.NowPlaying)
	require.Equal(t, "晴天", payload.NowPlaying.Name)
	require.Equal(t, "观众小明", payload.NowPlaying.EnqueuedByName)
	require.Len(t, payload.Queue, 1)
	require.Equal(t, "夜曲", payload.Queue[0].Name)

	// 7. Rotating overlay token immediately invalidates old token and enables new token
	rotResp := batch2Request(handler, http.MethodPost, "/api/rooms/"+r1.RoomID+"/overlay-token/rotate", "", "admin-token", "")
	require.Equal(t, http.StatusOK, rotResp.Code, rotResp.Body.String())
	var rotated struct {
		OverlayToken string `json:"overlayToken"`
	}
	require.NoError(t, json.Unmarshal(rotResp.Body.Bytes(), &rotated))
	require.NotEmpty(t, rotated.OverlayToken)
	require.NotEqual(t, privateToken, rotated.OverlayToken)

	require.Equal(t, http.StatusUnauthorized, batch2Request(handler, http.MethodGet, "/api/overlay/rooms/"+r1.RoomID+"?token="+privateToken, "", "", "").Code)
	require.Equal(t, http.StatusOK, batch2Request(handler, http.MethodGet, "/api/overlay/rooms/"+r1.RoomID+"?token="+rotated.OverlayToken, "", "", "").Code)
}
