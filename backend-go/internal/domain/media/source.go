package media

// MediaKind classifies the source independently from the player engine.
type MediaKind string

type PreferredStream string

const (
	MediaKindAudioTrack MediaKind = "audio_track"
	MediaKindVideoTrack MediaKind = "video_track"
	MediaKindMediaFile  MediaKind = "media_file"
)

const (
	PreferredStreamAudio PreferredStream = "audio"
	PreferredStreamVideo PreferredStream = "video"
)

// Source describes a media item and its resolved playback metadata. Existing
// Music and PlayableMusic payloads remain the transport compatibility layer.
type Source struct {
	Kind            MediaKind       `json:"kind,omitempty"`
	Platform        string          `json:"platform,omitempty"`
	ID              string          `json:"id,omitempty"`
	Title           string          `json:"title,omitempty"`
	Artists         []string        `json:"artists,omitempty"`
	DurationMs      int64           `json:"durationMs,omitempty"`
	CoverURL        string          `json:"coverUrl,omitempty"`
	Container       string          `json:"container,omitempty"`
	PreferredStream PreferredStream `json:"preferredStream,omitempty"`
	PlayerType      string          `json:"playerType,omitempty"`
	EmbedID         string          `json:"embedId,omitempty"`
	URL             string          `json:"url,omitempty"`
	NeedsProxy      bool            `json:"needsProxy,omitempty"`
}

// DeriveKind keeps pre-kind queue entries compatible with the new model.
func DeriveKind(platform string) MediaKind {
	switch platform {
	case "youtube":
		return MediaKindVideoTrack
	case "local":
		return MediaKindMediaFile
	default:
		return MediaKindAudioTrack
	}
}
