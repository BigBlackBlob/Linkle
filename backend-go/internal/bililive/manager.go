package bililive

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/platform"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/realtime"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
)

const (
	SettingKeyPrefix = "bilibili.live.room."

	PlatformNetease  = "netease"
	PlatformBilibili = "bilibili"

	DefaultCooldownSeconds = 45
	MaxCooldownSeconds     = 300

	StateDisabled   = "disabled"
	StateConnecting = "connecting"
	StateConnected  = "connected"
	StateError      = "error"
)

// RoomConfig is the persisted per-room Bilibili live danmaku configuration.
type RoomConfig struct {
	Enabled         bool   `json:"enabled"`
	LiveRoomID      int64  `json:"liveRoomId"`
	DefaultPlatform string `json:"defaultPlatform"`
	CooldownSeconds int    `json:"cooldownSeconds"`
	OverlayToken    string `json:"overlayToken,omitempty"`
}

// RoomStatus combines persisted configuration with live connection telemetry.
type RoomStatus struct {
	Config         RoomConfig `json:"config"`
	State          string     `json:"state"`
	ResolvedRoomID int64      `json:"resolvedRoomId,omitempty"`
	AnchorUID      int64      `json:"anchorUid,omitempty"`
	LastError      string     `json:"lastError,omitempty"`
	ConnectedAt    *int64     `json:"connectedAt,omitempty"`
	LastEventAt    *int64     `json:"lastEventAt,omitempty"`
	HandledCount   int64      `json:"handledCount"`
}

// PlatformLookup resolves the restricted music platforms (netease and bilibili only).
type PlatformLookup interface {
	Service(name string) (platform.Service, bool)
}

// RoomConnector abstracts LiveClient.ConnectAndStream for clean unit testing.
type RoomConnector interface {
	ConnectAndStream(ctx context.Context, roomID int64, onConnected func(SessionInfo), onDanmaku func(Danmaku)) error
}

type roomWorker struct {
	cancel    context.CancelFunc
	done      chan struct{}
	config    RoomConfig
	cooldown  *CooldownTracker
	state     string
	realID    int64
	anchorUID int64
	lastErr   string
	connAt    *int64
	lastEvtAt *int64
	handled   int64
}

// Manager coordinates per-Linkle-room Bilibili live danmaku bridges.
type Manager struct {
	settings  *storesqlite.SiteSettingRepository
	realtime  *realtime.Manager
	platforms PlatformLookup
	connector RoomConnector
	logger    *slog.Logger
	now       func() time.Time

	mu      sync.Mutex
	rootCtx context.Context
	cancel  context.CancelFunc
	workers map[string]*roomWorker
	closed  bool
}

// NewManager creates a per-room Bilibili live danmaku bridge manager.
func NewManager(
	settings *storesqlite.SiteSettingRepository,
	realtimeManager *realtime.Manager,
	platforms PlatformLookup,
	connector RoomConnector,
	logger *slog.Logger,
) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	rootCtx, cancel := context.WithCancel(context.Background())
	return &Manager{
		settings:  settings,
		realtime:  realtimeManager,
		platforms: platforms,
		connector: connector,
		logger:    logger,
		now:       time.Now,
		rootCtx:   rootCtx,
		cancel:    cancel,
		workers:   make(map[string]*roomWorker),
	}
}

// DefaultRoomConfig returns safe defaults for an unconfigured Linkle room.
func DefaultRoomConfig() RoomConfig {
	return RoomConfig{
		Enabled:         false,
		LiveRoomID:      0,
		DefaultPlatform: PlatformNetease,
		CooldownSeconds: DefaultCooldownSeconds,
	}
}

// ValidateAndNormalize enforces supported platforms (netease | bilibili) and bounds.
func ValidateAndNormalize(cfg RoomConfig) (RoomConfig, error) {
	platformName := strings.ToLower(strings.TrimSpace(cfg.DefaultPlatform))
	if platformName == "" {
		platformName = PlatformNetease
	}
	if platformName != PlatformNetease && platformName != PlatformBilibili {
		return RoomConfig{}, fmt.Errorf("unsupported defaultPlatform %q: only %q and %q are allowed", cfg.DefaultPlatform, PlatformNetease, PlatformBilibili)
	}
	cfg.DefaultPlatform = platformName
	if cfg.CooldownSeconds < 0 || cfg.CooldownSeconds > MaxCooldownSeconds {
		return RoomConfig{}, fmt.Errorf("cooldownSeconds must be between 0 and %d", MaxCooldownSeconds)
	}
	if cfg.LiveRoomID < 0 {
		return RoomConfig{}, errors.New("liveRoomId must be positive")
	}
	if cfg.Enabled && cfg.LiveRoomID <= 0 {
		return RoomConfig{}, errors.New("liveRoomId is required when bilibili live danmaku is enabled")
	}
	return cfg, nil
}

