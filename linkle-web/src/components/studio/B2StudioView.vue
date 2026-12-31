<template>
  <div class="b2-studio flex h-full w-full min-h-0 flex-col gap-3 overflow-visible">
    <!-- Upper Main Stage + Optional Standard M3 Side Sheet -->
    <div
      class="b2-stage-grid relative grid flex-1 min-h-0 w-full gap-3 overflow-hidden"
      :class="{
        'b2-stage-grid--with-sheet': showDockedSheet,
        'b2-stage-grid--focused': !showDockedSheet,
      }"
    >
      <!-- Studio Hero Card: Album Art + Editorial Lyrics -->
      <section
        class="b2-hero m3-card relative flex min-h-0 min-w-0 overflow-hidden"
        :class="{ 'b2-hero--focused': !showDockedSheet }"
        :aria-label="t('player.nowPlaying')"
      >
        <!-- Left Artwork Pedestal -->
        <div class="b2-art-col flex shrink-0 flex-col items-center justify-center">
          <div
            v-if="music || player.isLoading || player.isBuffering || player.isErrorState"
            class="b2-artwork relative aspect-square w-full overflow-hidden rounded-xl bg-surface-container-high"
            :class="player.isPaused ? 'is-paused' : 'is-active'"
            @click="toggleLike"
          >
            <Transition name="b2-fade">
              <CoverImage
                :key="trackKey"
                :src="currentCover"
                :alt="trackTitle"
                class="absolute inset-0 h-full w-full"
                loading="eager"
              />
            </Transition>

            <span
              v-if="platformLabel"
              class="b2-art-badge pointer-events-none absolute bottom-2.5 left-2.5 z-10 rounded-md bg-black/60 px-2 py-0.5 font-mono text-[10px] font-bold uppercase tracking-wider text-white backdrop-blur-sm"
            >
              {{ platformLabel }}
            </span>

            <Transition name="b2-fade">
              <div
                v-if="player.isLoading || player.isBuffering"
                class="absolute inset-0 z-20 flex flex-col items-center justify-center gap-3 bg-[var(--media-overlay)] text-on-surface backdrop-blur-md"
              >
                <div class="h-10 w-10 animate-spin rounded-full border-[3px] border-[var(--surface-control-active)] border-t-[var(--accent)]" />
                <span class="font-mono text-[10px] font-semibold uppercase tracking-widest text-on-surface-variant">
                  {{ player.isBuffering ? t('player.buffering') : t('player.loading') }}
                </span>
              </div>
            </Transition>

            <Transition name="b2-fade">
              <div
                v-if="player.isErrorState"
                class="absolute inset-x-3 bottom-3 z-20 rounded-xl border border-error/30 bg-[var(--error-soft-bg)] px-3 py-2.5 backdrop-blur-md"
              >
                <div class="font-mono text-[10px] font-bold uppercase text-[var(--error-soft-text)]">{{ t('player.playbackError') }}</div>
                <div class="mt-0.5 text-xs text-[var(--error-soft-text)] opacity-85">{{ t('player.loadError') }}</div>
              </div>
            </Transition>
          </div>

          <!-- Warm M3 Empty Artwork State (No Void, Single Clear Focal CTA in Hero) -->
          <div
            v-else
            class="b2-artwork b2-artwork--empty flex aspect-square w-full flex-col items-center justify-center gap-3 rounded-xl border border-dashed border-outline bg-surface-container-high/80 p-5 text-center"
          >
            <span class="flex h-14 w-14 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
              <span class="material-symbols-outlined text-[26px]">music_note</span>
            </span>
            <div class="text-xs font-semibold text-on-surface-variant">{{ t('player.waiting') }}</div>
          </div>
        </div>

        <!-- Right Editorial Lyrics & Track Meta Column -->
        <div class="b2-lyrics-col flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
          <!-- Meta Header Strip -->
          <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-outline-variant pb-3">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-primary">
                <span class="inline-block h-1.5 w-1.5 rounded-full bg-primary" aria-hidden="true" />
                <span class="truncate">
                  {{ music ? `${t('player.nowPlaying')} · ${platformLabel}` : currentRoomName }}
                </span>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <span
                v-if="requesterName"
                class="max-w-[160px] truncate rounded-full bg-surface-container-high px-2.5 py-0.5 text-[11px] font-medium text-on-surface-variant"
              >
                {{ t('player.requestedBy', { name: requesterName }) }}
              </span>
              <span class="rounded-full bg-surface-container-high px-2.5 py-0.5 font-mono text-[10.5px] font-semibold text-on-surface-variant tabular-nums">
                {{ activeUserCount }} {{ t('settings.active') }}
              </span>
            </div>
          </div>

          <!-- Editorial Hero Title + Synced Lyrics or Rich No-Lyrics Stage -->
          <div class="flex min-h-0 flex-1 flex-col overflow-hidden pt-3">
            <template v-if="music || player.isLoading || player.isBuffering || player.isErrorState">
              <template v-if="hasLyrics">
                <div class="shrink-0 pb-2">
                  <h1 class="truncate text-xl font-bold tracking-tight text-on-surface lg:text-2xl" :title="trackTitle">{{ trackTitle }}</h1>
                  <p class="mt-0.5 truncate text-sm font-medium text-primary" :title="artistLine">{{ artistLine }}</p>
                </div>
                <AppleLyricsPanel
                  class="min-h-0 flex-1 w-full"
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
                  :lyrics-loaded="!!music"
                  @toggle-translation="uiStore.toggleLyricTranslation"
                  @toggle-romanization="uiStore.toggleLyricRomanization"
                />
              </template>
              <div v-else class="flex flex-1 flex-col justify-center gap-3 px-1 py-4">
                <h1 class="max-w-[540px] text-2xl font-extrabold leading-tight tracking-tight text-on-surface lg:text-[32px] break-words line-clamp-2" :title="trackTitle">
                  {{ trackTitle }}
                </h1>
                <p class="max-w-[520px] truncate text-base font-semibold text-primary lg:text-lg" :title="artistLine">
                  {{ artistLine }}
                </p>
                <p class="mt-2 max-w-[420px] text-xs leading-relaxed text-on-surface-variant">
                  {{ t('player.noLyricsSubtle') }}
                </p>
              </div>
            </template>
            <div v-else class="flex h-full flex-col justify-center gap-3 px-2 py-4" role="status">
              <div class="font-mono text-[11px] font-semibold uppercase tracking-[0.12em] text-primary">
                {{ t('player.nowPlaying') }}
              </div>
              <h2 class="max-w-[480px] text-2xl font-bold leading-snug tracking-tight text-on-surface lg:text-[28px]">
                {{ t('player.waitingFirstTrack') }}
              </h2>
              <p class="max-w-[460px] text-sm leading-relaxed text-on-surface-variant">
                {{ t('player.stageReadySubtitle') }}
              </p>
              <div v-if="openSearch" class="mt-2 flex flex-wrap items-center gap-2.5">
                <button type="button" class="m3-filled-btn px-5 py-2.5 text-xs shadow-sm" @click="openSearch()">
                  <span class="material-symbols-outlined text-[16px]">search</span>
                  <span>{{ t('search.searchAndAdd') }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Docked Standard M3 Side Sheet (Desktop >= 1081px) -->
      <aside
        v-if="showDockedSheet"
        class="b2-side-sheet m3-sheet flex h-full min-h-0 min-w-0 flex-col overflow-hidden"
        :aria-label="t('queue.title')"
      >
        <QueuePlaylistsModule :include-chat="true" />
      </aside>

      <!-- Overlay Standard Side Sheet for Narrow Desktop (<= 1080px when expanded) -->
      <Transition name="b2-sheet">
        <div
          v-if="showOverlaySheet"
          class="absolute inset-0 z-30 flex justify-end bg-[var(--overlay-backdrop)] rounded-2xl"
          @click.self="uiStore.setDesktopSideSheetOpen(false)"
        >
          <aside
            class="b2-side-sheet m3-sheet h-full w-[min(360px,88%)] overflow-hidden shadow-2xl"
            :aria-label="t('queue.title')"
          >
            <QueuePlaylistsModule :include-chat="true" />
          </aside>
        </div>
      </Transition>
    </div>

    <!-- Bottom B2 Floating M3 Elevated Capsule Player Dock -->
    <div class="b2-dock-wrap flex shrink-0 justify-center px-2 pb-1.5">
      <div class="b2-floating-dock grid w-full max-w-[820px] items-center gap-4 rounded-[28px] border border-outline-variant bg-surface-container-high px-4 py-2.5">
        <!-- Left: Mini Artwork + Track Title -->
        <div class="flex min-w-0 items-center gap-3">
          <div class="relative h-10 w-10 shrink-0 overflow-hidden rounded-lg bg-surface-container-highest">
            <CoverImage
              v-if="music && currentCover"
              :src="currentCover"
              :alt="trackTitle"
              class="h-full w-full object-cover"
              loading="eager"
            />
            <div v-else class="flex h-full w-full items-center justify-center text-on-surface-variant">
              <span class="material-symbols-outlined text-[18px]">music_note</span>
            </div>
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-[13px] font-semibold leading-tight text-on-surface" :title="music ? trackTitle : t('player.waiting')">
              {{ music ? trackTitle : t('player.waiting') }}
            </div>
            <div class="mt-0.5 truncate text-[11px] text-on-surface-variant" :title="music ? artistLine : currentRoomName">
              {{ music ? artistLine : currentRoomName }}
            </div>
          </div>
        </div>

        <!-- Center: Transport Controls + Standard M3 Linear Slider -->
        <div class="flex min-w-0 flex-col items-center gap-1.5">
          <div class="flex items-center gap-1">
            <button
              type="button"
              class="b2-dock-icon-btn"
              :class="{ 'is-active': player.isShuffle }"
              :disabled="player.isShuffleLocked"
              @click="player.toggleShuffle"
              :aria-label="t('player.shuffle')"
              :title="t('player.shuffle')"
            >
              <Shuffle :size="16" :stroke-width="1.8" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="b2-dock-icon-btn"
              :disabled="player.isSkipLocked || !player.canOperate || !player.historyCursor"
              @click="player.playPrevious"
              :aria-label="player.historyCursor ? t('player.prev') : t('player.prevUnavailable')"
              :title="player.historyCursor ? t('player.prev') : t('player.prevUnavailable')"
            >
              <SkipBack :size="17" :stroke-width="1.8" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="b2-fab-play player-play-button"
              :disabled="!music || (player.isPauseLocked && !player.isPaused)"
              @click="player.togglePause"
              :aria-label="!music || player.isPaused ? t('player.play') : t('player.pause')"
              :title="!music || player.isPaused ? t('player.play') : t('player.pause')"
            >
              <Play v-if="!music || player.isPaused" :size="18" :stroke-width="1.9" fill="currentColor" aria-hidden="true" />
              <Pause v-else :size="18" :stroke-width="1.9" fill="currentColor" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="b2-dock-icon-btn"
              :disabled="player.isSkipLocked || !player.canOperate || (!music && runtime.queue.length === 0)"
              @click="player.playNext"
              :aria-label="t('player.next')"
              :title="t('player.next')"
            >
              <SkipForward :size="17" :stroke-width="1.8" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="b2-dock-icon-btn"
              :class="{ 'is-active': isLiked }"
              :disabled="!music"
              @click="toggleLike"
              :aria-label="isLiked ? t('player.unlike') : t('player.like')"
              :title="isLiked ? t('player.unlike') : t('player.like')"
            >
              <Heart :size="16" :stroke-width="1.8" :fill="isLiked ? 'currentColor' : 'none'" aria-hidden="true" />
            </button>
          </div>

          <div class="flex w-full items-center gap-2">
            <div class="flex w-11 items-center justify-end gap-0.5">
              <span
                v-if="!canSeek && durationMs > 0"
                class="material-symbols-outlined text-[11px] text-on-surface-variant opacity-60"
                :title="t('player.onlyRequester')"
              >lock</span>
              <span class="font-mono text-[10.5px] tabular-nums text-on-surface-variant">{{ formatShortDuration(progressMs) }}</span>
            </div>
            <button
              type="button"
              class="b2-seek-bar flex h-3.5 flex-1 items-center rounded-full"
              :class="canSeek ? 'is-seekable cursor-pointer' : 'cursor-not-allowed opacity-60'"
              @click="handleSeek"
              :aria-label="t('player.seek')"
              :title="canSeek ? t('player.seek') : t('player.onlyRequester')"
            >
              <span class="b2-seek-track relative block h-1 w-full rounded-full bg-[var(--progress-track)]">
                <span
                  v-if="bufferedPercent !== '0%'"
                  class="pointer-events-none absolute inset-0 block h-full rounded-full bg-[var(--progress-loaded)] transition-[width] duration-200"
                  :style="{ width: bufferedPercent }"
                />
                <span class="relative block h-full rounded-full bg-primary transition-[width] duration-200" :style="{ width: progressPercent }" />
                <span v-if="canSeek" class="b2-seek-thumb" :style="{ left: progressPercent }" aria-hidden="true" />
              </span>
            </button>
            <span class="w-10 font-mono text-[10.5px] tabular-nums text-on-surface-variant">{{ formatShortDuration(durationMs) }}</span>
          </div>
        </div>

        <!-- Right: Clean Volume Control (Play/Pause stays sole primary visual focal point) -->
        <div class="flex shrink-0 items-center justify-end gap-1.5">
          <div class="hidden sm:flex items-center gap-1.5">
            <button
              type="button"
              class="b2-dock-icon-btn"
              @click="toggleMute"
              :aria-label="t('player.volume')"
              :title="t('player.volume')"
            >
              <VolumeX v-if="uiStore.volume === 0" :size="16" :stroke-width="1.8" aria-hidden="true" />
              <Volume2 v-else :size="16" :stroke-width="1.8" aria-hidden="true" />
            </button>
            <input
              v-model.number="uiStore.volume"
              class="w-20 lg:w-24"
              min="0"
              max="1"
              step="0.01"
              type="range"
              :aria-label="t('player.volume')"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWindowSize } from '@vueuse/core'
