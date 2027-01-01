<template>
  <div class="b2-studio flex h-full w-full min-h-0 flex-col gap-3 overflow-visible">
    <!-- Upper Main Stage + Draggable Handle + Optional Standard M3 Side Sheet (Studio / Split) -->
    <div
      class="b2-stage-row relative flex flex-1 min-h-0 w-full items-stretch overflow-hidden"
      :class="{
        'b2-stage-row--with-sheet': showDockedSheet,
        'b2-stage-row--focused': !showDockedSheet,
      }"
    >
      <!-- Full-Bleed Studio Hero Card: Full-Width Video OR 2-Column Lyrics OR Minimal Cover Showcase -->
      <section
        class="b2-hero b2-hero--ambient m3-card relative flex-1 min-h-0 min-w-0 overflow-hidden"
        :class="{
          'b2-hero--focused': !showDockedSheet,
          'b2-hero--has-lyrics': showLyricsStage,
          'b2-hero--video': isVideoDocked,
        }"
        :aria-label="t('player.nowPlaying')"
      >
        <!-- Full-Width Cinema Video Stage (Zero Lyrics) -->
        <div v-if="isVideoDocked" class="b2-video-stage">
          <div class="b2-video-stage__frame">
            <div class="b2-video-stage__slot-wrap overflow-hidden rounded-xl border border-outline-variant bg-black">
              <RoomVideoSlot name="stage" />
            </div>
            <div class="b2-video-stage__bar flex items-center justify-between gap-3 pt-2">
              <div class="min-w-0 flex-1 truncate text-xs text-on-surface-variant">
                <strong class="font-semibold text-on-surface">{{ trackTitle }}</strong>
                <span v-if="artistLine"> · {{ artistLine }}</span>
              </div>
              <RoomVideoToolbar class="shrink-0" />
            </div>
          </div>
        </div>

        <!-- Audio Stage: Left Artwork Pedestal + Right Pure Lyrics / Minimal Cover Showcase -->
        <template v-else>
          <div class="b2-art-col flex min-w-0 shrink-0 flex-col items-center justify-center">
            <div
              v-if="music || player.isLoading || player.isBuffering || player.isErrorState"
              class="b2-artwork relative aspect-square w-full overflow-hidden rounded-2xl bg-surface-container-high"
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
                class="b2-art-badge pointer-events-none absolute bottom-3 left-3 z-10 rounded-lg bg-black/60 px-2.5 py-1 font-mono text-[10.5px] font-bold uppercase tracking-wider text-white backdrop-blur-sm"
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

            <!-- Clean Empty Artwork Pedestal (Zero Clutter) -->
            <div
              v-else
              class="b2-artwork b2-artwork--empty flex aspect-square w-full flex-col items-center justify-center rounded-2xl border border-dashed border-outline bg-surface-container-high/70 p-6"
            >
              <span class="flex h-16 w-16 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
                <span class="material-symbols-outlined text-[30px]">music_note</span>
              </span>
            </div>

            <!-- Compact Track Anchor Below Cover When Lyrics Fill Right Column -->
            <div v-if="showLyricsStage" class="mt-4 flex w-full min-w-0 flex-col gap-2.5">
              <div class="min-w-0">
                <h1 class="track-title line-clamp-2 break-words text-lg font-extrabold leading-snug tracking-tight text-on-surface lg:text-xl" :title="trackTitle">
                  {{ trackTitle }}
                </h1>
                <div class="mt-1 flex flex-wrap items-center gap-2">
                  <p class="truncate text-sm font-semibold text-primary" :title="artistLine">{{ artistLine }}</p>
                  <span
                    v-if="requesterName"
                    class="shrink-0 rounded-full bg-surface-container-high px-2.5 py-0.5 text-[11px] font-medium text-on-surface-variant"
                  >
                    {{ t('player.requestedBy', { name: requesterName }) }}
                  </span>
                </div>
              </div>
              <div class="flex items-center gap-2 self-start rounded-full border border-outline-variant bg-surface-container/85 py-1 pl-1.5 pr-2.5">
                <div class="flex -space-x-1.5">
                  <span
                    v-for="member in stageListeners"
                    :key="member.publicId || member.name"
                    class="flex h-6 w-6 items-center justify-center rounded-full border-2 border-surface-container bg-primary-container text-[9.5px] font-bold uppercase text-on-primary-container"
                    :title="member.name"
                  >
                    {{ memberInitials(member.name) }}
                  </span>
                </div>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-full px-1.5 py-0.5 text-xs font-semibold transition-colors"
                  :class="isLiked ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:text-on-surface'"
                  :aria-label="isLiked ? t('player.unlike') : t('player.like')"
                  @click="toggleLike"
                >
                  <Heart :size="13" :stroke-width="2" :fill="isLiked ? 'currentColor' : 'none'" aria-hidden="true" />
                  <span class="tabular-nums">{{ likedCount }}</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Right Stage: Full-Height Pure Lyrics OR Automatic Minimal Cover Showcase -->
          <div
            class="b2-lyrics-col flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden"
            :class="showLyricsStage ? 'h-full self-stretch' : 'justify-center'"
          >
            <template v-if="music || player.isLoading || player.isBuffering || player.isErrorState">
              <AppleLyricsPanel
                v-if="showLyricsStage"
                class="h-full min-h-0 flex-1 w-full"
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

              <!-- Automatic Minimal Cover Showcase (Default When No Lyrics OR Lyrics Toggled OFF) -->
              <div v-else class="flex min-h-0 flex-col justify-center gap-6 py-2">
                <div class="min-w-0">
                  <h1 class="track-title max-w-[580px] text-3xl font-extrabold leading-[1.12] tracking-tight text-on-surface lg:text-[40px] break-words line-clamp-2" :title="trackTitle">
                    {{ trackTitle }}
                  </h1>
                  <div class="mt-2.5 flex flex-wrap items-center gap-2.5">
                    <p class="truncate text-lg font-semibold text-primary lg:text-xl" :title="artistLine">{{ artistLine }}</p>
                    <span
                      v-if="requesterName"
                      class="rounded-full bg-surface-container-high px-3 py-0.5 text-xs font-medium text-on-surface-variant"
                    >
                      {{ t('player.requestedBy', { name: requesterName }) }}
                    </span>
                  </div>
                </div>

                <!-- Compact Visual Footer: Up Next Card + Listener Avatars & Like Pill -->
                <div class="flex flex-wrap items-center gap-3 pt-2">
                  <div
                    v-if="upNextTrack"
                    class="flex min-w-0 max-w-[300px] items-center gap-3 rounded-2xl border border-outline-variant bg-surface-container/85 px-3 py-2"
                  >
                    <CoverImage
                      :src="upNextTrack.coverUrl"
                      :alt="upNextTrack.name"
                      class="h-10 w-10 shrink-0 rounded-lg"
                    />
                    <div class="min-w-0 flex-1">
                      <div class="font-mono text-[9.5px] font-bold uppercase tracking-[0.1em] text-primary">{{ t('queue.upNext') }}</div>
                      <div class="truncate text-xs font-semibold text-on-surface">{{ upNextTrack.name }}</div>
                    </div>
                  </div>

                  <div class="flex items-center gap-2.5 rounded-full border border-outline-variant bg-surface-container/85 py-1.5 pl-2 pr-3">
                    <div class="flex -space-x-1.5">
                      <span
                        v-for="member in stageListeners"
                        :key="member.publicId || member.name"
                        class="flex h-7 w-7 items-center justify-center rounded-full border-2 border-surface-container bg-primary-container text-[10px] font-bold uppercase text-on-primary-container"
                        :title="member.name"
                      >
                        {{ memberInitials(member.name) }}
                      </span>
                    </div>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-semibold transition-colors"
                      :class="isLiked ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:text-on-surface'"
                      :aria-label="isLiked ? t('player.unlike') : t('player.like')"
                      @click="toggleLike"
                    >
                      <Heart :size="14" :stroke-width="2" :fill="isLiked ? 'currentColor' : 'none'" aria-hidden="true" />
                      <span class="tabular-nums">{{ likedCount }}</span>
                    </button>
                  </div>
                </div>
              </div>
            </template>

            <!-- Clean Empty State (Zero Verbose Subtitle) -->
            <div v-else class="flex flex-col items-start justify-center gap-4 py-4" role="status">
              <h2 class="max-w-[460px] text-3xl font-extrabold leading-tight tracking-tight text-on-surface lg:text-[36px]">
                {{ t('player.waitingFirstTrack') }}
              </h2>
              <button v-if="openSearch" type="button" class="m3-filled-btn px-6 py-2.5 text-sm shadow-sm" @click="openSearch()">
                <span class="material-symbols-outlined text-[18px]">search</span>
                <span>{{ t('search.searchAndAdd') }}</span>
              </button>
            </div>
          </div>
        </template>
      </section>

      <!-- Draggable Vertical Divider Between Stage and Docked Side Sheet -->
      <div
        v-if="showDockedSheet"
        class="b2-resize-handle"
        :class="{ 'is-dragging': isResizingSide }"
        role="separator"
        aria-orientation="vertical"
        :aria-label="t('layout.workspace.resizeHandle')"
        :title="t('layout.workspace.resizeHandle')"
        @pointerdown="startResizeSide"
      />

      <!-- Docked Side Sheet Column: Single Studio Sheet OR Vertical Split (Queue/Playlists + Live Chat) -->
      <div
        v-if="showDockedSheet"
        class="b2-side-col flex h-full min-h-0 shrink-0 flex-col gap-3 overflow-hidden"
        :style="{ width: `${uiStore.desktopSideSheetWidth}px` }"
      >
        <aside
          v-if="!isSplitMode"
          class="b2-side-sheet m3-sheet flex h-full min-h-0 min-w-0 flex-col overflow-hidden"
          :aria-label="t('queue.title')"
        >
          <QueuePlaylistsModule :include-chat="true" />
        </aside>

        <template v-else>
          <aside
            class="b2-side-sheet m3-sheet flex min-h-0 min-w-0 flex-[1.12] flex-col overflow-hidden"
            :aria-label="t('queue.title')"
          >
            <QueuePlaylistsModule :include-chat="false" />
          </aside>
          <aside
            class="b2-side-sheet m3-sheet flex min-h-0 min-w-0 flex-[0.88] flex-col overflow-hidden"
            :aria-label="t('chat.title')"
          >
            <ChatModule :embedded="true" class="h-full min-h-0" />
          </aside>
        </template>
      </div>

      <!-- Overlay Side Sheet for Narrow Desktop (<= 1080px when Studio or Split selected) -->
      <Transition name="b2-sheet">
        <div
          v-if="showOverlaySheet"
          class="absolute inset-0 z-30 flex justify-end rounded-2xl bg-[var(--overlay-backdrop)]"
          @click.self="uiStore.setNarrowOverlayOpen(false)"
        >
          <div class="flex h-full w-[min(360px,88%)] flex-col gap-3 overflow-hidden p-0">
            <aside
              v-if="!isSplitMode"
              class="b2-side-sheet m3-sheet h-full w-full overflow-hidden shadow-2xl"
              :aria-label="t('queue.title')"
            >
              <QueuePlaylistsModule :include-chat="true" />
            </aside>
            <template v-else>
              <aside
                class="b2-side-sheet m3-sheet flex min-h-0 flex-[1.1] flex-col overflow-hidden shadow-2xl"
                :aria-label="t('queue.title')"
              >
                <QueuePlaylistsModule :include-chat="false" />
              </aside>
              <aside
                class="b2-side-sheet m3-sheet flex min-h-0 flex-[0.9] flex-col overflow-hidden shadow-2xl"
                :aria-label="t('chat.title')"
              >
                <ChatModule :embedded="true" class="h-full min-h-0" />
              </aside>
            </template>
          </div>
        </div>
      </Transition>
    </div>

    <!-- Bottom Fixed Global M3 Floating Capsule Player Dock -->
    <div class="b2-dock-wrap flex shrink-0 justify-center px-0 pb-1">
      <div class="b2-floating-dock player-console grid w-full items-center gap-6 rounded-[24px] border border-outline-variant bg-surface-container-high px-5 py-2.5">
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
              class="b2-seek-bar np-seek-bar flex h-3.5 flex-1 items-center rounded-full"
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

        <!-- Right: Lyrics Toggle + Clean Volume Control -->
        <div class="flex shrink-0 items-center justify-end gap-1.5">
          <button
            type="button"
            class="b2-dock-icon-btn b2-dock-lyrics-btn"
            :class="{ 'is-active': showLyricsStage }"
            :disabled="!music || !hasLyrics || isVideoDocked"
            :aria-pressed="showLyricsStage"
            :aria-label="!hasLyrics ? t('lyrics.empty') : (showLyricsStage ? t('lyrics.hide') : t('lyrics.show'))"
            :title="!hasLyrics ? t('lyrics.empty') : (showLyricsStage ? t('lyrics.hide') : t('lyrics.show'))"
            @click="uiStore.toggleDesktopLyrics()"
          >
            <Captions :size="16" :stroke-width="1.8" aria-hidden="true" />
          </button>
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
import { computed, inject, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWindowSize } from '@vueuse/core'
import { Shuffle, SkipBack, Play, Pause, SkipForward, Heart, Captions, VolumeX, Volume2 } from 'lucide-vue-next'
import CoverImage from '../CoverImage.vue'
import AppleLyricsPanel from '../AppleLyricsPanel.vue'
import QueuePlaylistsModule from '../modules/QueuePlaylistsModule.vue'
import ChatModule from '../modules/ChatModule.vue'
import RoomVideoSlot from '../video/RoomVideoSlot.vue'
import RoomVideoToolbar from '../video/RoomVideoToolbar.vue'
import { useNowPlayingViewModel } from '../../composables/useNowPlayingViewModel'
import { useRoomRuntimeStore } from '../../domains/realtime/roomRuntimeStore'
import { useRoomPresenceStore } from '../../domains/realtime/roomPresenceStore'
import { useVideoViewStore } from '../../domains/playback/videoView'
import { useRoomStore } from '../../stores/room'
import { formatShortDuration } from '../../utils/format'