// Start restores all persisted enabled room bindings on server startup.
func (m *Manager) Start(ctx context.Context) error {
	if m.settings == nil {
		return nil
	}
	rows, err := m.settings.FindByPrefix(ctx, SettingKeyPrefix)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.Value == nil || strings.TrimSpace(*row.Value) == "" {
			continue
		}
		roomID := strings.TrimPrefix(row.Key, SettingKeyPrefix)
		if roomID == "" {
			continue
		}
		var cfg RoomConfig
		if err := json.Unmarshal([]byte(*row.Value), &cfg); err != nil {
			m.logger.Warn("ignore invalid bilibili live room config", "room", roomID, "error", err)
			continue
		}
		normalized, err := ValidateAndNormalize(cfg)
		if err != nil || !normalized.Enabled {
			continue
		}
		m.startWorker(roomID, normalized)
	}
	return nil
}

// Close terminates all active live room workers and waits for clean exit.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	m.cancel()
	workers := make([]*roomWorker, 0, len(m.workers))
	for _, w := range m.workers {
		workers = append(workers, w)
	}
	m.workers = map[string]*roomWorker{}
	m.mu.Unlock()

	for _, w := range workers {
		w.cancel()
		<-w.done
	}
}

// Status returns the persisted configuration and current runtime state for roomID.
func (m *Manager) Status(ctx context.Context, roomID string) (RoomStatus, error) {
	cfg, err := m.ensureConfigWithToken(ctx, roomID)
	if err != nil {
		return RoomStatus{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if w := m.workers[roomID]; w != nil {
		wCfg := w.config
		wCfg.OverlayToken = cfg.OverlayToken
		return RoomStatus{
			Config:         wCfg,
			State:          w.state,
			ResolvedRoomID: w.realID,
			AnchorUID:      w.anchorUID,
			LastError:      w.lastErr,
			ConnectedAt:    cloneInt64Ptr(w.connAt),
			LastEventAt:    cloneInt64Ptr(w.lastEvtAt),
			HandledCount:   w.handled,
		}, nil
	}
	return RoomStatus{
		Config: cfg,
		State:  StateDisabled,
	}, nil
}

// RotateOverlayToken replaces the read-only overlay token for roomID.
func (m *Manager) RotateOverlayToken(ctx context.Context, roomID string) (string, error) {
	cfg, err := m.loadConfig(ctx, roomID)
	if err != nil {
		return "", err
	}
	token, err := generateOverlayToken()
	if err != nil {
		return "", err
	}
	cfg.OverlayToken = token
	if err := m.saveConfig(ctx, roomID, cfg); err != nil {
		return "", err
	}
	m.mu.Lock()
	if w := m.workers[roomID]; w != nil {
		w.config.OverlayToken = token
	}
	m.mu.Unlock()
	return token, nil
}

// VerifyOverlayToken checks whether candidate matches the persisted read-only
// overlay token for roomID using constant-time comparison.
func (m *Manager) VerifyOverlayToken(ctx context.Context, roomID, candidate string) bool {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return false
	}
	cfg, err := m.loadConfig(ctx, roomID)
	if err != nil || cfg.OverlayToken == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cfg.OverlayToken), []byte(candidate)) == 1
}

// Configure validates, persists, and applies Bilibili live danmaku settings for one Linkle room.
func (m *Manager) Configure(ctx context.Context, roomID string, input RoomConfig) (RoomStatus, error) {
	cfg, err := ValidateAndNormalize(input)
	if err != nil {
		return RoomStatus{}, err
	}
	existing, err := m.loadConfig(ctx, roomID)
	if err != nil {
		return RoomStatus{}, err
	}
	if strings.TrimSpace(cfg.OverlayToken) == "" {
		cfg.OverlayToken = existing.OverlayToken
	}
	if strings.TrimSpace(cfg.OverlayToken) == "" {
		token, genErr := generateOverlayToken()
		if genErr != nil {
			return RoomStatus{}, genErr
		}
		cfg.OverlayToken = token
	}
	if err := m.saveConfig(ctx, roomID, cfg); err != nil {
		return RoomStatus{}, err
	}
	m.stopWorker(roomID)
	if cfg.Enabled {
		m.startWorker(roomID, cfg)
	}
	return m.Status(ctx, roomID)
}

