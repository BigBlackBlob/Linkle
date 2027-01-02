package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/bililive"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/config"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	roomdomain "github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/room"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/realtime"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/go-chi/chi/v5"
)

type RoomAPI struct {
	service       *roomdomain.Service
	authService   *account.Service
	biliLive      *bililive.Manager
	realtime      *realtime.Manager
	onlineCounter func(roomID string) int
	cfg           config.Config
	cookies       CookieFactory
}

func NewRoomAPI(service *roomdomain.Service, configs ...config.Config) *RoomAPI {
	var cfg config.Config
	if len(configs) > 0 {
		cfg = configs[0]
	}
	return &RoomAPI{service: service, cfg: cfg, cookies: CookieFactory{SecureCookies: cfg.Auth.SecureCookies}}
}

func (api *RoomAPI) SetAuthService(authService *account.Service) {
	api.authService = authService
}

func (api *RoomAPI) SetBilibiliLive(manager *bililive.Manager) {
	api.biliLive = manager
}

func (api *RoomAPI) SetRealtime(manager *realtime.Manager) {
	api.realtime = manager
}

func (api *RoomAPI) SetOnlineCounter(counter func(roomID string) int) {
	api.onlineCounter = counter
}

func (api *RoomAPI) Routes(r chi.Router) {
	r.Get("/api/rooms", Adapt(api.list))
	r.Get("/api/overlay/rooms/{roomId}", Adapt(api.getLiveOverlay))
	if api.authService != nil {
		r.With(RequireSession(api.authService)).Post("/api/rooms/{roomId}/verify", Adapt(api.verify))
	}

	// Room management requires admin
	if api.authService != nil {
		r.With(RequireAdmin(api.authService)).Get("/api/admin/rooms/overview", Adapt(api.adminRoomsOverview))
		r.With(RequireAdmin(api.authService)).Put("/api/admin/rooms/order", Adapt(api.reorderRooms))
		r.With(RequireSession(api.authService)).Put("/api/rooms/{roomId}", Adapt(api.update))
		r.With(RequireSession(api.authService)).Delete("/api/rooms/{roomId}", Adapt(api.delete))
		r.With(RequireSession(api.authService)).Get("/api/rooms/{roomId}/bilibili-live", Adapt(api.getBilibiliLive))
		r.With(RequireSession(api.authService)).Put("/api/rooms/{roomId}/bilibili-live", Adapt(api.updateBilibiliLive))
		r.With(RequireSession(api.authService)).Post("/api/rooms/{roomId}/overlay-token/rotate", Adapt(api.rotateOverlayToken))
		r.With(RequireAdmin(api.authService)).Get("/api/rooms/{roomId}/members", Adapt(api.members))
		r.With(RequireAdmin(api.authService)).Delete("/api/rooms/{roomId}/members/{publicId}", Adapt(api.removeMember))
		r.With(RequireAdmin(api.authService)).Post("/api/rooms/{roomId}/owners/{publicId}", Adapt(api.makeOwner))
		if !api.cfg.Application.Production {
			r.With(RequireAdmin(api.authService)).Post("/api/dev/rooms/{roomId}/invites", Adapt(api.createDevelopmentInvite))
		}
		r.With(RequireAdmin(api.authService)).Delete("/api/rooms/{roomId}/owners/{publicId}", Adapt(api.removeOwner))
	} else {
		// Fallback if auth service not set
		r.Get("/api/admin/rooms/overview", Adapt(api.adminRoomsOverview))
		r.Put("/api/admin/rooms/order", Adapt(api.reorderRooms))
		r.Put("/api/rooms/{roomId}", Adapt(api.update))
		r.Delete("/api/rooms/{roomId}", Adapt(api.delete))
		r.Get("/api/rooms/{roomId}/bilibili-live", Adapt(api.getBilibiliLive))
		r.Put("/api/rooms/{roomId}/bilibili-live", Adapt(api.updateBilibiliLive))
		r.Post("/api/rooms/{roomId}/overlay-token/rotate", Adapt(api.rotateOverlayToken))
		r.Get("/api/rooms/{roomId}/members", Adapt(api.members))
		r.Delete("/api/rooms/{roomId}/members/{publicId}", Adapt(api.removeMember))
		r.Post("/api/rooms/{roomId}/owners/{publicId}", Adapt(api.makeOwner))
		r.Delete("/api/rooms/{roomId}/owners/{publicId}", Adapt(api.removeOwner))
	}
}

