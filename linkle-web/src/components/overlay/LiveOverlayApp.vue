<template>
  <main class="ov-root" :class="[`is-${layout}`, { 'is-transparent': transparent }]">
    <div v-if="errorState" class="ov-error" role="alert">
      <span class="material-symbols-outlined text-[20px]" aria-hidden="true">error</span>
      <span>{{ errorState }}</span>
    </div>

    <!-- Layout A: Broadcast Rail (356px compact vertical card) -->
    <section v-else-if="layout === 'rail'" class="ov-rail" aria-live="polite">
      <header v-if="snapshot?.nowPlaying" class="ov-now">
        <img
          v-if="snapshot.nowPlaying.coverUrl"
          :src="snapshot.nowPlaying.coverUrl"
          :alt="snapshot.nowPlaying.name"
          class="ov-cover ov-cover--img"
        />
        <span v-else class="ov-cover" aria-hidden="true">
          <span class="material-symbols-outlined text-[22px]">music_note</span>
        </span>
        <div class="ov-meta">
          <h1 class="ov-title">{{ snapshot.nowPlaying.name }}</h1>
          <p class="ov-sub">
            <span>{{ formatArtists(snapshot.nowPlaying.artists) }}</span>
            <template v-if="snapshot.nowPlaying.enqueuedByName">
              <span> · </span>
              <span class="ov-req">{{ snapshot.nowPlaying.enqueuedByName }}</span>
            </template>
          </p>
        </div>
      </header>
      <header v-else class="ov-empty-now">
        <span class="material-symbols-outlined text-[20px]" aria-hidden="true">queue_music</span>
        <span>{{ t('overlay.idle') }}</span>
      </header>

      <div v-if="snapshot?.nowPlaying" class="ov-progress">
        <div class="ov-track">
          <div class="ov-fill" :style="{ width: `${progressPercent}%` }"></div>
        </div>
        <div class="ov-times">
          <span>{{ formatClock(displayedPositionMs) }}</span>
          <span>{{ snapshot.isPaused ? t('overlay.paused') : formatClock(snapshot.nowPlaying.durationMs) }}</span>
        </div>
      </div>

      <div class="ov-queue">
        <div class="ov-queue__head">
          <span>{{ t('overlay.upNext') }}</span>
          <span class="ov-mono">{{ queueCount }}</span>
        </div>
        <ol v-if="visibleQueue.length" class="ov-queue__list">
          <li v-for="(item, idx) in visibleQueue" :key="item.queueId || `${item.id}-${idx}`" class="ov-queue__row">
            <span class="ov-queue__idx">{{ String(idx + 1).padStart(2, '0') }}</span>
            <span class="ov-queue__name">{{ item.name }}</span>
            <span class="ov-queue__who">{{ item.enqueuedByName || formatArtists(item.artists) }}</span>
          </li>
        </ol>
        <p v-else class="ov-queue__empty">{{ t('overlay.queueEmpty') }}</p>
      </div>

      <footer class="ov-foot">
        <span>{{ t('overlay.cmdRequest') }}</span>
        <span>{{ t('overlay.cmdSkip') }}</span>
      </footer>
    </section>

    <!-- Layout B: Lower-Third Bar (wide horizontal ticker) -->
    <section v-else class="ov-bar" aria-live="polite">
      <div class="ov-bar__left">
        <template v-if="snapshot?.nowPlaying">
          <img
            v-if="snapshot.nowPlaying.coverUrl"
            :src="snapshot.nowPlaying.coverUrl"
            :alt="snapshot.nowPlaying.name"
            class="ov-cover ov-cover--bar ov-cover--img"
          />
          <span v-else class="ov-cover ov-cover--bar" aria-hidden="true">
            <span class="material-symbols-outlined text-[24px]">music_note</span>
          </span>
          <div class="ov-meta">
            <h1 class="ov-title">
              {{ snapshot.nowPlaying.name }}
              <span class="ov-artist-inline"> · {{ formatArtists(snapshot.nowPlaying.artists) }}</span>
            </h1>
            <p v-if="snapshot.nowPlaying.enqueuedByName" class="ov-sub">
              <span>{{ t('overlay.requestedBy') }}: </span>
              <span class="ov-req">{{ snapshot.nowPlaying.enqueuedByName }}</span>
            </p>
            <div class="ov-progress ov-progress--bar">
              <div class="ov-track">
                <div class="ov-fill" :style="{ width: `${progressPercent}%` }"></div>
              </div>
              <div class="ov-times">
                <span>{{ formatClock(displayedPositionMs) }} / {{ formatClock(snapshot.nowPlaying.durationMs) }}</span>
                <span>{{ t('overlay.cmdRequest') }} · {{ t('overlay.cmdSkip') }}</span>
              </div>
            </div>
          </div>
        </template>
        <div v-else class="ov-empty-now">
          <span class="material-symbols-outlined text-[20px]" aria-hidden="true">queue_music</span>
          <span>{{ t('overlay.idle') }} · {{ t('overlay.cmdRequest') }}</span>
        </div>
      </div>

      <div class="ov-bar__right">
        <div class="ov-queue__head">
          <span>{{ t('overlay.upNext') }}</span>
          <span class="ov-mono">{{ queueCount }}</span>
        </div>
        <ol v-if="visibleBarQueue.length" class="ov-queue__list">
          <li v-for="(item, idx) in visibleBarQueue" :key="item.queueId || `${item.id}-${idx}`" class="ov-queue__row">
            <span class="ov-queue__idx">{{ String(idx + 1).padStart(2, '0') }}</span>
            <span class="ov-queue__name">{{ item.name }}</span>
            <span class="ov-queue__who">{{ item.enqueuedByName || formatArtists(item.artists) }}</span>
          </li>
        </ol>
        <p v-else class="ov-queue__empty">{{ t('overlay.queueEmpty') }}</p>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { roomApi, type OverlayLayout, type OverlaySnapshot } from '../../api/rooms'

