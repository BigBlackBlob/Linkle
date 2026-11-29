<template>
  <div class="native-video-player-host">
    <video
      ref="videoRef"
      class="native-video-player-host__media"
      :src="videoSrc"
      crossorigin="anonymous"
      preload="auto"
      playsinline
      @error="onError"
      @waiting="onStalled"
      @stalled="onStalled"
      @playing="onPlaying"
      @ended="onEnded"
      @canplay="onCanPlay"
    ></video>
  </div>
  <button
    v-if="needsUserGesture"
    type="button"
    class="fixed bottom-24 left-1/2 z-[var(--z-toast)] -translate-x-1/2 rounded-full bg-primary px-5 py-3 text-sm font-black text-on-primary shadow-xl shadow-black/20"
    @click="safePlay"
  >
    {{ ui.locale === 'zh' ? '点击启用声音' : 'Tap to enable sound' }}
  </button>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useAudioPlayerAdapter } from '../composables/useAudioPlayerAdapter'
import { useUiStore } from '../stores/ui'
import { useToastStore } from '../stores/toast'
import { getEffectiveVolume } from '../utils/playbackVolume'
import { withPlaybackToken } from '../utils/audioUrl'

// The native video engine renders a direct video URL with a plain <video>
// element. No platform currently emits `native-video`; the engine exists so a
// direct-link source has a home that is independent of the iframe channel.
const player = useAudioPlayerAdapter()
const ui = useUiStore()
const toast = useToastStore()

const videoRef = ref<HTMLVideoElement | null>(null)
const needsUserGesture = ref(false)

const videoSrc = computed(() => withPlaybackToken(player.nowPlaying?.music))
const effectiveVolume = computed(() => getEffectiveVolume(
  ui.volume,
  ui.getPlatformVolumeOffset(player.nowPlaying?.music?.platform),
))

let syncInterval: ReturnType<typeof setInterval> | undefined
let destroyed = false

function clearSync() {
  if (syncInterval) clearInterval(syncInterval)
  syncInterval = undefined
}

function currentPositionMs(): number {
  return Math.round((videoRef.value?.currentTime ?? 0) * 1000)
}

function seekToRoomPosition() {
  const media = videoRef.value
  if (!media) return
  const targetMs = player.getCurrentProgress()
  if (!Number.isFinite(targetMs) || targetMs < 0) return
  try {
    if (media.readyState >= 1) media.currentTime = targetMs / 1000
  } catch {
    // A source without a seekable range simply keeps its position.
  }
  player.forceNextSyncSeek = false
}

async function safePlay() {
  const media = videoRef.value
  if (!media) return
  try {
    media.volume = effectiveVolume.value
    await media.play()
    needsUserGesture.value = false
    player.isErrorState = false
    player.isBuffering = false
    startSync()
  } catch (error) {
    if (error instanceof DOMException && error.name === 'NotAllowedError') {
      needsUserGesture.value = true
      return
    }
    if (error instanceof DOMException && error.name === 'AbortError') return
    onError()
  }
}

function startSync() {
  clearSync()
  syncInterval = setInterval(() => {
    player.setPlaybackPosition(currentPositionMs())
  }, 250)
}

function onCanPlay() {
  player.isBuffering = false
  if (player.forceNextSyncSeek) seekToRoomPosition()
  if (player.isPaused) {
    videoRef.value?.pause()
    return
  }
  void safePlay()
}

function onPlaying() {
  player.isBuffering = false
  const now = player.nowPlaying
  if (!now?.queueId) return
  player.reportPlayback('playback.started', {
    playEpoch: now.playEpoch,
    queueId: now.queueId,
    positionMs: currentPositionMs(),
    clientTime: player.serverNow(),
    durationMs: Math.round((videoRef.value?.duration ?? 0) * 1000),
  })
}

function onStalled() {
  player.isBuffering = true
  const now = player.nowPlaying
  if (!now?.queueId) return
  player.reportPlayback('playback.stalled', {
    playEpoch: now.playEpoch,
    queueId: now.queueId,
    positionMs: currentPositionMs(),
  })
}

function onEnded() {
  clearSync()
  player.isBuffering = false
  const now = player.nowPlaying
  if (now?.queueId) player.reportPlayback('playback.ended', { playEpoch: now.playEpoch, queueId: now.queueId })
}

function onError() {
  clearSync()
  player.isBuffering = false
  player.isErrorState = true
  const now = player.nowPlaying
  toast.add({
    title: 'Video',
    message: ui.locale === 'zh' ? '视频流无法播放。' : 'The video stream could not be played.',
    type: 'error',
    duration: 10000,
  })
  if (now?.queueId) {
    player.reportPlayback('playback.error', {
      playEpoch: now.playEpoch,
      queueId: now.queueId,
      code: 'stream-unavailable',
    })
  }
}

watch(effectiveVolume, (volume) => {
  if (videoRef.value) videoRef.value.volume = volume
})

watch(() => player.isPaused, (paused) => {
  const media = videoRef.value
  if (!media) return
  if (paused) {
    clearSync()
    media.pause()
    return
  }
  void safePlay()
})

watch(() => player.forceNextSyncSeek, (shouldSeek) => {
  if (shouldSeek) seekToRoomPosition()
})

watch(() => player.nowPlaying?.music?.id, () => {
  clearSync()
  needsUserGesture.value = false
  player.isErrorState = false
  player.isBuffering = false
})

onMounted(() => {
  const media = videoRef.value
  if (!media) return
  media.volume = effectiveVolume.value
  if (!player.isPaused) void safePlay()
})

onUnmounted(() => {
  destroyed = true
  clearSync()
  void videoRef.value?.pause()
  player.isBuffering = false
  player.isErrorState = false
})

// The engine keeps the room clock authoritative; a drifting media element is
// corrected towards it instead of the other way around.
watch(() => player.nowPlaying?.playEpoch, () => {
  if (!destroyed) seekToRoomPosition()
})
</script>

<style scoped>
.native-video-player-host {
  position: fixed;
  right: 16px;
  bottom: 96px;
  z-index: 30;
  width: 320px;
  height: 180px;
  border-radius: var(--radius-md, 12px);
  background: #000;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.35);
  overflow: hidden;
}

.native-video-player-host__media {
  width: 100%;
  height: 100%;
  display: block;
  background: #000;
}
</style>
