<template>
  <div class="now-playing-layout flex h-full min-h-0 min-w-0 flex-col items-center overflow-hidden gap-3.5" :class="music ? 'is-playing' : 'is-empty'">
    <div
      v-if="music || player.isLoading || player.isBuffering || player.isErrorState"
      class="now-playing-cover-stage relative flex min-h-0 w-full items-center justify-center"
    >
      <div
        class="now-playing-cover relative aspect-square shrink-0 overflow-hidden rounded-xl bg-surface-container-high"
        :class="player.isPaused ? 'is-paused' : 'is-active'"
        @click="handleCoverClick"
      >
        <Transition name="np-cover">
          <CoverImage
            :key="trackKey"
            :src="currentCover"
            :alt="trackTitle"
            class="absolute inset-0 h-full w-full"
            loading="eager"
          />
        </Transition>

        <div
          v-if="platformLabel || requesterName"
          class="pointer-events-none absolute bottom-2.5 left-2.5 right-2.5 z-10 flex items-center gap-1.5"
        >
          <span class="inline-flex max-w-full items-center gap-1.5 truncate rounded-lg bg-black/60 px-2.5 py-1 font-mono text-[10px] font-bold uppercase tracking-wider text-white backdrop-blur-sm">
            <span v-if="platformLabel" class="shrink-0">{{ platformLabel }}</span>
            <span v-if="platformLabel && requesterName" class="opacity-60">·</span>
            <span v-if="requesterName" class="truncate font-sans text-[10.5px] font-semibold normal-case tracking-normal">{{ t('player.requestedBy', { name: requesterName }) }}</span>
          </span>
        </div>

        <Transition name="np-overlay">
          <div v-if="player.isLoading || player.isBuffering" class="absolute inset-0 z-20 flex flex-col items-center justify-center gap-3 bg-[var(--media-overlay)] text-on-surface backdrop-blur-md">
            <div class="h-10 w-10 animate-spin rounded-full border-[3px] border-[var(--surface-control-active)] border-t-[var(--accent)]" />
            <span class="font-mono text-[10px] font-semibold uppercase tracking-widest text-on-surface-variant">{{ player.isBuffering ? t('player.buffering') : t('player.loading') }}</span>
          </div>
        </Transition>

        <Transition name="np-overlay">
          <div v-if="player.isErrorState" class="absolute inset-x-3 bottom-3 z-20 rounded-xl border border-error/30 bg-[var(--error-soft-bg)] px-3 py-2.5 backdrop-blur-md">
            <div class="font-mono text-[10px] font-bold uppercase text-[var(--error-soft-text)]">{{ t('player.playbackError') }}</div>
            <div class="mt-0.5 text-xs text-[var(--error-soft-text)] opacity-85">{{ t('player.loadError') }}</div>
          </div>
        </Transition>
      </div>
    </div>

    <div v-else class="now-playing-cover-stage relative flex min-h-0 w-full items-center justify-center">
      <div class="now-playing-cover now-playing-cover--empty flex flex-col items-center justify-center gap-2.5 rounded-xl border border-dashed border-outline bg-surface-container-high/70 p-4 text-center">
        <span class="flex h-12 w-12 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
          <span class="material-symbols-outlined text-[24px]">music_note</span>
        </span>
      </div>
    </div>

    <div class="player-console flex min-h-0 flex-col justify-between gap-3 bg-transparent">
      <div class="player-meta flex min-h-0 flex-1 items-center">
        <Transition name="np-meta" mode="out-in">
          <div v-if="music" :key="trackKey" class="w-full min-w-0 shrink-0 text-left">
            <h1 class="track-title line-clamp-2 break-words font-extrabold text-on-surface" :title="trackTitle">{{ trackTitle }}</h1>
            <p class="mt-1 truncate text-sm font-semibold text-primary" :title="artistLine">{{ artistLine }}</p>
          </div>
          <div v-else key="idle" class="w-full min-w-0 shrink-0 text-left">
            <div class="text-base font-bold text-on-surface">{{ t('player.waiting') }}</div>
          </div>
        </Transition>
      </div>

      <div class="player-controls flex shrink-0 flex-col gap-3">
        <!-- Standard M3 Linear Progress Scrubber + m:ss Timestamps Underneath -->
        <div class="flex flex-col gap-1">
          <button
            type="button"
            class="np-seek-bar flex h-4 w-full items-center rounded-full"
            :class="canSeek ? 'is-seekable cursor-pointer' : 'cursor-not-allowed opacity-60'"
            @click="handleSeek"
            :aria-label="t('player.seek')"
            :title="canSeek ? t('player.seek') : t('player.onlyRequester')"
          >
            <span class="np-seek-track relative block w-full rounded-full bg-[var(--progress-track)]">
              <span v-if="bufferedPercent !== '0%'" class="pointer-events-none absolute inset-0 block h-full rounded-full bg-[var(--progress-loaded)] transition-[width] duration-200" :style="{ width: bufferedPercent }"></span>
              <span class="relative block h-full rounded-full bg-primary transition-[width] duration-200" :style="{ width: progressPercent }" />
              <span v-if="canSeek" class="np-seek-thumb" :style="{ left: progressPercent }" aria-hidden="true" />
            </span>
          </button>
          <div class="flex items-center justify-between font-mono text-[11px] tabular-nums text-on-surface-variant">
            <span class="inline-flex items-center gap-1">
              <span v-if="!canSeek && durationMs > 0" class="material-symbols-outlined text-[12px] opacity-60" :title="t('player.onlyRequester')">lock</span>
              <span>{{ formatShortDuration(progressMs) }}</span>
            </span>
            <span>{{ formatShortDuration(durationMs) }}</span>
          </div>
        </div>

        <!-- Standard M3 Tonal Transport Capsule (Clean Circular Play FAB — No MD3E Morph) -->
        <div class="player-transport flex w-full items-center justify-between gap-1 rounded-2xl border border-outline-variant bg-surface-container-high px-2 py-1.5">
          <button
            type="button"
            class="player-icon-button"
            :class="{ 'is-active': player.isShuffle }"
            :disabled="player.isShuffleLocked"
            @click="player.toggleShuffle"
            :aria-label="t('player.shuffle')"
            :title="t('player.shuffle')"
          >
            <Shuffle :stroke-width="1.75" aria-hidden="true" :title="playModeLabel" />
          </button>
          <button
            type="button"
            class="player-icon-button"
            :disabled="player.isSkipLocked || !player.canOperate || !player.historyCursor"
            @click="player.playPrevious"
            :aria-label="player.historyCursor ? t('player.prev') : t('player.prevUnavailable')"
            :title="player.historyCursor ? t('player.prev') : t('player.prevUnavailable')"
          >
            <SkipBack :stroke-width="1.75" aria-hidden="true" />
          </button>
          <button
            type="button"
            class="player-play-button"
            :disabled="!music || (player.isPauseLocked && !player.isPaused)"
            @click="player.togglePause"
            :aria-label="!music || player.isPaused ? t('player.play') : t('player.pause')"
            :title="!music || player.isPaused ? t('player.play') : t('player.pause')"
          >
            <Transition name="np-icon" mode="out-in">
              <Play v-if="!music || player.isPaused" key="play" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
              <Pause v-else key="pause" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
            </Transition>
          </button>
          <button
            type="button"
            class="player-icon-button"
            :disabled="player.isSkipLocked || !player.canOperate"
            @click="player.playNext"
            :aria-label="t('player.next')"
            :title="t('player.next')"
          >
            <SkipForward :stroke-width="1.75" aria-hidden="true" />
          </button>
          <button
            type="button"
            class="player-icon-button"
            :class="{ 'is-active': isLiked }"
            :disabled="!music"
            @click="toggleLike"
            :aria-label="isLiked ? t('player.unlike') : t('player.like')"
            :title="isLiked ? t('player.unlike') : t('player.like')"
          >
            <Heart :stroke-width="1.75" :fill="isLiked ? 'currentColor' : 'none'" aria-hidden="true" />
          </button>
        </div>

        <div class="player-footer-row flex w-full items-center justify-between border-t border-outline-variant pt-2.5">
          <div class="flex min-w-0 items-center gap-2">
            <span class="material-symbols-outlined text-[18px] text-primary" style="font-variation-settings: 'FILL' 1;">graphic_eq</span>
            <div class="flex items-baseline gap-1.5 truncate leading-none">
              <span class="font-mono text-xs font-bold text-primary tabular-nums">{{ activeUserCount }}</span>
              <span class="text-[11px] font-medium text-on-surface-variant">{{ t('settings.active') }}</span>
            </div>
          </div>
          <div class="flex min-w-0 items-center gap-1.5">
            <div class="flex min-w-0 items-center gap-1.5">
              <button type="button" class="player-icon-button player-icon-button--compact" @click="toggleMute" :aria-label="t('player.volume')" :title="t('player.volume')">
                <VolumeX v-if="uiStore.volume === 0" :stroke-width="1.75" aria-hidden="true" />
                <Volume2 v-else :stroke-width="1.75" aria-hidden="true" />
              </button>
              <div class="relative flex min-w-0 items-center">
                <input
                  v-model.number="uiStore.volume"
                  class="lounge-volume min-w-0 w-20"
                  min="0"
                  max="1"
                  step="0.01"
                  type="range"
                  :aria-label="t('player.volume')"
                  @focus="showVolumeValue"
                  @blur="hideVolumeValueSoon"
                  @input="showVolumeValueSoon"
                  @keydown="showVolumeValueSoon"
                  @pointerdown="showVolumeValue"
                  @pointerup="hideVolumeValueSoon"
                  @pointercancel="hideVolumeValueSoon"
                />
                <span
                  class="pointer-events-none absolute -top-7 rounded-md border border-outline-variant bg-surface-container-highest px-1.5 py-0.5 font-mono text-[10px] font-bold tabular-nums text-on-surface shadow-lg transition-[left,opacity] duration-75"
                  :style="{ left: `calc(${Math.round(uiStore.volume * 100)}% - 16px)` }"
                  :class="volumeValueVisible ? 'opacity-100' : 'opacity-0'"
                >
                  {{ Math.round(uiStore.volume * 100) }}%
                </span>
              </div>
            </div>
            <button
              type="button"
              class="player-icon-button player-icon-button--compact"
              v-if="!isQueuePlaced"
              :aria-label="t('nav.queue')"
              :title="t('nav.queue')"
              @click="openQueueModule"
            >
              <ListMusic :stroke-width="1.75" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { Shuffle, SkipBack, Play, Pause, SkipForward, Heart, VolumeX, Volume2, ListMusic } from 'lucide-vue-next';