func (m *Manager) ensureConfigWithToken(ctx context.Context, roomID string) (RoomConfig, error) {
	cfg, err := m.loadConfig(ctx, roomID)
	if err != nil {
		return cfg, err
	}
	if strings.TrimSpace(cfg.OverlayToken) != "" {
		return cfg, nil
	}
	token, err := generateOverlayToken()
	if err != nil {
		return cfg, err
	}
	cfg.OverlayToken = token
	if err := m.saveConfig(ctx, roomID, cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func generateOverlayToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// RemoveRoom stops any active bridge and deletes persisted settings when a Linkle room is deleted.
func (m *Manager) RemoveRoom(ctx context.Context, roomID string) {
	m.stopWorker(roomID)
	if m.settings != nil {
		_ = m.settings.Delete(ctx, SettingKeyPrefix+roomID)
	}
}

func (m *Manager) loadConfig(ctx context.Context, roomID string) (RoomConfig, error) {
	cfg := DefaultRoomConfig()
	if m.settings == nil {
		return cfg, nil
	}
	val, err := m.settings.FindValue(ctx, SettingKeyPrefix+roomID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return cfg, nil
		}
		return cfg, err
	}
	if val == nil || strings.TrimSpace(*val) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(*val), &cfg); err != nil {
		return DefaultRoomConfig(), nil
	}
	if normalized, err := ValidateAndNormalize(cfg); err == nil {
		return normalized, nil
	}
	return DefaultRoomConfig(), nil
}

func (m *Manager) saveConfig(ctx context.Context, roomID string, cfg RoomConfig) error {
	if m.settings == nil {
		return nil
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	text := string(encoded)
	return m.settings.Upsert(ctx, storesqlite.SiteSetting{
		Key:       SettingKeyPrefix + roomID,
		Value:     &text,
		Secret:    false,
		UpdatedAt: m.now().UnixMilli(),
	})
}

func (m *Manager) stopWorker(roomID string) {
	m.mu.Lock()
	w := m.workers[roomID]
	delete(m.workers, roomID)
	m.mu.Unlock()
	if w != nil {
		w.cancel()
		<-w.done
	}
}

func (m *Manager) startWorker(roomID string, cfg RoomConfig) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	workerCtx, cancel := context.WithCancel(m.rootCtx)
	w := &roomWorker{
		cancel:   cancel,
		done:     make(chan struct{}),
		config:   cfg,
		cooldown: NewCooldownTracker(),
		state:    StateConnecting,
	}
	m.workers[roomID] = w
	m.mu.Unlock()

	go m.runWorker(workerCtx, roomID, w)
}

func (m *Manager) runWorker(ctx context.Context, roomID string, w *roomWorker) {
	defer close(w.done)

	backoff := 2 * time.Second
	const maxBackoff = 30 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}
		m.setWorkerState(w, StateConnecting, "")
		err := m.connector.ConnectAndStream(ctx, w.config.LiveRoomID, func(info SessionInfo) {
			backoff = 2 * time.Second
			nowMS := m.now().UnixMilli()
			m.mu.Lock()
			w.state = StateConnected
			w.realID = info.RealRoomID
			w.anchorUID = info.AnchorUID
			w.lastErr = ""
			w.connAt = &nowMS
			m.mu.Unlock()
			m.logger.Info("bilibili live danmaku connected", "room", roomID, "liveRoomId", info.RealRoomID, "anchorUid", info.AnchorUID)
		}, func(dm Danmaku) {
			m.handleDanmaku(ctx, roomID, w, dm)
		})
		if ctx.Err() != nil {
			return
		}
		errMsg := "connection closed"
		if err != nil {
			errMsg = err.Error()
		}
		m.setWorkerState(w, StateError, errMsg)
		m.logger.Warn("bilibili live danmaku disconnected; retrying", "room", roomID, "liveRoomId", w.config.LiveRoomID, "retryIn", backoff, "error", errMsg)

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff = min(maxBackoff, backoff*2)
	}
}

func (m *Manager) setWorkerState(w *roomWorker, state, errMsg string) {
	m.mu.Lock()
	w.state = state
	if errMsg != "" {
		w.lastErr = errMsg
	}
	m.mu.Unlock()
}