import { Shuffle, SkipBack, Play, Pause, SkipForward, Heart, VolumeX, Volume2 } from 'lucide-vue-next'
import CoverImage from '../CoverImage.vue'
import AppleLyricsPanel from '../AppleLyricsPanel.vue'
import QueuePlaylistsModule from '../modules/QueuePlaylistsModule.vue'
import { useNowPlayingViewModel } from '../../composables/useNowPlayingViewModel'
import { useRoomRuntimeStore } from '../../domains/realtime/roomRuntimeStore'
import { useRoomStore } from '../../stores/room'
import { formatShortDuration } from '../../utils/format'

const { t } = useI18n()
const roomStore = useRoomStore()
const runtime = useRoomRuntimeStore()
const openSearch = inject<(() => void) | undefined>('openSearch', undefined)
const { width: windowWidth } = useWindowSize()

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
  ambientAccent,
  seekToRatio,
  toggleLike,
} = useNowPlayingViewModel({ artistSeparator: ' · ' })

const isNarrowViewport = computed(() => windowWidth.value <= 1080)
const showDockedSheet = computed(() => !isNarrowViewport.value && uiStore.desktopSideSheetOpen)
const showOverlaySheet = computed(() => isNarrowViewport.value && uiStore.desktopSideSheetOpen)