const props = defineProps<{
  roomId: string
  token: string
  layout: OverlayLayout
  transparent: boolean
}>()

const { t } = useI18n()

const snapshot = ref<OverlaySnapshot | null>(null)
const errorState = ref('')
const fetchedAtMs = ref(Date.now())
const nowMs = ref(Date.now())

let pollTimer: number | null = null
let tickTimer: number | null = null
let activeController: AbortController | null = null

const queueCount = computed(() => snapshot.value?.queue?.length ?? 0)
const visibleQueue = computed(() => {
  const list = snapshot.value?.queue ?? []
  return props.transparent ? list.slice(0, 6) : list.slice(0, 20)
})
const visibleBarQueue = computed(() => {
  const list = snapshot.value?.queue ?? []
  return props.transparent ? list.slice(0, 3) : list.slice(0, 8)
})

const displayedPositionMs = computed(() => {
  const np = snapshot.value?.nowPlaying
  if (!np) return 0
  const base = Math.max(0, Number(np.currentPositionMs) || 0)
  const duration = Math.max(0, Number(np.durationMs) || 0)
  if (snapshot.value?.isPaused) return duration > 0 ? Math.min(duration, base) : base
  const elapsed = Math.max(0, nowMs.value - fetchedAtMs.value)
  const next = base + elapsed
  return duration > 0 ? Math.min(duration, next) : next
})

const progressPercent = computed(() => {
  const duration = Number(snapshot.value?.nowPlaying?.durationMs) || 0
  if (duration <= 0) return 0
  return Math.min(100, Math.max(0, (displayedPositionMs.value / duration) * 100))
})

function formatArtists(artists?: string[]): string {
  return Array.isArray(artists) && artists.length ? artists.join(' / ') : t('common.unknownArtist')
}

function formatClock(ms: number): string {
  const totalSeconds = Math.max(0, Math.floor((Number(ms) || 0) / 1000))
  const minutes = Math.floor(totalSeconds / 60)
  const seconds = totalSeconds % 60
  return `${minutes}:${String(seconds).padStart(2, '0')}`
}

async function fetchSnapshot() {
  if (!props.token) {
    errorState.value = t('overlay.invalidToken')
    return
  }
  activeController?.abort()
  activeController = new AbortController()
  try {
    const data = await roomApi.getOverlaySnapshot(props.roomId, props.token, activeController.signal)
    snapshot.value = data
    fetchedAtMs.value = Date.now()
    nowMs.value = fetchedAtMs.value
    errorState.value = ''
  } catch (err: unknown) {
    const status = (err as { response?: { status?: number } })?.response?.status
    if (status === 401 || status === 403 || status === 404) {
      errorState.value = t('overlay.invalidToken')
    }
  }
}

onMounted(() => {
  if (props.transparent) {
    document.documentElement.style.background = 'transparent'
    document.body.style.background = 'transparent'
  }
  void fetchSnapshot()
  pollTimer = window.setInterval(() => {
    void fetchSnapshot()
  }, 2000)
  tickTimer = window.setInterval(() => {
    nowMs.value = Date.now()
  }, 250)
})

