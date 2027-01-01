package bililive

import (
	"bytes"
	"compress/zlib"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/platform"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/realtime"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/andybalholm/brotli"
	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

func TestProtocolDecodeZlibAndBrotli(t *testing.T) {
	danmuJSON := `{"cmd":"DANMU_MSG","info":[[],"点歌 晴天",[10001,"小明",0]]}`
	modJSON := `{"cmd":"DANMU_MSG:4:0:2:2:2:0","info":[[],"切歌",[20002,"房管A",1]]}`
	inner := append(encodePacket(protoPlain, opMessage, []byte(danmuJSON)), encodePacket(protoPlain, opMessage, []byte(modJSON))...)

	// Zlib wrapper (protoVer=2)
	var zbuf bytes.Buffer
	zw := zlib.NewWriter(&zbuf)
	_, err := zw.Write(inner)
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	zPackets, err := decodePackets(encodePacket(protoZlib, opMessage, zbuf.Bytes()))
	require.NoError(t, err)
	require.Len(t, zPackets, 2)

	// Brotli wrapper (protoVer=3)
	var bbuf bytes.Buffer
	bw := brotli.NewWriter(&bbuf)
	_, err = bw.Write(inner)
	require.NoError(t, err)
	require.NoError(t, bw.Close())

	bPackets, err := decodePackets(encodePacket(protoBrotli, opMessage, bbuf.Bytes()))
	require.NoError(t, err)
	require.Len(t, bPackets, 2)

	dm1, ok := parseDanmaku(bPackets[0].Body)
	require.True(t, ok)
	require.Equal(t, Danmaku{UID: 10001, UserName: "小明", Text: "点歌 晴天", IsAdmin: false}, dm1)

	dm2, ok := parseDanmaku(bPackets[1].Body)
	require.True(t, ok)
	require.Equal(t, Danmaku{UID: 20002, UserName: "房管A", Text: "切歌", IsAdmin: true}, dm2)
}

func TestParseCommandAndCooldown(t *testing.T) {
	cases := []struct {
		text  string
		ok    bool
		kind  CommandKind
		query string
	}{
		{"点歌 晴天", true, CommandRequest, "晴天"},
		{"  点歌：BV1xx411c7mD  ", true, CommandRequest, "BV1xx411c7mD"},
		{"点歌BV1xx411c7mD", true, CommandRequest, "BV1xx411c7mD"},
		{"点歌", false, "", ""},
		{"点歌系统真好用", false, "", ""},
		{"切歌", true, CommandSkip, ""},
		{"  切歌  ", true, CommandSkip, ""},
		{"不要切歌", false, "", ""},
	}
	for _, tc := range cases {
		cmd, ok := ParseCommand(tc.text)
		require.Equal(t, tc.ok, ok, "input=%q", tc.text)
		if ok {
			require.Equal(t, tc.kind, cmd.Kind, "input=%q", tc.text)
			require.Equal(t, tc.query, cmd.Query, "input=%q", tc.text)
		}
	}

	require.Equal(t, "BV1xx411c7mD", ExtractBilibiliBVID("https://www.bilibili.com/video/BV1xx411c7mD?p=1"))
	require.Equal(t, "", ExtractBilibiliBVID("晴天 周杰伦"))

	tracker := NewCooldownTracker()
	t0 := time.Unix(1_700_000_000, 0)
	require.True(t, tracker.Allow(1001, t0, 45*time.Second))
	require.False(t, tracker.Allow(1001, t0.Add(30*time.Second), 45*time.Second))
	require.True(t, tracker.Allow(2002, t0.Add(5*time.Second), 45*time.Second))
	require.True(t, tracker.Allow(1001, t0.Add(45*time.Second), 45*time.Second))
}

func TestLiveClientConnectsAndStreamsBrotliDanmaku(t *testing.T) {
	defer goleak.VerifyNone(t)

	serverDone := make(chan struct{})

	var wsServer *httptest.Server
	wsServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx := r.Context()
		_, authBytes, err := conn.Read(ctx)
		if err != nil {
			return
		}
		packets, err := decodePackets(authBytes)
		if err != nil || len(packets) == 0 || packets[0].Op != opAuth {
			return
		}
		_ = conn.Write(ctx, websocket.MessageBinary, encodePacket(protoInt, opAuthReply, []byte(`{"code":0}`)))

		dmInner := encodePacket(protoPlain, opMessage, []byte(`{"cmd":"DANMU_MSG","info":[[],"点歌 夜曲",[5566,"听众甲",0]]}`))
		var bbuf bytes.Buffer
		bw := brotli.NewWriter(&bbuf)
		_, _ = bw.Write(dmInner)
		_ = bw.Close()
		_ = conn.Write(ctx, websocket.MessageBinary, encodePacket(protoBrotli, opMessage, bbuf.Bytes()))
		select {
		case <-ctx.Done():
		case <-serverDone:
		}
	}))
	defer wsServer.Close()
	defer close(serverDone)

	parsedWS, err := url.Parse(wsServer.URL)
	require.NoError(t, err)
	wsPort, err := strconv.Atoi(parsedWS.Port())
	require.NoError(t, err)

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/room/v1/Room/room_init":
			_, _ = w.Write([]byte(`{"code":0,"data":{"room_id":223344,"uid":9999}}`))
		case "/x/frontend/finger/spi":
			_, _ = w.Write([]byte(`{"code":0,"data":{"b_3":"TEST-BUVID3"}}`))
		case "/x/web-interface/nav":
			_, _ = w.Write([]byte(`{"code":0,"data":{"isLogin":true,"mid":12345,"wbi_img":{"img_url":"https://i.test/abcdefghijklmnopqrstuvwxyz0123456789.png","sub_url":"https://i.test/ABCDEFGHIJKLMNOPQRSTUVWXYZ9876543210.png"}}}`))
		case "/xlive/web-room/v1/index/getDanmuInfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 0,
				"data": map[string]any{
					"token": "mock-token",
					"host_list": []map[string]any{
						{"host": parsedWS.Hostname(), "ws_port": wsPort, "wss_port": wsPort},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer apiServer.Close()

	client := NewLiveClient(apiServer.Client(), func() string { return "mock-sessdata" })
	client.apiBaseURL = apiServer.URL
	client.liveBaseURL = apiServer.URL
	client.wsScheme = "ws"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var connected SessionInfo
	received := make(chan Danmaku, 1)
	streamDone := make(chan struct{})
	go func() {
		defer close(streamDone)
		_ = client.ConnectAndStream(ctx, 123, func(info SessionInfo) {
			connected = info
		}, func(dm Danmaku) {
			received <- dm
			cancel()
		})
	}()

	select {
	case dm := <-received:
		<-streamDone
		require.Equal(t, int64(223344), connected.RealRoomID)
		require.Equal(t, int64(9999), connected.AnchorUID)
		require.Equal(t, Danmaku{UID: 5566, UserName: "听众甲", Text: "点歌 夜曲"}, dm)
	case <-time.After(4 * time.Second):
		t.Fatal("timed out waiting for streamed danmaku")
	}
}

type fakePlatformService struct {
	platform.Service
	name    string
	results map[string][]platform.Music
	byID    map[string]platform.Music
}

func (f *fakePlatformService) Name() string    { return f.name }
func (f *fakePlatformService) Available() bool { return true }
func (f *fakePlatformService) Search(_ context.Context, keyword string, _, _ int) ([]platform.Music, error) {
	return f.results[keyword], nil
}
func (f *fakePlatformService) ResolvePlayable(_ context.Context, id string) (platform.PlayableMusic, error) {
	if m, ok := f.byID[id]; ok {
		return platform.PlayableMusic{Music: m, URL: "/stream/" + id}, nil
	}
	return platform.PlayableMusic{}, context.DeadlineExceeded
}

type fakePlatformLookup map[string]platform.Service

func (f fakePlatformLookup) Service(name string) (platform.Service, bool) {
	svc, ok := f[name]
	return svc, ok
}

type fakeBroadcaster struct {
	mu       sync.Mutex
	messages []storesqlite.ChatMessage
}

func (b *fakeBroadcaster) BroadcastRoom(_ string, event string, payload any) {
	if event == "chat.message" {
		if msg, ok := payload.(storesqlite.ChatMessage); ok {
			b.mu.Lock()
			b.messages = append(b.messages, msg)
			b.mu.Unlock()
		}
	}
}
func (b *fakeBroadcaster) BroadcastAll(string, any) {}

type scriptedConnector struct {
	ch        chan Danmaku
	anchorUID int64
}

func (s *scriptedConnector) ConnectAndStream(ctx context.Context, roomID int64, onConnected func(SessionInfo), onDanmaku func(Danmaku)) error {
	if onConnected != nil {
		onConnected(SessionInfo{RealRoomID: roomID, AnchorUID: s.anchorUID})
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case dm := <-s.ch:
			onDanmaku(dm)
		}
	}
}

