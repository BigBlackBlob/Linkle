package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	roomdomain "github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/room"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/observability"
	storesqlite "github.com/BigBlackBlob/MusicParty/backend-go/internal/store/sqlite"
	"github.com/stretchr/testify/require"
)

func TestPlaylistDescriptionUpdates(t *testing.T) {
	store := httpStore(t)
	accounts := account.New(store)
	cfg := testConfig(t)
	insertStage5User(t, store, "owner-token", "owner", "MEMBER")
	insertStage5User(t, store, "other-token", "other", "MEMBER")
	insertStage5Room(t, store, "private-room", "PRIVATE", 3)
	insertStage5Room(t, store, "other-room", "PUBLIC", 0)
	api := NewPlaylistAPI(cfg, store, accounts, roomdomain.New(store, accounts), NewPlatformAPI(cfg))
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), api)
	personal, err := api.users.CreatePlaylist(t.Context(), "owner", "Personal")
	require.NoError(t, err)
	shared, err := api.roomPlaylists.CreatePlaylist(t.Context(), "private-room", "Shared")
	require.NoError(t, err)
	proof := signRoomAccessToken(api.roomSecret, "private-room", "other", time.Now().Add(time.Minute).UnixMilli(), 3)

	for _, tc := range []struct {
		name, listPath, playlistID, token, proof, deniedToken string
		deniedStatus                                          int
	}{
		{"personal", "/api/me/playlists", personal.ID, "owner-token", "", "other-token", http.StatusNotFound},
		{"room", "/api/rooms/private-room/playlists", shared.ID, "other-token", proof, "other-token", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := func(method, path, body, token, proof string, status int) []byte {
				t.Helper()
				response := batch2Request(handler, method, path, body, token, proof)
				require.Equal(t, status, response.Code, response.Body.String())
				return response.Body.Bytes()
			}
			path := tc.listPath + "/" + tc.playlistID + "/description"
			description := "<b>Mix</b>\n" + strings.Repeat("\U0001f3b5", 489)
			body, err := json.Marshal(map[string]string{"description": description})
			require.NoError(t, err)
			request(http.MethodPatch, path, string(body), tc.token, tc.proof, http.StatusOK)
			request(http.MethodPatch, path, `{"description":""}`, tc.deniedToken, "", tc.deniedStatus)
			tooLong, err := json.Marshal(map[string]string{"description": description + "!"})
			require.NoError(t, err)
			request(http.MethodPatch, path, string(tooLong), tc.token, tc.proof, http.StatusBadRequest)
			request(http.MethodPatch, path, `{"description":null}`, tc.token, tc.proof, http.StatusBadRequest)
			readDescription := func() string {
				var playlists []playlistView
				require.NoError(t, json.Unmarshal(request(http.MethodGet, tc.listPath, "", tc.token, tc.proof, http.StatusOK), &playlists))
				for _, playlist := range playlists {
					if playlist.ID == tc.playlistID {
						return playlist.Description
					}
				}
				t.Fatalf("playlist %s missing from list", tc.playlistID)
				return ""
			}
			require.Equal(t, description, readDescription())
			request(http.MethodPatch, path, `{"description":""}`, tc.token, tc.proof, http.StatusOK)
			require.Empty(t, readDescription())
		})
	}
	wrongRoom := batch2Request(handler, http.MethodPatch, "/api/rooms/other-room/playlists/"+shared.ID+"/description", `{"description":"Wrong room"}`, "owner-token", "")
	require.Equal(t, http.StatusNotFound, wrongRoom.Code, wrongRoom.Body.String())
}

