package media

import "testing"

func TestDeriveKind(t *testing.T) {
	tests := []struct {
		platform string
		want     MediaKind
	}{
		{platform: "youtube", want: MediaKindVideoTrack},
		{platform: "local", want: MediaKindMediaFile},
		{platform: "netease", want: MediaKindAudioTrack},
		{platform: "unknown", want: MediaKindAudioTrack},
	}
	for _, tt := range tests {
		if got := DeriveKind(tt.platform); got != tt.want {
			t.Errorf("DeriveKind(%q) = %q, want %q", tt.platform, got, tt.want)
		}
	}
}
