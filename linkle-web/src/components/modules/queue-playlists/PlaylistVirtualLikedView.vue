<template>
  <div class="qp-pane">
    <header class="qp-detail-header">
      <button
        type="button"
        class="qp-icon-btn"
        :aria-label="t('common.back')"
        :title="t('common.back')"
        @click="$emit('back')"
      >
        <ChevronLeft :size="17" :stroke-width="1.75" aria-hidden="true" />
      </button>

      <div class="qp-detail-cover-wrap">
        <span class="qp-cover qp-cover--44 qp-cover--liked" aria-hidden="true">
          <Heart :size="18" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
        </span>
      </div>

      <div class="qp-detail-title-wrap">
        <span class="qp-detail-name">{{ t('queue.liked') }}</span>
      </div>

      <div class="qp-detail-actions">
        <button
          v-if="liked.likedSongs.length && hasRoom"
          type="button"
          class="qp-primary-btn qp-primary-btn--sm"
          :aria-label="t('roomPlaylists.playAll')"
          :title="t('roomPlaylists.playAll')"
          :disabled="busy || !commands.canOperate"
          @click="queueAllLiked"
        >
          <Play :size="15" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
          <span class="qp-play-all-label">{{ t('roomPlaylists.playAll') }}</span>
        </button>
      </div>
    </header>

    <div ref="likedListRef" class="qp-scroll qp-detail-tracks">
      <div v-if="liked.likedSongs.length === 0" class="qp-empty">
        <span class="qp-empty-icon" aria-hidden="true">
          <Heart :size="22" :stroke-width="1.75" aria-hidden="true" />
        </span>
        <div class="qp-empty-title">{{ t('queue.noLiked') }}</div>
        <div class="qp-empty-desc">{{ t('queue.likedDesc') }}</div>
      </div>

      <div
        v-for="(song, index) in liked.likedSongs"
        v-else
        :key="song.key"
        class="qp-track-entry"
        :class="{ 'is-editing': editingSongKey === song.key }"
      >
        <div
          class="qp-pl-track-row is-clickable"
          @click="onLikedSongRowClick(song)"
        >
          <span class="qp-track-index">{{ index + 1 }}</span>

          <CoverImage
            v-if="song.coverUrl"
            :src="song.coverUrl"
            alt=""
            class="qp-cover qp-cover--36"
          />
          <span v-else class="qp-cover qp-cover--36 qp-cover--placeholder" aria-hidden="true">
            <Music :size="16" :stroke-width="1.75" aria-hidden="true" />
          </span>

          <div class="qp-track-meta">
            <p class="qp-track-title">{{ song.name }}</p>
            <p class="qp-track-artist">{{ formatArtists(song.artists) }}</p>
          </div>

          <div class="qp-track-actions" data-no-drag @click.stop>
            <button
              v-if="hasRoom"
              type="button"
              class="qp-icon-btn qp-icon-btn--sm qp-icon-btn--accent"
              :aria-label="t('roomPlaylists.addToQueue')"
              :title="t('roomPlaylists.addToQueue')"
              :disabled="busy || !commands.canOperate"
              @click="commands.enqueue(song.platform, song.id)"
            >
              <Plus :size="15" :stroke-width="1.75" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="qp-icon-btn qp-icon-btn--sm qp-icon-btn--danger"
              :aria-label="t('queue.remove')"
              :title="t('queue.remove')"
              @click="liked.removeAndSync(song.key)"
            >
              <HeartMinus :size="15" :stroke-width="1.75" aria-hidden="true" />
            </button>
          </div>
        </div>

        <p
          v-if="song.notes && editingSongKey !== song.key"
          class="qp-commentary-display is-clickable"
          @click="editLikedNotes(song)"
        >
          {{ song.notes }}
        </p>

        <Transition name="qp-slide">
          <div v-if="editingSongKey === song.key" class="qp-commentary-wrap">
            <textarea
              v-model="trackNotes"
              rows="2"
              maxlength="1000"
              data-playlist-note
              class="qp-commentary-textarea"
              :aria-label="t('roomPlaylists.editNotes')"
              :placeholder="t('roomPlaylists.editNotes')"
              @keydown.enter.exact.prevent="saveLikedNotes(song)"
              @keydown.esc.prevent="cancelNotes"
              @blur="cancelNotes"
            ></textarea>
          </div>
        </Transition>
      </div>
    </div>

    <footer class="qp-bottom-bar">
      <span class="qp-bottom-meta">{{ liked.likedSongs.length }} {{ t('queue.tracks') }}</span>
      <button
        type="button"
        class="qp-bar-btn"
        :disabled="liked.likedSongs.length === 0"
        @click="exportLikedSongs"
      >
        {{ t('common.export') }}
      </button>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeft, Heart, HeartMinus, Music, Play, Plus } from 'lucide-vue-next'
import { useLikedSongsStore, type LikedSong } from '../../../domains/playback/likedSongs'
import { useRoomCommandStore } from '../../../domains/realtime/roomCommandStore'
import { createLikedSongsFilename, createLikedSongsText } from '../../../utils/likedSongs'
import CoverImage from '../../CoverImage.vue'

const props = defineProps<{
  busy: boolean
  hasRoom: boolean
}>()

const emit = defineEmits<{
  back: []
  'save-notes': [songKey: string, notes: string]
}>()

const { t } = useI18n()
const liked = useLikedSongsStore()
const commands = useRoomCommandStore()

const likedListRef = ref<HTMLElement | null>(null)
const editingSongKey = ref<string | null>(null)
const trackNotes = ref('')

const formatArtists = (artists?: string[] | null) => (
  Array.isArray(artists) && artists.length ? artists.join(' / ') : t('common.unknownArtist')
)

function queueAllLiked() {
  if (!props.hasRoom || !commands.canOperate || !liked.likedSongs.length) return
  for (const song of liked.likedSongs) {
    commands.enqueue(song.platform, song.id)
  }
}

function exportLikedSongs() {
  if (!liked.likedSongs.length) return
  const blob = new Blob([createLikedSongsText(liked.likedSongs)], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = createLikedSongsFilename()
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

function onLikedSongRowClick(song: LikedSong) {
  if (editingSongKey.value === song.key) {
    cancelNotes()
    return
  }
  void editLikedNotes(song)
}

async function editLikedNotes(song: LikedSong) {
  if (editingSongKey.value === song.key) return
  trackNotes.value = song.notes ?? ''
  editingSongKey.value = song.key
  await nextTick()
  likedListRef.value?.querySelector<HTMLTextAreaElement>('[data-playlist-note]')?.focus()
}

function cancelNotes() {
  editingSongKey.value = null
}

function saveLikedNotes(song: LikedSong) {
  if (editingSongKey.value !== song.key || props.busy) return
  const notes = trackNotes.value
  editingSongKey.value = null
  if (notes.trim() === (song.notes ?? '').trim()) return
  emit('save-notes', song.key, notes)
}
</script>
