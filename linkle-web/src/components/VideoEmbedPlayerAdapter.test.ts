import { createApp, nextTick, type App } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import AudioEngine from './AudioEngine.vue'
import VideoEmbedPlayerAdapter from './VideoEmbedPlayerAdapter.vue'
import { useRoomRuntimeStore } from '../domains/realtime/roomRuntimeStore'
import { useAudioPlaybackStore } from '../domains/playback/audioPlaybackStore'
import { useToastStore } from '../stores/toast'
import { useUiStore } from '../stores/ui'
import { realtimeClient } from '../transport/realtimeClient'

vi.mock('../domains/playback/lyrics', () => ({ useLyricsStore: () => ({ load: vi.fn() }) }))

let app: App | undefined
let host: HTMLDivElement
let events: { onReady: () => void; onStateChange: (e: { data: number }) => void; onError: (e: { data: number }) => void }
let constructorOptions: { width: string; height: string; playerVars: Record<string, unknown> } | undefined
const video = { loadVideoById: vi.fn(), cueVideoById: vi.fn(), playVideo: vi.fn(), pauseVideo: vi.fn(), destroy: vi.fn(), getCurrentTime: () => 0, getDuration: () => 189, seekTo: vi.fn(), setVolume: vi.fn() }

function setVideoIntent() {
  const runtime = useRoomRuntimeStore()
  const now = runtime.nowPlaying!
  runtime.nowPlaying = {
    ...now,
    music: { ...now.music, playerType: 'video-embed', preferredStream: 'video', url: '' },
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.useFakeTimers()
  setActivePinia(createPinia())
  useUiStore().locale = 'zh'
  useRoomRuntimeStore().nowPlaying = {
    music: { id: '0Ojarj6nTM4', name: 'Test', artists: [], coverUrl: '', url: '', needsProxy: false, platform: 'youtube', duration: 189000, embedId: '0Ojarj6nTM4', playerType: 'video-embed' },
    queueId: 'queue-1', playEpoch: 1, currentPosition: 0, positionUpdatedAt: 0, likedUserIds: [], likeMarkers: [], sessionState: 'ready',
  }
  constructorOptions = undefined
  vi.stubGlobal('YT', { PlayerState: { PLAYING: 1, BUFFERING: 3, PAUSED: 2, ENDED: 0 }, Player: class {
    constructor(_id: string, options: { events: typeof events; width: string; height: string; playerVars: Record<string, unknown> }) {
      events = options.events
      constructorOptions = { width: options.width, height: options.height, playerVars: options.playerVars }
      return video
    }
  } })
  vi.spyOn(realtimeClient, 'send').mockReturnValue(true)
  host = document.createElement('div')
  document.body.append(host)
})

afterEach(() => {
  app?.unmount(); app = undefined
  host.remove()
  localStorage.clear()
  vi.restoreAllMocks(); vi.unstubAllGlobals(); vi.useRealTimers()
})

it('renders the visible video panel instead of the hidden audio channel', async () => {
  app = createApp(AudioEngine)
  app.mount(host)
  await nextTick()

  expect(host.querySelector('.video-embed-player-host')).not.toBeNull()
  expect(host.querySelector('.youtube-player-host')).toBeNull()
  expect(host.querySelector('audio')).toBeNull()
  expect(constructorOptions?.width).toBe('320')
  expect(constructorOptions?.height).toBe('180')
})

it('mounts the panel with the shared responsive room panel class', async () => {
  app = createApp(AudioEngine)
  app.mount(host)
  await nextTick()

  // The shared class carries the placement, so a phone keeps the picture away
  // from the room controls at the bottom of the screen.
  const panel = host.querySelector('.video-embed-player-host')!
  expect(panel.classList.contains('room-video-panel')).toBe(true)
})

it('starts the embedded video at the room position and reports playback', async () => {
  const runtime = useRoomRuntimeStore()
  runtime.remotePosition = 42000
  const ui = useUiStore()
  ui.setVolume(0.8)
  ui.setPlatformVolumeOffset('youtube', -6)

  app = createApp(VideoEmbedPlayerAdapter)
  app.mount(host)
  await nextTick()
  events.onReady()

  expect(video.setVolume).toHaveBeenCalledExactlyOnceWith(40)
  expect(video.loadVideoById).toHaveBeenCalledExactlyOnceWith({ videoId: '0Ojarj6nTM4', startSeconds: 42 })

  events.onStateChange({ data: 1 })
  expect(realtimeClient.send).toHaveBeenCalledWith('playback.started', expect.objectContaining({ playEpoch: 1, queueId: 'queue-1' }))
})

it('surfaces an embed failure once and keeps the failed state visible', async () => {
  app = createApp(VideoEmbedPlayerAdapter)
  app.mount(host)
  await nextTick()
  events.onReady()

  events.onError({ data: 150 })
  events.onError({ data: 150 })
  await vi.advanceTimersByTimeAsync(4000)

  expect(useAudioPlaybackStore().isErrorState).toBe(true)
  expect(useAudioPlaybackStore().isBuffering).toBe(false)
  expect(useToastStore().toasts).toHaveLength(1)
  expect(realtimeClient.send).toHaveBeenCalledExactlyOnceWith('playback.error', { playEpoch: 1, queueId: 'queue-1', code: 'stream-unavailable' })
})

it('keeps the audio-only YouTube track on the hidden channel', async () => {
  const runtime = useRoomRuntimeStore()
  const now = runtime.nowPlaying!
  runtime.nowPlaying = { ...now, music: { ...now.music, playerType: 'youtube-embed' } }

  app = createApp(AudioEngine)
  app.mount(host)
  await nextTick()

  expect(host.querySelector('.youtube-player-host')).not.toBeNull()
  expect(host.querySelector('.video-embed-player-host')).toBeNull()
  expect(constructorOptions?.width).toBe('1')
})

it('switches to the video engine when the room starts a video track', async () => {
  const runtime = useRoomRuntimeStore()
  const now = runtime.nowPlaying!
  runtime.nowPlaying = { ...now, music: { ...now.music, playerType: 'youtube-embed' } }

  app = createApp(AudioEngine)
  app.mount(host)
  await nextTick()
  expect(host.querySelector('.video-embed-player-host')).toBeNull()

  setVideoIntent()
  await nextTick()
  expect(host.querySelector('.video-embed-player-host')).not.toBeNull()
  expect(host.querySelector('.youtube-player-host')).toBeNull()
})
