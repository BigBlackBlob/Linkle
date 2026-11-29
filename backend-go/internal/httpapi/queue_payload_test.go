package httpapi

import (
	"testing"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/realtime"
	"github.com/stretchr/testify/require"
)

func TestValidateQueuePayloadPreferredStream(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr error
	}{
		{name: "omitted preserves legacy behavior", payload: `{"platform":"youtube","musicId":"track","mutationId":"m1"}`},
		{name: "audio intent", payload: `{"platform":"youtube","musicId":"track","mutationId":"m1","preferredStream":"audio"}`},
		{name: "video intent", payload: `{"platform":"youtube","musicId":"track","mutationId":"m1","preferredStream":"video"}`},
		{name: "unknown intent rejected", payload: `{"platform":"youtube","musicId":"track","mutationId":"m1","preferredStream":"hls"}`, wantErr: realtime.ErrMutationInvalid},
		{name: "non-string intent rejected", payload: `{"platform":"youtube","musicId":"track","mutationId":"m1","preferredStream":true}`, wantErr: realtime.ErrMutationInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateQueuePayload("enqueue", []byte(tt.payload))
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// The stream intent has to reach album and playlist enqueues too, otherwise a
// bulk add silently drops the user's audio or video choice.
func TestValidateQueuePayloadPreferredStreamOnBulkKinds(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		payload string
		wantErr error
	}{
		{name: "album with video intent", kind: "enqueue.album", payload: `{"platform":"youtube","albumId":"album","mutationId":"m1","preferredStream":"video"}`},
		{name: "album without intent", kind: "enqueue.album", payload: `{"platform":"youtube","albumId":"album","mutationId":"m1"}`},
		{name: "playlist with audio intent", kind: "enqueue.playlist", payload: `{"platform":"youtube","playlistId":"list","mutationId":"m1","preferredStream":"audio"}`},
		{name: "playlist without intent", kind: "enqueue.playlist", payload: `{"platform":"youtube","playlistId":"list","mutationId":"m1"}`},
		{name: "room playlist with video intent", kind: "enqueue.room-playlist", payload: `{"playlistId":"list","mutationId":"m1","preferredStream":"video"}`},
		{name: "room playlist without intent", kind: "enqueue.room-playlist", payload: `{"playlistId":"list","mutationId":"m1"}`},
		{name: "album rejects unknown intent", kind: "enqueue.album", payload: `{"platform":"youtube","albumId":"album","mutationId":"m1","preferredStream":"hls"}`, wantErr: realtime.ErrMutationInvalid},
		{name: "playlist rejects non-string intent", kind: "enqueue.playlist", payload: `{"platform":"youtube","playlistId":"list","mutationId":"m1","preferredStream":true}`, wantErr: realtime.ErrMutationInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateQueuePayload(tt.kind, []byte(tt.payload))
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