func (m *Manager) handleDanmaku(ctx context.Context, roomID string, w *roomWorker, dm Danmaku) {
	cmd, ok := ParseCommand(dm.Text)
	if !ok {
		return
	}
	m.mu.Lock()
	anchorUID := w.anchorUID
	cfg := w.config
	m.mu.Unlock()

	viewerName := dm.UserName
	if viewerName == "" {
		if dm.UID > 0 {
			viewerName = fmt.Sprintf("B站观众%d", dm.UID)
		} else {
			viewerName = "B站观众"
		}
	}
	actorID := fmt.Sprintf("bili-live:%d", dm.UID)

	opCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	rt, err := m.realtime.Room(opCtx, roomID)
	if err != nil {
		if errors.Is(err, storesqlite.ErrRoomGone) {
			m.logger.Info("stopping bilibili live bridge for deleted room", "room", roomID)
			w.cancel()
		}
		return
	}

	switch cmd.Kind {
	case CommandRequest:
		if !w.cooldown.Allow(dm.UID, m.now(), time.Duration(cfg.CooldownSeconds)*time.Second) {
			return
		}
		music, err := m.resolveTrack(opCtx, cmd.Query, cfg.DefaultPlatform)
		if err != nil {
			m.logger.Info("bilibili live song request not found", "room", roomID, "viewer", viewerName, "query", cmd.Query, "error", err)
			return
		}
		session := account.Session{
			PublicID:    actorID,
			DisplayName: viewerName,
			Guest:       true,
		}
		if _, err := rt.Enqueue(opCtx, session, music, ""); err != nil {
			m.logger.Warn("bilibili live enqueue failed", "room", roomID, "viewer", viewerName, "track", music.Name, "error", err)
			return
		}
		m.recordHandled(w)
		_, _ = rt.AppendSystemMessage(opCtx, fmt.Sprintf("B站弹幕点歌：%s 点播了《%s》", viewerName, music.Name))

	case CommandSkip:
		// Skip is strictly restricted to broadcaster, room moderator, or the current track's requester.
		// When Bilibili masks viewer UIDs to 0 (no SESSDATA configured), we cannot verify requester identity.
		isPrivileged := (anchorUID > 0 && dm.UID == anchorUID) || dm.IsAdmin
		if !isPrivileged && dm.UID <= 0 {
			return
		}
		res, err := rt.NextAs(opCtx, actorID, isPrivileged)
		if err != nil {
			if !errors.Is(err, realtime.ErrForbidden) && !errors.Is(err, realtime.ErrControlLocked) {
				m.logger.Warn("bilibili live skip failed", "room", roomID, "viewer", viewerName, "error", err)
			}
			return
		}
		if res.Applied {
			m.recordHandled(w)
			_, _ = rt.AppendSystemMessage(opCtx, fmt.Sprintf("B站弹幕切歌：%s 切掉了当前曲目", viewerName))
		}
	}
}

func (m *Manager) recordHandled(w *roomWorker) {
	nowMS := m.now().UnixMilli()
	m.mu.Lock()
	w.handled++
	w.lastEvtAt = &nowMS
	m.mu.Unlock()
}

// resolveTrack searches strictly within Netease and Bilibili, honoring the room's
// defaultPlatform priority while routing explicit BV ids directly to Bilibili.
func (m *Manager) resolveTrack(ctx context.Context, query, defaultPlatform string) (storesqlite.Music, error) {
	if bvid := ExtractBilibiliBVID(query); bvid != "" {
		svc, ok := m.platforms.Service(PlatformBilibili)
		if !ok || !svc.Available() {
			return storesqlite.Music{}, errors.New("bilibili platform unavailable")
		}
		if resolver, ok := svc.(interface {
			ResolvePlayable(context.Context, string) (platform.PlayableMusic, error)
		}); ok {
			playable, err := resolver.ResolvePlayable(ctx, bvid)
			if err != nil {
				return storesqlite.Music{}, err
			}
			return toStoreMusic(playable.Music), nil
		}
		results, err := svc.Search(ctx, "https://www.bilibili.com/video/"+bvid, 0, 1)
		if err != nil {
			return storesqlite.Music{}, err
		}
		if len(results) == 0 || strings.TrimSpace(results[0].ID) == "" {
			return storesqlite.Music{}, fmt.Errorf("bilibili video %s not found", bvid)
		}
		return toStoreMusic(results[0]), nil
	}

	order := []string{PlatformNetease, PlatformBilibili}
	if defaultPlatform == PlatformBilibili {
		order = []string{PlatformBilibili, PlatformNetease}
	}

	var lastErr error
	for _, platformName := range order {
		svc, ok := m.platforms.Service(platformName)
		if !ok || !svc.Available() {
			continue
		}
		results, err := svc.Search(ctx, query, 0, 5)
		if err != nil {
			lastErr = err
			continue
		}
		for _, candidate := range results {
			if strings.TrimSpace(candidate.ID) != "" {
				return toStoreMusic(candidate), nil
			}
		}
	}
	if lastErr != nil {
		return storesqlite.Music{}, lastErr
	}
	return storesqlite.Music{}, fmt.Errorf("no matching track found for %q", query)
}

func toStoreMusic(m platform.Music) storesqlite.Music {
	return storesqlite.Music{
		ID:       m.ID,
		Name:     m.Name,
		Artists:  m.Artists,
		Duration: m.Duration,
		Platform: m.Platform,
		CoverURL: m.CoverURL,
	}
}

func cloneInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	cp := *v
	return &cp
}