import CoverImage from '../CoverImage.vue';
import { useNowPlayingViewModel } from '../../composables/useNowPlayingViewModel';
import { useLayoutStore } from '../../stores/layout';
import { formatShortDuration } from '../../utils/format';

const { t } = useI18n();
const layoutStore = useLayoutStore();

const {
  player,
  ui: uiStore,
  music,
  coverUrl: currentCover,
  trackTitle,
  artistLine,
  platformLabel,
  requesterName,
  durationMs,
  progressMs,
  progressPercent,
  bufferedPercent,
  canSeek,
  isLiked,
  activeUserCount,
  seekToRatio,
  toggleLike
} = useNowPlayingViewModel({ artistSeparator: ' • ' });

const volumeValueVisible = ref(false);
let volumeValueTimer: ReturnType<typeof setTimeout> | undefined;

const trackKey = computed(() => (
  music.value ? `${music.value.platform || ''}:${music.value.id || trackTitle.value}` : 'empty'
));
const isQueuePlaced = computed(() => (
  layoutStore.placedModuleIds.includes('queue-playlists')
));
const playModeLabel = computed(() => player.isShuffle ? t('player.shuffle') : t('player.listPlayback'));

const openQueueModule = () => {
  const lastCol = layoutStore.sortedColumns[layoutStore.sortedColumns.length - 1];
  if (lastCol) layoutStore.addModule('queue-playlists', lastCol.id);
};