// On entering narrow desktop (<=1080px), auto-collapse side sheet so focus stage never cramps.
watch(isNarrowViewport, (narrow) => {
  if (narrow && uiStore.desktopSideSheetOpen) {
    uiStore.setDesktopSideSheetOpen(false)
  }
}, { immediate: true })

const currentRoomName = computed(() => roomStore.currentRoom?.name || t('app.lounge'))
const hasLyrics = computed(() => Boolean(
  (player.lyricDetail.lyric || player.lyricText || player.lyricDetail.wordLyric || '').trim()
))
const trackKey = computed(() => (
  music.value ? `${music.value.platform || ''}:${music.value.id || trackTitle.value}` : 'empty'
))

const handleSeek = (event: MouseEvent) => {
  if (!canSeek.value || !(event.currentTarget instanceof HTMLElement)) return
  const rect = event.currentTarget.getBoundingClientRect()
  const ratio = Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width))
  seekToRatio(ratio)
}

const toggleMute = () => {
  uiStore.volume = uiStore.volume === 0 ? 0.75 : 0
}
</script>

<style scoped>
.b2-stage-grid {
  transition: grid-template-columns var(--motion-panel) var(--motion-ease-standard);
}

.b2-stage-grid--with-sheet {
  grid-template-columns: minmax(0, 1.72fr) minmax(308px, 0.96fr);
}

