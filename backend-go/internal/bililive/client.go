package bililive

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultAPIBaseURL  = "https://api.bilibili.com"
	defaultLiveBaseURL = "https://api.live.bilibili.com"
	liveUserAgent      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

	heartbeatInterval = 30 * time.Second
	authTimeout       = 10 * time.Second
)

var wbiMixinTable = []int{
	46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35,
	27, 43, 5, 49, 33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13,
	37, 48, 7, 16, 24, 55, 40, 61, 26, 17, 0, 1, 60, 51, 30, 4,
	22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11, 36, 20, 34, 44, 52,
}

type roomInitInfo struct {
	RealRoomID int64
	AnchorUID  int64
}

type danmuHost struct {
	Host    string `json:"host"`
	WSSPort int    `json:"wss_port"`
	WSPort  int    `json:"ws_port"`
}

type danmuServerInfo struct {
	Token string
	Hosts []danmuHost
}

type navIdentity struct {
	UID      int64
	MixinKey string
}

// LiveClient resolves Bilibili live room metadata and runs a direct WebSocket danmaku loop.
type LiveClient struct {
	httpClient   *http.Client
	apiBaseURL   string
	liveBaseURL  string
	wsScheme     string // "wss" in production; overridable to "ws" in local tests
	now          func() time.Time
	cookieSource func() string
}

// NewLiveClient constructs a direct Bilibili live room connector.
func NewLiveClient(httpClient *http.Client, cookieSource func() string) *LiveClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &LiveClient{
		httpClient:   httpClient,
		apiBaseURL:   defaultAPIBaseURL,
		liveBaseURL:  defaultLiveBaseURL,
		wsScheme:     "wss",
		now:          time.Now,
		cookieSource: cookieSource,
	}
}

// SessionInfo carries resolved room metadata once connected.
type SessionInfo struct {
	RealRoomID int64
	AnchorUID  int64
}

// ConnectAndStream resolves room metadata, opens a WebSocket stream, and invokes onDanmaku
// for each parsed DANMU_MSG until ctx is canceled or the connection drops.
func (c *LiveClient) ConnectAndStream(
	ctx context.Context,
	roomID int64,
	onConnected func(SessionInfo),
	onDanmaku func(Danmaku),
) error {
	initInfo, err := c.fetchRoomInit(ctx, roomID)
	if err != nil {
		return fmt.Errorf("resolve bilibili live room %d: %w", roomID, err)
	}
	cookie := c.buildCookie(ctx)
	identity, err := c.fetchNavIdentity(ctx, cookie)
	if err != nil {
		return fmt.Errorf("fetch bilibili WBI keys: %w", err)
	}
	buvid3 := extractCookieValue(cookie, "buvid3")
	danmuInfo, err := c.fetchDanmuInfo(ctx, initInfo.RealRoomID, cookie, identity.MixinKey)
	if err != nil {
		return fmt.Errorf("fetch bilibili danmu server info: %w", err)
	}
	if len(danmuInfo.Hosts) == 0 {
		return errors.New("bilibili returned empty danmu host list")
	}

	var lastErr error
	for _, host := range danmuInfo.Hosts {
		wsURL := c.buildWSURL(host)
		if wsURL == "" {
			continue
		}
		err := c.streamFromHost(ctx, wsURL, initInfo, identity.UID, buvid3, danmuInfo.Token, onConnected, onDanmaku)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		lastErr = err
	}
	if lastErr == nil {
		return errors.New("no reachable bilibili danmu host")
	}
	return lastErr
}

func (c *LiveClient) buildWSURL(host danmuHost) string {
	if strings.TrimSpace(host.Host) == "" {
		return ""
	}
	if c.wsScheme == "ws" {
		port := host.WSPort
		if port == 0 {
			port = host.WSSPort
		}
		if port == 0 {
			port = 80
		}
		return fmt.Sprintf("ws://%s:%d/sub", host.Host, port)
	}
	port := host.WSSPort
	if port == 0 {
		port = 443
	}
	return fmt.Sprintf("wss://%s:%d/sub", host.Host, port)
}

