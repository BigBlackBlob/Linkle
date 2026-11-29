<template>
  <VideoEmbedPlayerAdapter v-if="engine === 'video-embed'" />
  <NativeVideoPlayerAdapter v-else-if="engine === 'native-video'" />
  <YouTubePlayerAdapter v-else-if="engine === 'youtube-embed'" />
  <SoundCloudPlayerAdapter v-else-if="engine === 'soundcloud-widget'" />
  <NativeAudioPlayerAdapter v-else @youtube-fallback="useYouTubeFallback" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { resolvePlaybackEngine } from '../utils/audioEngine'
import { useRoomRuntimeStore } from '../domains/realtime/roomRuntimeStore'
import NativeAudioPlayerAdapter from './NativeAudioPlayerAdapter.vue'
import NativeVideoPlayerAdapter from './NativeVideoPlayerAdapter.vue'
import SoundCloudPlayerAdapter from './SoundCloudPlayerAdapter.vue'
import VideoEmbedPlayerAdapter from './VideoEmbedPlayerAdapter.vue'
import YouTubePlayerAdapter from './YouTubePlayerAdapter.vue'

// Mount only the active engine so inactive timers cannot overwrite its state.
const runtime = useRoomRuntimeStore()
const playbackKey = computed(() => {
  const now = runtime.nowPlaying
  return now?.music.platform === 'youtube' ? `${now.queueId}:${now.playEpoch}:${now.music.id}` : ''
})
const fallbackKey = ref('')
const engine = computed(() => resolvePlaybackEngine({
  platform: runtime.nowPlaying?.music.platform,
  playerType: runtime.nowPlaying?.music.playerType,
  playbackKey: playbackKey.value,
  fallbackKey: fallbackKey.value,
}))
watch(playbackKey, () => { fallbackKey.value = '' })
const useYouTubeFallback = () => { fallbackKey.value = playbackKey.value }
</script>