func TestManagerEnqueueCooldownAndSkipAuthorization(t *testing.T) {
	defer goleak.VerifyNone(t)

	ctx := context.Background()
	store, err := storesqlite.OpenStore(ctx, storesqlite.StoreConfig{
		Path: filepath.Join(t.TempDir(), "bililive.db"),
	})
	require.NoError(t, err)
	defer store.Close()
	require.NoError(t, storesqlite.EnsureCompatibleSchema(ctx, store, true))

	// Seed Lounge room
	err = store.Write(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, execErr := tx.ExecContext(ctx, `
			insert into room(id, name, owner_public_id, visibility, password_hash, password_version, system, created_at, last_active_at, deleted_at)
			values ('lounge', 'Lounge', 'SYSTEM', 'PUBLIC', null, 0, 1, 1, 1, null)
		`)
		return execErr
	})
	require.NoError(t, err)

	broadcaster := &fakeBroadcaster{}
	rtManager := realtime.NewManager(store, 64, 5*time.Second, time.Minute, broadcaster)
	defer rtManager.Close()

	platforms := fakePlatformLookup{
		"netease": &fakePlatformService{
			name: "netease",
			results: map[string][]platform.Music{
				"晴天": {{ID: "ne-1", Name: "晴天", Artists: []string{"周杰伦"}, Duration: 269000, Platform: "netease"}},
			},
		},
		"bilibili": &fakePlatformService{
			name: "bilibili",
			results: map[string][]platform.Music{
				"夜曲": {{ID: "BV1aa411c7mD", Name: "夜曲Live", Artists: []string{"Linkle"}, Duration: 200000, Platform: "bilibili"}},
			},
			byID: map[string]platform.Music{
				"BV1xx411c7mD": {ID: "BV1xx411c7mD", Name: "直达BV曲", Artists: []string{"UP主"}, Duration: 180000, Platform: "bilibili"},
			},
		},
	}

	connector := &scriptedConnector{ch: make(chan Danmaku, 16), anchorUID: 9000}
	settingsRepo := storesqlite.NewSiteSettingRepository(store)
	mgr := NewManager(settingsRepo, rtManager, platforms, connector, nil)
	defer mgr.Close()

	// Unsupported platform rejected
	_, err = mgr.Configure(ctx, "lounge", RoomConfig{Enabled: true, LiveRoomID: 8888, DefaultPlatform: "youtube", CooldownSeconds: 45})
	require.Error(t, err)

	// Valid binding persisted and started
	status, err := mgr.Configure(ctx, "lounge", RoomConfig{Enabled: true, LiveRoomID: 8888, DefaultPlatform: "netease", CooldownSeconds: 60})
	require.NoError(t, err)
	require.True(t, status.Config.Enabled)

	// Wait for connected state
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.State == StateConnected
	}, 2*time.Second, 20*time.Millisecond)

	// 1) Viewer 101 requests "晴天" -> resolved on Netease (defaultPlatform)
	connector.ch <- Danmaku{UID: 101, UserName: "观众A", Text: "点歌 晴天"}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 1
	}, 2*time.Second, 20*time.Millisecond)

	// 2) Viewer 101 immediately requests again -> blocked by 60s cooldown
	connector.ch <- Danmaku{UID: 101, UserName: "观众A", Text: "点歌 夜曲"}
	time.Sleep(120 * time.Millisecond)
	st, _ := mgr.Status(ctx, "lounge")
	require.Equal(t, int64(1), st.HandledCount)

	// 3) Viewer 202 requests "夜曲" -> Netease empty, falls back to Bilibili!
	connector.ch <- Danmaku{UID: 202, UserName: "观众B", Text: "点歌 夜曲"}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 2
	}, 2*time.Second, 20*time.Millisecond)

	// 4) Viewer 303 requests explicit BV id -> routes directly to Bilibili!
	connector.ch <- Danmaku{UID: 303, UserName: "观众C", Text: "点歌 BV1xx411c7mD"}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 3
	}, 2*time.Second, 20*time.Millisecond)

	// 5) Viewer 202 (NOT current requester 101, NOT mod, NOT anchor) tries "切歌" -> FORBIDDEN
	connector.ch <- Danmaku{UID: 202, UserName: "观众B", Text: "切歌"}
	time.Sleep(120 * time.Millisecond)
	st, _ = mgr.Status(ctx, "lounge")
	require.Equal(t, int64(3), st.HandledCount)

	// 6) Viewer 101 (current track's requester) sends "切歌" -> ALLOWED!
	connector.ch <- Danmaku{UID: 101, UserName: "观众A", Text: "切歌"}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 4
	}, 2*time.Second, 20*time.Millisecond)

	// 7) Room moderator (UID 777, IsAdmin=true) sends "切歌" on viewer 202's track -> ALLOWED!
	connector.ch <- Danmaku{UID: 777, UserName: "房管", Text: "切歌", IsAdmin: true}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 5
	}, 2*time.Second, 20*time.Millisecond)

	// 8) Broadcaster (UID 9000 == anchorUID) sends "切歌" on viewer 303's track -> ALLOWED!
	connector.ch <- Danmaku{UID: 9000, UserName: "主播", Text: "切歌"}
	require.Eventually(t, func() bool {
		st, _ := mgr.Status(ctx, "lounge")
		return st.HandledCount == 6
	}, 2*time.Second, 20*time.Millisecond)

	// Verify SYSTEM chat messages were broadcast
	broadcaster.mu.Lock()
	msgCount := len(broadcaster.messages)
	broadcaster.mu.Unlock()
	require.GreaterOrEqual(t, msgCount, 6)
}