const { t } = useI18n()
const roomStore = useRoomStore()
const runtime = useRoomRuntimeStore()
const presenceStore = useRoomPresenceStore()
const videoView = useVideoViewStore()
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
  ambientAccent,
  seekToRatio,
  toggleLike,
} = useNowPlayingViewModel({ artistSeparator: ' · ' })

const isNarrowViewport = computed(() => windowWidth.value <= 1080)
const isSplitMode = computed(() => uiStore.desktopWorkspaceMode === 'split')
const showDockedSheet = computed(() => !isNarrowViewport.value && uiStore.desktopWorkspaceMode !== 'focus')
const showOverlaySheet = computed(() => isNarrowViewport.value && uiStore.narrowOverlayOpen && uiStore.desktopWorkspaceMode !== 'focus')
const isVideoDocked = computed(() => videoView.isDocked)

// Entering narrow desktop (<=1080px) closes the transient overlay without overwriting the persisted wide workspace mode.
watch(isNarrowViewport, (narrow) => {
  if (narrow) {
    uiStore.setNarrowOverlayOpen(false)
  }
}, { immediate: true })

const currentRoomName = computed(() => roomStore.currentRoom?.name || t('app.lounge'))
const upNextTrack = computed(() => runtime.queue[0]?.music ?? null)
const stageListeners = computed(() => presenceStore.users.slice(0, 4))
const likedCount = computed(() => player.nowPlaying?.likedUserIds?.length ?? 0)
const memberInitials = (name = '') => {
  const normalized = String(name).trim()
  if (!normalized) return '?'
  const parts = normalized.split(/\s+/).filter(Boolean)
  if (parts.length >= 2) return `${parts[0]![0]}${parts[1]![0]}`.toUpperCase()
  return normalized.slice(0, 2).toUpperCase()
}
const hasLyrics = computed(() => Boolean(
  (player.lyricDetail.lyric || player.lyricText || player.lyricDetail.wordLyric || '').trim()
))
// No lyrics -> automatically fall back to Minimal Cover Showcase; Video docked -> full-width video with zero lyrics.
const showLyricsStage = computed(() => Boolean(!isVideoDocked.value && music.value && hasLyrics.value && uiStore.desktopLyricsOpen))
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