func (api *RoomAPI) createDevelopmentInvite(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Label string `json:"label"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		return &APIError{Status: http.StatusBadRequest, Name: "invalid-request", Message: "Invalid request body"}
	}
	invite, err := api.service.CreateInvite(r.Context(), chi.URLParam(r, "roomId"), sessionToken(r), request.Label)
	if err != nil {
		return err
	}
	writeJSON(w, map[string]any{"id": invite.ID, "code": invite.Secret, "roomId": invite.RoomID, "expiresAt": invite.ExpiresAt, "developmentOnly": true})
	return nil
}
func (api *RoomAPI) list(w http.ResponseWriter, r *http.Request) error {
	value, err := api.service.List(r.Context(), sessionToken(r))
	if err != nil {
		return err
	}
	if api.onlineCounter != nil {
		for index := range value {
			value[index].OnlineCount = api.onlineCounter(value[index].RoomID)
		}
	}
	if api.authService != nil {
		if session, err := api.authService.Resolve(r.Context(), sessionToken(r)); err == nil {
			roomCookie, _ := r.Cookie(RoomAccessCookieName)
			for index := range value {
				if !value[index].PrivateRoom {
					value[index].AccessGranted = true
					continue
				}
				// The creator owns the room, so they never need a room ticket for their own list entry.
				if _, canEdit := api.service.CanEdit(r.Context(), value[index].RoomID, sessionToken(r)); canEdit {
					value[index].AccessGranted = true
					continue
				}
				metadata, accessErr := api.service.Access(r.Context(), value[index].RoomID)
				value[index].AccessGranted = accessErr == nil && (session.Admin() || validRoomAccessToken(roomAccessSecret(api.cfg.Auth.RoomAccessTokenSecret), cookieValue(roomCookie), value[index].RoomID, session.PublicID, metadata.PasswordVersion, time.Now()))
			}
		}
	}
	writeJSON(w, value)
	return nil
}
func (api *RoomAPI) update(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Name                 string `json:"name"`
		IsPrivate            *bool  `json:"isPrivate"`
		Password             string `json:"password"`
		KeepExistingPassword bool   `json:"keepExistingPassword"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		return &APIError{Status: 400, Message: "Invalid request body"}
	}
	value, err := api.service.UpdateDetails(r.Context(), chi.URLParam(r, "roomId"), sessionToken(r), roomdomain.UpdateInput{Name: request.Name, Private: request.IsPrivate, Password: request.Password, KeepExistingPassword: request.KeepExistingPassword})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, account.ErrUnknownSession) {
			status = http.StatusUnauthorized
		} else if errors.Is(err, sql.ErrNoRows) {
			status = http.StatusNotFound
		} else if errors.Is(err, roomdomain.ErrUpdateForbidden) {
			status = http.StatusForbidden
		}
		WriteMappedError(w, &APIError{Status: status, Code: statusCode(status), Message: err.Error()})
		return nil
	}
	writeJSON(w, value)
	return nil
}