func (c *LiveClient) streamFromHost(
	ctx context.Context,
	wsURL string,
	info roomInitInfo,
	uid int64,
	buvid3 string,
	token string,
	onConnected func(SessionInfo),
	onDanmaku func(Danmaku),
) error {
	dialCtx, cancelDial := context.WithTimeout(ctx, authTimeout)
	defer cancelDial()

	conn, _, err := websocket.Dial(dialCtx, wsURL, &websocket.DialOptions{
		HTTPClient: c.httpClient,
		HTTPHeader: http.Header{
			"Origin":     {"https://live.bilibili.com"},
			"User-Agent": {liveUserAgent},
		},
	})
	if err != nil {
		return fmt.Errorf("dial %s: %w", wsURL, err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxDecompressedBytes)

	authPayload, err := json.Marshal(map[string]any{
		"uid":      uid,
		"roomid":   info.RealRoomID,
		"protover": 3,
		"buvid":    buvid3,
		"platform": "web",
		"type":     2,
		"key":      token,
	})
	if err != nil {
		return err
	}
	if err := conn.Write(dialCtx, websocket.MessageBinary, encodePacket(protoInt, opAuth, authPayload)); err != nil {
		return fmt.Errorf("send auth packet: %w", err)
	}

	// Wait for auth reply before entering main loop.
	if err := c.awaitAuthReply(dialCtx, conn); err != nil {
		return err
	}
	if onConnected != nil {
		onConnected(SessionInfo{RealRoomID: info.RealRoomID, AnchorUID: info.AnchorUID})
	}

	hbCtx, stopHB := context.WithCancel(ctx)
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		ticker := time.NewTicker(heartbeatInterval)
		defer ticker.Stop()
		// Send an immediate initial heartbeat as expected by Bilibili live servers.
		_ = conn.Write(hbCtx, websocket.MessageBinary, encodePacket(protoInt, opHeartbeat, []byte("[object Object]")))
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				writeCtx, cancelWrite := context.WithTimeout(hbCtx, 5*time.Second)
				err := conn.Write(writeCtx, websocket.MessageBinary, encodePacket(protoInt, opHeartbeat, []byte("[object Object]")))
				cancelWrite()
				if err != nil {
					return
				}
			}
		}
	}()
	defer func() {
		stopHB()
		<-hbDone
	}()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return fmt.Errorf("read danmu frame: %w", err)
		}
		packets, err := decodePackets(data)
		if err != nil {
			continue
		}
		for _, pkt := range packets {
			if pkt.Op != opMessage {
				continue
			}
			if dm, ok := parseDanmaku(pkt.Body); ok && onDanmaku != nil {
				onDanmaku(dm)
			}
		}
	}
}

func (c *LiveClient) awaitAuthReply(ctx context.Context, conn *websocket.Conn) error {
	_, data, err := conn.Read(ctx)
	if err != nil {
		return fmt.Errorf("read auth reply: %w", err)
	}
	packets, err := decodePackets(data)
	if err != nil {
		return fmt.Errorf("decode auth reply: %w", err)
	}
	for _, pkt := range packets {
		if pkt.Op != opAuthReply {
			continue
		}
		var reply struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(pkt.Body, &reply); err == nil && reply.Code != 0 {
			return fmt.Errorf("bilibili live auth rejected (code=%d)", reply.Code)
		}
		return nil
	}
	return nil
}

func (c *LiveClient) fetchRoomInit(ctx context.Context, roomID int64) (roomInitInfo, error) {
	endpoint := fmt.Sprintf("%s/room/v1/Room/room_init?id=%d", strings.TrimRight(c.liveBaseURL, "/"), roomID)
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			RoomID int64 `json:"room_id"`
			UID    int64 `json:"uid"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, endpoint, "", &resp); err != nil {
		return roomInitInfo{}, err
	}
	if resp.Code != 0 || resp.Data.RoomID <= 0 {
		msg := resp.Message
		if msg == "" {
			msg = fmt.Sprintf("code %d", resp.Code)
		}
		return roomInitInfo{}, fmt.Errorf("room_init failed: %s", msg)
	}
	return roomInitInfo{RealRoomID: resp.Data.RoomID, AnchorUID: resp.Data.UID}, nil
}

func (c *LiveClient) buildCookie(ctx context.Context) string {
	raw := ""
	if c.cookieSource != nil {
		raw = strings.TrimSpace(c.cookieSource())
	}
	var parts []string
	if raw != "" {
		if strings.Contains(raw, "=") {
			parts = append(parts, raw)
		} else {
			parts = append(parts, "SESSDATA="+raw)
		}
	}
	joined := strings.Join(parts, "; ")
	if extractCookieValue(joined, "buvid3") == "" {
		if buvid3 := c.fetchBuvid3(ctx); buvid3 != "" {
			parts = append(parts, "buvid3="+buvid3)
		}
	}
	return strings.Join(parts, "; ")
}

func (c *LiveClient) fetchBuvid3(ctx context.Context) string {
	endpoint := strings.TrimRight(c.apiBaseURL, "/") + "/x/frontend/finger/spi"
	var resp struct {
		Code int `json:"code"`
		Data struct {
			B3 string `json:"b_3"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, endpoint, "", &resp); err != nil || resp.Code != 0 {
		return ""
	}
	return strings.TrimSpace(resp.Data.B3)
}