.b2-stage-grid--focused {
  grid-template-columns: minmax(0, 1fr);
}

.b2-hero {
  display: grid;
  grid-template-columns: clamp(190px, 21vw, 272px) minmax(0, 1fr);
  gap: clamp(18px, 2.4vw, 32px);
  padding: clamp(16px, 2vw, 26px);
  align-items: stretch;
}

.b2-hero--focused {
  grid-template-columns: clamp(220px, 26vw, 320px) minmax(0, 1fr);
  padding: clamp(20px, 2.6vw, 34px);
}

.b2-artwork {
  cursor: pointer;
  box-shadow: 0 14px 32px -12px rgba(0, 0, 0, 0.34);
  transition: transform 300ms var(--motion-ease-standard),
    filter 300ms var(--motion-ease-standard);
}

.b2-artwork--empty {
  cursor: default;
  box-shadow: none;
}

.b2-artwork.is-paused {
  transform: scale(0.96);
  filter: saturate(0.88);
}

.b2-floating-dock {
  grid-template-columns: minmax(150px, 210px) minmax(0, 1fr) auto;
  box-shadow: 0 8px 24px -6px rgba(0, 0, 0, 0.36);
}

:global(.light) .b2-floating-dock {
  box-shadow: 0 4px 14px -4px rgba(23, 29, 26, 0.10);
}