func (api *RoomAPI) verify(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Password string `json:"password"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		return badRequest("Invalid request body")
	}
	roomID := chi.URLParam(r, "roomId")
	metadata, session, err := api.service.VerifyAccess(r.Context(), roomID, sessionToken(r), request.Password)
	if errors.Is(err, account.ErrUnknownSession) {
		return unauthorized(w)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeRoomNotFound(w)
		return nil
	}
	if err != nil {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: roomErrorCodeInvalidPassword, Message: "Invalid room password"})
		return nil
	}
	expiresAt := time.Now().Add(time.Duration(roomAccessSeconds) * time.Second).UnixMilli()
	proof := signRoomAccessToken(roomAccessSecret(api.cfg.Auth.RoomAccessTokenSecret), roomID, session.PublicID, expiresAt, metadata.PasswordVersion)
	http.SetCookie(w, api.cookies.EstablishRoomAccess(r, proof))
	writeJSON(w, map[string]any{"roomId": roomID, "accessGranted": true, "expiresAt": expiresAt})
	return nil
}

func cookieValue(cookie *http.Cookie) string {
	if cookie == nil {
		return ""
	}
	return cookie.Value
}
func (api *RoomAPI) delete(w http.ResponseWriter, r *http.Request) error {
	deleted, err := api.service.Delete(r.Context(), chi.URLParam(r, "roomId"), sessionToken(r))
	if err != nil {
		if errors.Is(err, account.ErrUnknownSession) {
			return unauthorized(w)
		}
		return err
	}
	if !deleted {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "No permission to delete room"})
		return nil
	}
	writeJSON(w, map[string]string{"message": "ROOM DELETED"})
	return nil
}
func (api *RoomAPI) members(w http.ResponseWriter, r *http.Request) error {
	value, err := api.service.Members(r.Context(), chi.URLParam(r, "roomId"), sessionToken(r))
	return roomResult(w, value, err)
}
func (api *RoomAPI) removeMember(w http.ResponseWriter, r *http.Request) error {
	changed, err := api.service.RemoveMember(r.Context(), chi.URLParam(r, "roomId"), chi.URLParam(r, "publicId"), sessionToken(r))
	return membershipResult(w, changed, err)
}
func (api *RoomAPI) makeOwner(w http.ResponseWriter, r *http.Request) error {
	changed, err := api.service.SetOwner(r.Context(), chi.URLParam(r, "roomId"), chi.URLParam(r, "publicId"), sessionToken(r), true)
	return membershipResult(w, changed, err)
}
func (api *RoomAPI) removeOwner(w http.ResponseWriter, r *http.Request) error {
	changed, err := api.service.SetOwner(r.Context(), chi.URLParam(r, "roomId"), chi.URLParam(r, "publicId"), sessionToken(r), false)
	return membershipResult(w, changed, err)
}

func (api *RoomAPI) getBilibiliLive(w http.ResponseWriter, r *http.Request) error {
	if api.biliLive == nil {
		WriteMappedError(w, &APIError{Status: http.StatusServiceUnavailable, Code: "service-unavailable", Message: "Bilibili live integration is not enabled"})
		return nil
	}
	roomID := chi.URLParam(r, "roomId")
	if _, ok := api.service.CanEdit(r.Context(), roomID, sessionToken(r)); !ok {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "Room management permission required"})
		return nil
	}
	status, err := api.biliLive.Status(r.Context(), roomID)
	if err != nil {
		return err
	}
	writeJSON(w, status)
	return nil
}

func (api *RoomAPI) updateBilibiliLive(w http.ResponseWriter, r *http.Request) error {
	if api.biliLive == nil {
		WriteMappedError(w, &APIError{Status: http.StatusServiceUnavailable, Code: "service-unavailable", Message: "Bilibili live integration is not enabled"})
		return nil
	}
	roomID := chi.URLParam(r, "roomId")
	if _, ok := api.service.CanEdit(r.Context(), roomID, sessionToken(r)); !ok {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "Room management permission required"})
		return nil
	}
	var request bililive.RoomConfig
	if err := decodeJSONBody(r, &request); err != nil {
		WriteMappedError(w, &APIError{Status: http.StatusBadRequest, Code: statusCode(http.StatusBadRequest), Message: "Invalid request body"})
		return nil
	}
	status, err := api.biliLive.Configure(r.Context(), roomID, request)
	if err != nil {
		WriteMappedError(w, &APIError{Status: http.StatusBadRequest, Code: statusCode(http.StatusBadRequest), Message: err.Error()})
		return nil
	}
	writeJSON(w, status)
	return nil
}

func (api *RoomAPI) rotateOverlayToken(w http.ResponseWriter, r *http.Request) error {
	if api.biliLive == nil {
		WriteMappedError(w, &APIError{Status: http.StatusServiceUnavailable, Code: "service-unavailable", Message: "Bilibili live integration is not enabled"})
		return nil
	}
	roomID := chi.URLParam(r, "roomId")
	if _, ok := api.service.CanEdit(r.Context(), roomID, sessionToken(r)); !ok {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "Room management permission required"})
		return nil
	}
	token, err := api.biliLive.RotateOverlayToken(r.Context(), roomID)
	if err != nil {
		return err
	}
	writeJSON(w, map[string]string{"overlayToken": token})
	return nil
}

func (api *RoomAPI) adminRoomsOverview(w http.ResponseWriter, r *http.Request) error {
	rooms, err := api.service.List(r.Context(), sessionToken(r))
	if err != nil {
		return err
	}
	type adminRoomEntry struct {
		roomdomain.Info
		BilibiliLive *bililive.RoomStatus `json:"bilibiliLive,omitempty"`
	}
	out := make([]adminRoomEntry, 0, len(rooms))
	for _, info := range rooms {
		if api.onlineCounter != nil {
			info.OnlineCount = api.onlineCounter(info.RoomID)
		}
		info.AccessGranted = true
		entry := adminRoomEntry{Info: info}
		if api.biliLive != nil {
			if st, stErr := api.biliLive.Status(r.Context(), info.RoomID); stErr == nil {
				stCopy := st
				entry.BilibiliLive = &stCopy
			}
		}
		out = append(out, entry)
	}
	writeJSON(w, out)
	return nil
}

func (api *RoomAPI) reorderRooms(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		RoomIDs []string `json:"roomIds"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		WriteMappedError(w, &APIError{Status: http.StatusBadRequest, Code: statusCode(http.StatusBadRequest), Message: "Invalid request body"})
		return nil
	}
	if err := api.service.SetRoomOrder(r.Context(), request.RoomIDs); err != nil {
		return err
	}
	writeJSON(w, map[string]any{"roomIds": request.RoomIDs})
	return nil
}