// Pointer drag-resize for docked side sheet width (280px - 520px)
const isResizingSide = ref(false)
let dragStartX = 0
let dragStartWidth = 360

const handleResizeMove = (event: PointerEvent) => {
  if (!isResizingSide.value) return
  const delta = dragStartX - event.clientX
  uiStore.setDesktopSideSheetWidth(dragStartWidth + delta)
}

const stopResizeSide = () => {
  if (!isResizingSide.value) return
  isResizingSide.value = false
  window.removeEventListener('pointermove', handleResizeMove)
  window.removeEventListener('pointerup', stopResizeSide)
  window.removeEventListener('pointercancel', stopResizeSide)
}

const startResizeSide = (event: PointerEvent) => {
  event.preventDefault()
  isResizingSide.value = true
  dragStartX = event.clientX
  dragStartWidth = uiStore.desktopSideSheetWidth
  window.addEventListener('pointermove', handleResizeMove)
  window.addEventListener('pointerup', stopResizeSide)
  window.addEventListener('pointercancel', stopResizeSide)
}

onBeforeUnmount(() => {
  stopResizeSide()
})
</script>

<style scoped>
.b2-hero {
  display: grid;
  grid-template-columns: clamp(240px, 26vw, 360px) minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: clamp(24px, 3vw, 44px);
  padding: clamp(24px, 3vw, 42px);
  align-items: center;
}