const handleSeek = (event: MouseEvent) => {
  if (!canSeek.value || !(event.currentTarget instanceof HTMLElement)) return;
  const rect = event.currentTarget.getBoundingClientRect();
  const ratio = Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width));
  seekToRatio(ratio);
};

const handleCoverClick = () => {
  toggleLike();
};

const toggleMute = () => {
  uiStore.volume = uiStore.volume === 0 ? 0.75 : 0;
  showVolumeValueSoon();
};

const showVolumeValue = () => {
  clearTimeout(volumeValueTimer);
  volumeValueVisible.value = true;
};

const hideVolumeValueSoon = () => {
  clearTimeout(volumeValueTimer);
  volumeValueTimer = setTimeout(() => {
    volumeValueVisible.value = false;
  }, 700);
};

const showVolumeValueSoon = () => {
  showVolumeValue();
  hideVolumeValueSoon();
};

onBeforeUnmount(() => {
  clearTimeout(volumeValueTimer);
});
</script>

<style scoped>
.now-playing-layout {
  container-type: size;
  --player-console-min-height: 230px;
  justify-content: center;
}

.now-playing-layout.is-playing {
  --player-console-min-height: 260px;
}

.now-playing-cover-stage,
.player-console {
  width: min(100cqw, calc(100cqh - var(--player-console-min-height) - 16px));
  max-width: 100%;
}

