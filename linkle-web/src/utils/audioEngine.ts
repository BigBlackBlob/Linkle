/**
 * Playback engine resolution for the room runtime.
 *
 * The server resolves a `playerType` per track; the frontend only has to map
 * that contract value onto the component that can render it. Unknown values
 * fall back to the native audio engine so a new server-side engine never
 * leaves the room silent.
 */
export type PlaybackEngine =
  | 'youtube-embed'
  | 'video-embed'
  | 'native-video'
  | 'soundcloud-widget'
  | 'native-audio'

export interface PlaybackEngineInput {
  platform: string | undefined
  playerType: string | undefined
  playbackKey: string
  fallbackKey: string
}

/**
 * The native YouTube audio stream failed to load, so this client retries the
 * same track through the YouTube IFrame engine.
 */
export function shouldUseYouTubeEmbed(input: PlaybackEngineInput) {
  return input.playerType === 'youtube-embed' || input.playerType === 'video-embed' || (
    input.platform === 'youtube' && input.fallbackKey !== '' && input.fallbackKey === input.playbackKey
  )
}

export function resolvePlaybackEngine(input: PlaybackEngineInput): PlaybackEngine {
  if (input.playerType === 'video-embed') return 'video-embed'
  if (input.playerType === 'native-video') return 'native-video'
  if (input.playerType === 'soundcloud-widget') return 'soundcloud-widget'
  if (input.playerType === 'youtube-embed') return 'youtube-embed'
  if (shouldUseYouTubeEmbed(input)) return 'youtube-embed'
  return 'native-audio'
}