.b2-hero--has-lyrics {
  grid-template-columns: clamp(210px, 21vw, 290px) minmax(0, 1fr);
}

.b2-hero--video {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  justify-content: center;
  padding: clamp(16px, 2vw, 24px);
}

.b2-video-stage {
  container-type: size;
  display: flex;
  height: 100%;
  width: 100%;
  min-height: 0;
  align-items: center;
  justify-content: center;
}

.b2-video-stage__frame {
  --video-bar-height: 44px;
  width: min(100%, max(0px, (100cqh - var(--video-bar-height)) * 16 / 9));
  max-width: 100%;
}

.b2-hero--ambient {
  background: radial-gradient(circle at 20% 42%, color-mix(in srgb, var(--accent) 13%, transparent), transparent 62%), var(--m3-surface-container-low);
}

.b2-hero--focused {
  justify-content: center;
  grid-template-columns: clamp(280px, 30vw, 420px) fit-content(540px);
  padding: clamp(28px, 3.6vw, 52px);
}

.b2-hero--focused.b2-hero--has-lyrics {
  grid-template-columns: clamp(240px, 24vw, 330px) minmax(0, 620px);
}

.b2-hero--focused.b2-hero--video {
  display: flex;
  padding: clamp(16px, 2vw, 28px);
}

