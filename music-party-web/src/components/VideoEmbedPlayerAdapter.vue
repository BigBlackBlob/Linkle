<template>
  <div class="video-embed-player-host">
    <div id="yt-video-player-container"></div>
  </div>
  <button
    v-if="needsUserGesture"
    type="button"
    class="fixed bottom-24 left-1/2 z-[var(--z-toast)] -translate-x-1/2 rounded-full bg-primary px-5 py-3 text-sm font-black text-on-primary shadow-xl shadow-black/20"
    @click="enableSound"
  >
    {{ ui.locale === 'zh' ? '点击启用声音' : 'Tap to enable sound' }}
  </button>
</template>

<script setup lang="ts">
import { useYouTubeIframeEngine } from '../composables/useYouTubeIframeEngine'
import { useUiStore } from '../stores/ui'

// The visible video channel: the room renders the picture for everyone, and
// the embedded player also carries the shared audio for this track.
//
// The embedded controls stay off on purpose. The room clock is authoritative
// for pause, seek and playback state, so a local YouTube control would fight
// the shared state instead of driving it.
const ui = useUiStore()
const { needsUserGesture, enableSound } = useYouTubeIframeEngine({
  containerId: 'yt-video-player-container',
  width: '320',
  height: '180',
  controls: 0,
})
</script>

<style scoped>
.video-embed-player-host {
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

.video-embed-player-host :deep(iframe) {
  width: 100%;
  height: 100%;
  border: 0;
}
</style>