func (api *RoomAPI) getLiveOverlay(w http.ResponseWriter, r *http.Request) error {
	if api.biliLive == nil || api.realtime == nil {
		WriteMappedError(w, &APIError{Status: http.StatusServiceUnavailable, Code: "service-unavailable", Message: "Live overlay is not available"})
		return nil
	}
	roomID := chi.URLParam(r, "roomId")
	token := r.URL.Query().Get("token")
	if !api.biliLive.VerifyOverlayToken(r.Context(), roomID, token) {
		WriteMappedError(w, &APIError{Status: http.StatusUnauthorized, Code: statusCode(http.StatusUnauthorized), Message: "Invalid overlay token"})
		return nil
	}
	rooms, err := api.service.List(r.Context(), "")
	if err != nil {
		return err
	}
	roomName := ""
	for _, item := range rooms {
		if item.RoomID == roomID {
			roomName = item.Name
			break
		}
	}
	if roomName == "" {
		WriteMappedError(w, &APIError{Status: http.StatusNotFound, Code: statusCode(http.StatusNotFound), Message: "Room not found"})
		return nil
	}
	rt, err := api.realtime.Room(r.Context(), roomID)
	if err != nil {
		if errors.Is(err, storesqlite.ErrRoomGone) {
			WriteMappedError(w, &APIError{Status: http.StatusNotFound, Code: statusCode(http.StatusNotFound), Message: "Room not found"})
			return nil
		}
		return err
	}
	snap, err := rt.OverlaySnapshot(r.Context())
	if err != nil {
		return err
	}
	liveStatus, _ := api.biliLive.Status(r.Context(), roomID)

	writeJSON(w, map[string]any{
		"roomId":          roomID,
		"roomName":        roomName,
		"serverTimestamp": snap.ServerTimestamp,
		"isPaused":        snap.IsPaused,
		"nowPlaying":      snap.NowPlaying,
		"queue":           snap.Queue,
		"bilibiliLive": map[string]any{
			"enabled":    liveStatus.Config.Enabled,
			"state":      liveStatus.State,
			"liveRoomId": liveStatus.Config.LiveRoomID,
		},
	})
	return nil
}

// roomErrorCodeLastOwner identifies the refusal to strip a room of its final owner. The
// contract requires every error body to carry a code, and this one is actionable in a way the
// generic "bad-request" is not: the caller tried to leave the room without an accountable user.
const roomErrorCodeLastOwner = "last-owner"

// roomErrorCodeInvalidPassword lets the client tell a wrong room password apart from a
// refusal, without matching on the prose message.
const roomErrorCodeInvalidPassword = "invalid-room-password"

func roomResult(w http.ResponseWriter, value any, err error) error {
	if err == nil {
		writeJSON(w, value)
		return nil
	}
	if errors.Is(err, roomdomain.ErrForbidden) {
		WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "Forbidden"})
		return nil
	}
	return err
}
func membershipResult(w http.ResponseWriter, changed bool, err error) error {
	if err != nil {
		if errors.Is(err, roomdomain.ErrForbidden) {
			WriteMappedError(w, &APIError{Status: http.StatusForbidden, Code: statusCode(http.StatusForbidden), Message: "Forbidden"})
			return nil
		}
		if errors.Is(err, roomdomain.ErrLastOwner) {
			WriteMappedError(w, &APIError{Status: http.StatusBadRequest, Code: roomErrorCodeLastOwner, Message: err.Error()})
			return nil
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeRoomNotFound(w)
			return nil
		}
		return err
	}
	if !changed {
		writeRoomNotFound(w)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
	return nil
}

func writeRoomNotFound(w http.ResponseWriter) {
	WriteMappedError(w, &APIError{Status: http.StatusNotFound, Code: statusCode(http.StatusNotFound), Message: "Room or member not found"})
}