.b2-resize-handle {
  width: 12px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: col-resize;
  touch-action: none;
}

.b2-resize-handle::after {
  content: '';
  width: 3px;
  height: 44px;
  border-radius: var(--radius-full);
  background: var(--m3-outline-variant);
  transition: background-color var(--motion-exit) var(--motion-ease-standard),
    height var(--motion-exit) var(--motion-ease-standard);
}

.b2-resize-handle:hover::after,
.b2-resize-handle.is-dragging::after {
  background: var(--accent);
  height: 64px;
}

.b2-artwork {
  cursor: pointer;
  border: 1px solid var(--m3-outline-variant);
  box-shadow: 0 14px 32px -12px rgba(0, 0, 0, 0.34);
  transition: transform 300ms var(--motion-ease-standard),
    filter 300ms var(--motion-ease-standard);
}

:global(.light) .b2-artwork {
  box-shadow: 0 12px 26px -10px rgba(23, 29, 26, 0.14);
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
  grid-template-columns: minmax(160px, 260px) minmax(0, 1fr) minmax(160px, 260px);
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

.b2-dock-lyrics-btn.is-active {
  background: var(--m3-primary-container);
  color: var(--m3-on-primary-container);
  box-shadow: inset 0 0 0 1px var(--border-accent);
}

.b2-dock-lyrics-btn.is-active:hover:not(:disabled) {
  background: var(--m3-primary-container);
  color: var(--m3-on-primary-container);
  filter: brightness(1.06);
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
    grid-template-columns: minmax(120px, 180px) minmax(0, 1fr) minmax(120px, 180px);
    gap: 10px;
  }
}
</style>
