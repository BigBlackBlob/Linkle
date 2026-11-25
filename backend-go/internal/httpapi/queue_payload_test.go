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