onUnmounted(() => {
  activeController?.abort()
  if (pollTimer !== null) window.clearInterval(pollTimer)
  if (tickTimer !== null) window.clearInterval(tickTimer)
})
</script>

<style scoped>
.ov-root {
  min-height: 100dvh;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: var(--m3-surface-container-lowest, #0c0f0d);
  color: var(--m3-on-surface, #e4e9e6);
}

.ov-root.is-transparent {
  min-height: auto;
  align-items: flex-start;
  justify-content: flex-start;
  padding: 10px;
  background: transparent;
}

.ov-error {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-radius: 14px;
  border: 1px solid var(--error);
  background: var(--error-soft-bg);
  color: var(--error-soft-text, var(--error));
  font-size: 13px;
  font-weight: 600;
}

/* Layout A: Broadcast Rail */
.ov-rail {
  width: min(360px, 100%);
  background: var(--m3-surface-container, #1a201d);
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.42);
}

.ov-root:not(.is-transparent) .ov-rail {
  width: min(480px, 100%);
}

.ov-root.is-transparent .ov-rail {
  background: rgba(16, 21, 18, 0.8);
  border-color: rgba(228, 233, 230, 0.14);
}

/* Layout B: Lower-Third Bar */
.ov-bar {
  width: min(960px, 100%);
  background: var(--m3-surface-container, #1a201d);
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  padding: 14px 16px;
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
  gap: 16px;
  align-items: center;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.42);
}

.ov-root.is-transparent .ov-bar {
  background: rgba(16, 21, 18, 0.82);
  border-color: rgba(228, 233, 230, 0.14);
}

.ov-bar__left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.ov-bar__right {
  border-left: 1px solid var(--m3-outline-variant);
  padding-left: 14px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.ov-now {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.ov-empty-now {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--m3-on-surface-variant);
}

.ov-cover {
  width: 54px;
  height: 54px;
  border-radius: 12px;
  background: var(--m3-primary-container, #1d4a35);
  color: var(--m3-on-primary-container, #c5f0d9);
  border: 1px solid rgba(197, 240, 217, 0.2);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.ov-cover--bar {
  width: 60px;
  height: 60px;
}

.ov-cover--img {
  object-fit: cover;
}

.ov-meta {
  min-width: 0;
  flex: 1;
}

.ov-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: var(--m3-on-surface);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ov-artist-inline {
  font-weight: 500;
  font-size: 13px;
  color: var(--m3-on-surface-variant);
}

.ov-sub {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--m3-on-surface-variant);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ov-req {
  color: var(--accent, #71bd99);
  font-weight: 600;
}

.ov-progress {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.ov-progress--bar {
  margin-top: 8px;
}

.ov-track {
  width: 100%;
  height: 4px;
  border-radius: 9999px;
  background: rgba(228, 233, 230, 0.16);
  overflow: hidden;
}

.ov-fill {
  height: 100%;
  background: var(--accent, #71bd99);
  border-radius: 9999px;
  transition: width 240ms linear;
}

.ov-times {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-variant-numeric: tabular-nums;
  font-size: 11px;
  color: var(--m3-on-surface-variant);
}

.ov-queue {
  border-top: 1px solid var(--m3-outline-variant);
  padding-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ov-queue__head {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  font-weight: 600;
  color: var(--m3-on-surface-variant);
}

.ov-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-variant-numeric: tabular-nums;
}

.ov-queue__list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.ov-queue__row {
  display: grid;
  grid-template-columns: 20px minmax(0, 1fr) auto;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
}

.ov-queue__idx {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-variant-numeric: tabular-nums;
  font-size: 11px;
  color: var(--m3-on-surface-variant);
}

.ov-queue__name {
  color: var(--m3-on-surface);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ov-queue__who {
  font-size: 11px;
  color: var(--m3-on-surface-variant);
  max-width: 110px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ov-queue__empty {
  margin: 0;
  font-size: 12px;
  color: var(--m3-on-surface-variant);
}

.ov-foot {
  border-top: 1px solid var(--m3-outline-variant);
  padding-top: 8px;
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 11px;
  color: var(--m3-on-surface-variant);
}

@media (max-width: 640px) {
  .ov-bar {
    grid-template-columns: 1fr;
  }
  .ov-bar__right {
    border-left: 0;
    border-top: 1px solid var(--m3-outline-variant);
    padding-left: 0;
    padding-top: 10px;
  }
}
</style>