.b2-dock-icon-btn {
  display: inline-flex;
  width: 34px;
  height: 34px;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-full);
  color: var(--m3-on-surface-variant);
  transition: background-color var(--motion-exit) var(--motion-ease-standard),
    color var(--motion-exit) var(--motion-ease-standard),
    transform var(--motion-press) var(--motion-ease-out);
}

.b2-dock-icon-btn:hover:not(:disabled) {
  background: var(--m3-state-hover);
  color: var(--m3-on-surface);
}

.b2-dock-icon-btn.is-active {
  color: var(--accent);
}

.b2-dock-icon-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.b2-fab-play {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-full);
}

.b2-seek-thumb {
  position: absolute;
  top: 50%;
  width: 10px;
  height: 10px;
  border-radius: var(--radius-full);
  background: var(--accent);
  transform: translate(-50%, -50%) scale(0.85);
  opacity: 0.92;
  pointer-events: none;
  transition: opacity var(--motion-exit) var(--motion-ease-standard),
    transform var(--motion-exit) var(--motion-ease-standard);
}

.b2-seek-bar.is-seekable:hover .b2-seek-thumb,
.b2-seek-bar.is-seekable:focus-visible .b2-seek-thumb {
  opacity: 1;
  transform: translate(-50%, -50%) scale(1.15);
}

.b2-fade-enter-active,
.b2-fade-leave-active {
  transition: opacity 220ms var(--motion-ease-standard);
}

.b2-fade-enter-from,
.b2-fade-leave-to {
  opacity: 0;
}

.b2-sheet-enter-active,
.b2-sheet-leave-active {
  transition: opacity 220ms var(--motion-ease-standard);
}

.b2-sheet-enter-from,
.b2-sheet-leave-to {
  opacity: 0;
}

@media (max-width: 960px) {
  .b2-hero,
  .b2-hero--focused {
    grid-template-columns: 180px minmax(0, 1fr);
    gap: 16px;
    padding: 16px;
  }

  .b2-floating-dock {
    grid-template-columns: minmax(120px, 160px) minmax(0, 1fr) auto;
    gap: 10px;
  }
}
</style>