func TestPlaylistTrackNotesUpdates(t *testing.T) {
	store := httpStore(t)
	accounts := account.New(store)
	cfg := testConfig(t)
	insertStage5User(t, store, "owner-token", "owner", "MEMBER")
	insertStage5User(t, store, "other-token", "other", "MEMBER")
	insertStage5User(t, store, "member-token", "member", "MEMBER")
	insertStage5Room(t, store, "private-room", "PRIVATE", 3)
	api := NewPlaylistAPI(cfg, store, accounts, roomdomain.New(store, accounts), NewPlatformAPI(cfg))
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), api)

	personal, err := api.users.CreatePlaylist(t.Context(), "owner", "Personal")
	require.NoError(t, err)
	shared, err := api.roomPlaylists.CreatePlaylist(t.Context(), "private-room", "Shared")
	require.NoError(t, err)

	music := &storesqlite.Music{ID: "abc", Name: "Track", Artists: []string{"Artist"}, Duration: 180, Platform: "netease"}
	personalTrack, err := api.users.AddTrackIfAbsent(t.Context(), "owner", personal.ID, music)
	require.NoError(t, err)
	require.NotNil(t, personalTrack)
	roomTrack, err := api.roomPlaylists.AddTrack(t.Context(), "private-room", shared.ID, music)
	require.NoError(t, err)
	require.NotNil(t, roomTrack)

	proof := signRoomAccessToken(api.roomSecret, "private-room", "other", time.Now().Add(time.Minute).UnixMilli(), 3)

	for _, tc := range []struct {
		name, tracksPath, trackID, token, proof, deniedToken string
		deniedStatus                                         int
	}{
		// A member who does not own the personal playlist must not change it.
		{"personal", "/api/me/playlists/" + personal.ID + "/tracks", personalTrack.ID, "owner-token", "", "other-token", http.StatusNotFound},
		// A member without a valid room access proof must not change the room playlist.
		{"room", "/api/rooms/private-room/playlists/" + shared.ID + "/tracks", roomTrack.ID, "other-token", proof, "member-token", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := func(method, path, body, token, proof string, status int) []byte {
				t.Helper()
				response := batch2Request(handler, method, path, body, token, proof)
				require.Equal(t, status, response.Code, response.Body.String())
				return response.Body.Bytes()
			}
			notesPath := tc.tracksPath + "/" + tc.trackID + "/notes"
			notes := strings.Repeat("好", 500)
			body, err := json.Marshal(map[string]string{"notes": notes})
			require.NoError(t, err)
			request(http.MethodPatch, notesPath, string(body), tc.token, tc.proof, http.StatusOK)

			// Wrong owner/no room access returns denied status
			require.NotEmpty(t, tc.deniedToken, "denied path must be exercised")
			request(http.MethodPatch, notesPath, `{"notes":"x"}`, tc.deniedToken, "", tc.deniedStatus)

			// notes > 1000 runes rejected
			tooLong, err := json.Marshal(map[string]string{"notes": strings.Repeat("x", 1001)})
			require.NoError(t, err)
			request(http.MethodPatch, notesPath, string(tooLong), tc.token, tc.proof, http.StatusBadRequest)

			// null notes rejected
			request(http.MethodPatch, notesPath, `{"notes":null}`, tc.token, tc.proof, http.StatusBadRequest)

			// verify notes persisted in track list
			var tracks []trackView
			require.NoError(t, json.Unmarshal(request(http.MethodGet, tc.tracksPath, "", tc.token, tc.proof, http.StatusOK), &tracks))
			require.Len(t, tracks, 1)
			require.Equal(t, notes, tracks[0].Notes)

			// clear notes
			request(http.MethodPatch, notesPath, `{"notes":""}`, tc.token, tc.proof, http.StatusOK)
			// A cleared note is omitted from the JSON body because trackView.Notes
			// carries `omitempty`. Decoding into the previous slice would keep the
			// old value for the absent field, so the response needs a fresh slice.
			var cleared []trackView
			require.NoError(t, json.Unmarshal(request(http.MethodGet, tc.tracksPath, "", tc.token, tc.proof, http.StatusOK), &cleared))
			require.Empty(t, cleared[0].Notes)
		})
	}
}
