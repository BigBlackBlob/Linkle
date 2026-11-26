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

// The liked-songs list is a system playlist. Its track notes used to be
// rejected because the ownership check excluded system playlists, so the
// UPDATE matched no row and the handler answered 404. The notes belong to the
// owning member just like in a personal list, so they must be writable.
func TestPlaylistTrackNotesOnLikedSongs(t *testing.T) {
	store := httpStore(t)
	accounts := account.New(store)
	cfg := testConfig(t)
	insertStage5User(t, store, "owner-token", "owner", "MEMBER")
	insertStage5User(t, store, "other-token", "other", "MEMBER")
	api := NewPlaylistAPI(cfg, store, accounts, roomdomain.New(store, accounts), NewPlatformAPI(cfg))
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), api)

	request := func(method, path, body, token string, status int) []byte {
		t.Helper()
		response := batch2Request(handler, method, path, body, token, "")
		require.Equal(t, status, response.Code, response.Body.String())
		return response.Body.Bytes()
	}

	// Like a song, which materialises the liked-songs system playlist.
	body, err := json.Marshal(map[string]any{
		"name": "Liked Song", "artists": []string{"Artist"},
		"duration": 180, "coverUrl": "",
	})
	require.NoError(t, err)
	request(http.MethodPut, "/api/me/liked-songs/netease/liked-1", string(body), "owner-token", http.StatusOK)

	// Read the system playlist back to learn its id and the track id.
	var playlists []playlistView
	require.NoError(t, json.Unmarshal(request(http.MethodGet, "/api/me/playlists", "", "owner-token", http.StatusOK), &playlists))
	var liked playlistView
	for _, playlist := range playlists {
		if playlist.SystemKey != nil && *playlist.SystemKey == "liked-songs" {
			liked = playlist
			break
		}
	}
	require.NotEmpty(t, liked.ID, "liked-songs system playlist must be listed")

	var tracks []trackView
	require.NoError(t, json.Unmarshal(request(http.MethodGet, "/api/me/liked-songs", "", "owner-token", http.StatusOK), &tracks))
	require.Len(t, tracks, 1)
	trackID := tracks[0].ID
	require.NotEmpty(t, trackID)

	notesPath := "/api/me/playlists/" + liked.ID + "/tracks/" + trackID + "/notes"

	// The owner may write notes on a system playlist.
	notes := "循环一百遍"
	body, err = json.Marshal(map[string]string{"notes": notes})
	require.NoError(t, err)
	request(http.MethodPatch, notesPath, string(body), "owner-token", http.StatusOK)

	// The note has to be readable back from the liked-songs endpoint.
	var read []trackView
	require.NoError(t, json.Unmarshal(request(http.MethodGet, "/api/me/liked-songs", "", "owner-token", http.StatusOK), &read))
	require.Len(t, read, 1)
	require.Equal(t, notes, read[0].Notes)

	// Another member must not touch it.
	request(http.MethodPatch, notesPath, `{"notes":"x"}`, "other-token", http.StatusNotFound)

	// Clearing the note has to work as well and must survive a re-read.
	request(http.MethodPatch, notesPath, `{"notes":""}`, "owner-token", http.StatusOK)
	var cleared []trackView
	require.NoError(t, json.Unmarshal(request(http.MethodGet, "/api/me/liked-songs", "", "owner-token", http.StatusOK), &cleared))
	require.Len(t, cleared, 1)
	require.Empty(t, cleared[0].Notes)
}