func (c *LiveClient) fetchNavIdentity(ctx context.Context, cookie string) (navIdentity, error) {
	endpoint := strings.TrimRight(c.apiBaseURL, "/") + "/x/web-interface/nav"
	var resp struct {
		Data struct {
			IsLogin bool  `json:"isLogin"`
			Mid     int64 `json:"mid"`
			WBI     struct {
				ImgURL string `json:"img_url"`
				SubURL string `json:"sub_url"`
			} `json:"wbi_img"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, endpoint, cookie, &resp); err != nil {
		return navIdentity{}, err
	}
	rawKey := stemKey(resp.Data.WBI.ImgURL) + stemKey(resp.Data.WBI.SubURL)
	var builder strings.Builder
	for _, idx := range wbiMixinTable {
		if idx < len(rawKey) {
			builder.WriteByte(rawKey[idx])
		}
	}
	mixin := builder.String()
	if len(mixin) > 32 {
		mixin = mixin[:32]
	}
	uid := int64(0)
	if resp.Data.IsLogin && resp.Data.Mid > 0 {
		uid = resp.Data.Mid
	}
	return navIdentity{UID: uid, MixinKey: mixin}, nil
}

func (c *LiveClient) fetchDanmuInfo(ctx context.Context, realRoomID int64, cookie, mixinKey string) (danmuServerInfo, error) {
	values := url.Values{
		"id":   {strconv.FormatInt(realRoomID, 10)},
		"type": {"0"},
	}
	query := signWBI(values, mixinKey, c.now())
	endpoint := strings.TrimRight(c.liveBaseURL, "/") + "/xlive/web-room/v1/index/getDanmuInfo?" + query
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Token    string      `json:"token"`
			HostList []danmuHost `json:"host_list"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, endpoint, cookie, &resp); err != nil {
		return danmuServerInfo{}, err
	}
	if resp.Code != 0 {
		msg := resp.Message
		if msg == "" {
			msg = fmt.Sprintf("code %d", resp.Code)
		}
		return danmuServerInfo{}, fmt.Errorf("getDanmuInfo failed: %s", msg)
	}
	return danmuServerInfo{Token: resp.Data.Token, Hosts: resp.Data.HostList}, nil
}

func (c *LiveClient) getJSON(ctx context.Context, endpoint, cookie string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", liveUserAgent)
	req.Header.Set("Referer", "https://live.bilibili.com/")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, endpoint)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}

func stemKey(rawURL string) string {
	base := path.Base(rawURL)
	return strings.TrimSuffix(base, path.Ext(base))
}

func signWBI(values url.Values, mixinKey string, now time.Time) string {
	copied := url.Values{}
	for k, v := range values {
		copied[k] = append([]string(nil), v...)
	}
	if mixinKey == "" {
		return copied.Encode()
	}
	copied.Set("wts", strconv.FormatInt(now.Unix(), 10))
	keys := make([]string, 0, len(copied))
	for k := range copied {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, wbiEncode(k)+"="+wbiEncode(copied.Get(k)))
	}
	query := strings.Join(parts, "&")
	sum := md5.Sum([]byte(query + mixinKey))
	return query + "&w_rid=" + hex.EncodeToString(sum[:])
}

func wbiEncode(value string) string {
	filtered := strings.NewReplacer("!", "", "'", "", "(", "", ")", "", "*", "").Replace(value)
	return strings.ReplaceAll(url.QueryEscape(filtered), "+", "%20")
}

func extractCookieValue(cookieHeader, key string) string {
	for _, segment := range strings.Split(cookieHeader, ";") {
		segment = strings.TrimSpace(segment)
		k, v, ok := strings.Cut(segment, "=")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