.now-playing-cover-stage {
  height: min(100cqw, calc(100cqh - var(--player-console-min-height) - 16px));
  flex: none;
}

.player-console {
  min-height: var(--player-console-min-height);
  padding-bottom: 0;
  flex: 0 1 auto;
}

.player-console > * {
  width: 100%;
}

.player-footer-label {
  white-space: nowrap;
}

.track-title {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  white-space: normal;
  overflow-wrap: anywhere;
  font-family: var(--font-display, Geist, sans-serif);
  font-size: clamp(1.25rem, 1.8vw, 1.625rem);
  line-height: 1.12;
  letter-spacing: 0;
  color: var(--text-primary);
}

.player-transport > .player-icon-button {
  min-width: 24px;
  flex: 0 1 44px;
}

.lounge-volume {
  accent-color: var(--accent);
}

.lounge-volume::-webkit-slider-runnable-track {
  background: var(--volume-track);
}

.lounge-volume::-moz-range-track {
  background: var(--volume-track);
}

.now-playing-cover {
  width: min(100cqw, 100cqh);
  height: min(100cqw, 100cqh);
  aspect-ratio: 1 / 1;
  flex: none;
  border: 1px solid var(--m3-outline-variant);
  outline: 0;
  min-width: 0;
  cursor: pointer;
  transition: transform 300ms var(--motion-ease-standard),
    filter 300ms var(--motion-ease-standard),
    box-shadow 300ms var(--motion-ease-standard);
}

.now-playing-cover--empty {
  cursor: default;
  border-style: dashed;
  border-color: var(--m3-outline);
  box-shadow: none;
}

.now-playing-cover.is-paused {
  transform: scale(0.96);
  filter: saturate(0.88);
}

.now-playing-cover.is-active {
  transform: scale(1);
  filter: saturate(1);
  box-shadow: 0 14px 30px -14px rgba(0, 0, 0, 0.36);
}

:global(.light) .now-playing-cover.is-active {
  box-shadow: 0 10px 24px -10px rgba(23, 29, 26, 0.14);
}

.now-playing-cover-stage {
  container-type: size;
}

/* Progress bar hover polish */
.np-seek-track {
  height: 4px;
  transition: height var(--motion-exit) var(--motion-ease-standard);
}

.np-seek-bar.is-seekable:hover .np-seek-track,
.np-seek-bar.is-seekable:focus-visible .np-seek-track {
  height: 6px;
}

.np-seek-thumb {
  position: absolute;
  top: 50%;
  width: 10px;
  height: 10px;
  border-radius: var(--radius-full);
  background: var(--accent);
  transform: translate(-50%, -50%) scale(0.6);
  opacity: 0;
  pointer-events: none;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent);
  transition: opacity var(--motion-exit) var(--motion-ease-standard),
    transform var(--motion-exit) var(--motion-ease-standard);
}

.np-seek-bar.is-seekable:hover .np-seek-thumb,
.np-seek-bar.is-seekable:focus-visible .np-seek-thumb {
  opacity: 1;
  transform: translate(-50%, -50%) scale(1);
}

/* Restrained track-change & icon transitions */
.np-cover-enter-active,
.np-cover-leave-active {
  transition: opacity 280ms var(--motion-ease-standard);
}

.np-cover-enter-from,
.np-cover-leave-to {
  opacity: 0;
}

.np-meta-enter-active {
  transition: opacity var(--motion-enter) var(--motion-ease-standard),
    transform var(--motion-enter) var(--motion-ease-standard);
}

.np-meta-leave-active {
  transition: opacity 110ms var(--motion-ease-in);
}

.np-meta-enter-from {
  opacity: 0;
  transform: translateY(3px);
}

.np-meta-leave-to {
  opacity: 0;
}

.np-icon-enter-active,
.np-icon-leave-active {
  transition: opacity 110ms var(--motion-ease-standard),
    transform 110ms var(--motion-ease-standard);
}

.np-icon-enter-from,
.np-icon-leave-to {
  opacity: 0;
  transform: scale(0.84);
}

.np-overlay-enter-active,
.np-overlay-leave-active {
  transition: opacity var(--motion-exit) var(--motion-ease-standard);
}

.np-overlay-enter-from,
.np-overlay-leave-to {
  opacity: 0;
}
</style>
