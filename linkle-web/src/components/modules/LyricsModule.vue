<template>
  <div class="flex h-full min-h-0 min-w-0 flex-col justify-center overflow-hidden">
    <AppleLyricsPanel
      v-if="currentMusic || player.isLoading || player.isBuffering || player.isErrorState"
      class="h-full w-full"
      :lyrics="player.lyricDetail.lyric || player.lyricText"
      :translated-lyrics="player.lyricDetail.translatedLyric"
      :romanized-lyrics="player.lyricDetail.romanizedLyric"
      :word-lyric="player.lyricDetail.wordLyric"
      :word-translated-lyric="player.lyricDetail.wordTranslatedLyric"
      :word-romanized-lyric="player.lyricDetail.wordRomanizedLyric"
      :show-translation="uiStore.showLyricTranslation"
      :show-romanization="uiStore.showLyricRomanization"
      :current-time-ms="progressMs"
      :is-playing="!player.isPaused"
      :is-dark-mode="uiStore.isDarkMode"
      :bg-color="ambientAccent"
      :lyrics-loaded="!!currentMusic"
      @toggle-translation="uiStore.toggleLyricTranslation"
      @toggle-romanization="uiStore.toggleLyricRomanization"
    />
    <section v-else class="room-waiting-stage" role="status" :aria-label="t('player.nowPlaying')">
      <div class="flex flex-col items-center justify-center gap-4 text-center">
        <span class="flex h-14 w-14 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
          <span class="material-symbols-outlined text-[26px]" aria-hidden="true">graphic_eq</span>
        </span>
        <h2 class="room-waiting-stage__title">{{ trackTitle }}</h2>
        <button v-if="openSearch" type="button" class="m3-filled-btn px-5 py-2.5 text-sm shadow-sm" @click="openSearch()">
          <span class="material-symbols-outlined text-[18px]">search</span>
          <span>{{ t('search.searchAndAdd') }}</span>
        </button>
      </div>
    </section>
  </div>
</template>

<script setup>
import { inject } from 'vue';
import { useI18n } from 'vue-i18n';
import AppleLyricsPanel from '../AppleLyricsPanel.vue';
import { useNowPlayingViewModel } from '../../composables/useNowPlayingViewModel';

const { t } = useI18n();
const openSearch = inject('openSearch', undefined);
const {
  player,
  ui: uiStore,
  music: currentMusic,
  trackTitle,
  progressMs,
  ambientAccent
} = useNowPlayingViewModel();
</script>

<style scoped>
.room-waiting-stage {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  padding: 24px clamp(16px, 3vw, 40px);
}

.room-waiting-stage__title {
  max-width: 420px;
  margin: 0;
  color: var(--m3-on-surface);
  font-size: clamp(22px, 2.2vw, 30px);
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: -0.02em;
}
</style>
