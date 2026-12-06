<template>
<div class="qp-pane">
  <Transition :name="playlistNavTransition" mode="out-in">
  <PlaylistIndexView
    v-if="viewMode === 'index'"
    ref="indexViewRef"
    key="pl-index"
    :scope="scope"
    :busy="busy"
    :is-guest="user.isGuest"
    :loading="playlistStore.loading"
    :can-sort="canSort"
    :show-create-form="showCreateForm"
    :new-name="newName"
    :show-virtual-liked-entry="showVirtualLikedEntry"
    :viewing-virtual-liked="viewingVirtualLiked"
    :liked-count="liked.likedSongs.length"
    :playlists="playlistStore.playlists"
    :selected-playlist-id="playlistStore.selectedPlaylistId"
    :set-sort-list="setSortList"
    @switch-scope="switchScope"
    @open-create="openCreatePlaylist"
    @close-create="closeCreatePlaylist"
    @create="create"
    @update:new-name="newName = $event"
    @open-virtual-liked="openVirtualLiked"
    @select="select"
    @move-by="moveBy"
  />

  <PlaylistVirtualLikedView
    v-else-if="viewingVirtualLiked"
    key="pl-liked-detail"
    :busy="busy"
    :has-room="hasRoom"
    @back="goBack"
    @save-notes="saveLikedSongNotes"
  />

  <!-- Detail View -->
  <div v-else-if="playlistStore.selectedPlaylist" key="pl-detail" class="qp-pane">
    <!-- Compact 44px Detail Header -->
    <header class="qp-detail-header">
      <button
        type="button"
        class="qp-icon-btn"
        :aria-label="t('common.back')"
        :title="t('common.back')"
        @click="goBack"
      >
        <ChevronLeft :size="17" :stroke-width="1.75" aria-hidden="true" />
      </button>

      <div class="qp-detail-cover-wrap">
        <CoverImage
          v-if="coverUrl"
          :src="coverUrl"
          alt=""
          class="qp-cover qp-cover--44"
        />
        <span v-else class="qp-cover qp-cover--44 qp-cover--placeholder" aria-hidden="true">
          <Disc3 :size="18" :stroke-width="1.75" aria-hidden="true" />
        </span>
        <button
          v-if="canEdit"
          type="button"
          class="qp-cover-cam"
          :aria-label="t('roomPlaylists.uploadCover')"
          :title="t('roomPlaylists.uploadCover')"
          :disabled="busy"
          @click="coverInput?.click()"
        >
          <Camera :size="13" :stroke-width="1.75" aria-hidden="true" />
        </button>
        <input
          ref="coverInput"
          type="file"
          accept="image/png,image/jpeg"
          hidden
          @change="uploadCover"
        />
      </div>

      <div class="qp-detail-title-wrap">
        <input
          v-if="editor === 'rename' && canEdit"
          ref="renameInput"
          v-model.trim="renameValue"
          class="qp-inline-title-input"
          maxlength="64"
          :aria-label="t('roomPlaylists.namePrompt')"
          :disabled="busy"
          @keydown.enter.prevent="commitRename"
          @keydown.esc.prevent="cancelRename"
          @blur="commitRename"
        />
        <button
          v-else-if="canEdit"
          type="button"
          class="qp-detail-name-btn"
          :title="t('roomPlaylists.rename')"
          @click="openRename"
        >
          <span class="qp-detail-name">{{ playlistStore.selectedPlaylist.name || t('roomPlaylists.loading') }}</span>
        </button>
        <span v-else class="qp-detail-name">{{ playlistStore.selectedPlaylist.name || t('roomPlaylists.loading') }}</span>
      </div>

      <div class="qp-detail-actions">
        <button
          v-if="canEdit"
          type="button"
          class="qp-icon-btn"
          :class="{ 'is-accent': showImportBar }"
          :aria-label="t('search.importPlaylist')"
          :title="t('search.importPlaylist')"
          :aria-expanded="showImportBar"
          :disabled="busy"
          @click="toggleImportBar"
        >
          <Download :size="17" :stroke-width="1.75" aria-hidden="true" />
        </button>

        <button
          v-if="playlistStore.selectedTracks.length && hasRoom"
          type="button"
          class="qp-primary-btn qp-primary-btn--sm"
          :aria-label="t('roomPlaylists.playAll')"
          :title="t('roomPlaylists.playAll')"
          :disabled="busy || !commands.canOperate"
          @click="playSelected"
        >
          <Play :size="15" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
          <span class="qp-play-all-label">{{ t('roomPlaylists.playAll') }}</span>
        </button>
      </div>
    </header>

    <!-- Collapsible Single-Line Import Bar -->
    <Transition name="qp-slide">
      <form v-if="canEdit && showImportBar" class="qp-import-bar" @submit.prevent="importExternal">
        <select
          v-model="importPlatform"
          class="qp-select qp-import-select"
          :aria-label="t('roomPlaylists.importPlatform')"
          :disabled="busy || !importPlatforms.length"
        >
          <option v-if="!importPlatforms.length" value="">
            {{ t(platformsQuery.isPending.value ? 'roomPlaylists.loadingProviders' : 'roomPlaylists.noProviders') }}
          </option>
          <option v-for="platform in importPlatforms" :key="platform.id" :value="platform.id">
            {{ t(`platforms.${platform.id}`, platform.label) }}
          </option>
        </select>
        <input
          ref="importInput"
          v-model.trim="externalPlaylistId"
          class="qp-input qp-import-input"
          :aria-label="t('roomPlaylists.externalPlaceholder')"
          :placeholder="t('roomPlaylists.externalPlaceholder')"
          :disabled="busy"
          @keydown.esc.prevent="showImportBar = false"
        />
        <button
          type="submit"
          class="qp-bar-btn qp-bar-btn--accent"
          :disabled="busy || !importPlatform || !externalPlaylistId"
        >
          {{ t('search.importPlaylist') }}
        </button>
      </form>
    </Transition>

    <!-- Track List with Inline Commentary -->
    <div
      :ref="viewMode === 'detail' ? setSortList : undefined"
      class="qp-scroll qp-detail-tracks"
      :aria-busy="playlistStore.loading"
    >
      <div
        v-for="(track, index) in playlistStore.selectedTracks"
        :key="track.id"
        class="qp-track-entry"
        :class="{ 'is-editing': editingTrackId === track.id, 'is-draggable': canSort }"
        :data-reorder-id="canSort ? track.id : undefined"
        @keydown.up.prevent="canSort && moveBy(track.id, -1)"
        @keydown.down.prevent="canSort && moveBy(track.id, 1)"
      >
        <div
          class="qp-pl-track-row"
          :class="{ 'is-clickable': canComment }"
          @click="onTrackRowClick(track)"
        >
          <span class="qp-track-index">{{ index + 1 }}</span>

          <CoverImage
            v-if="track.music.coverUrl"
            :src="track.music.coverUrl"
            alt=""
            class="qp-cover qp-cover--36"
          />
          <span v-else class="qp-cover qp-cover--36 qp-cover--placeholder" aria-hidden="true">
            <Music :size="16" :stroke-width="1.75" aria-hidden="true" />
          </span>

          <div class="qp-track-meta">
            <p class="qp-track-title">{{ track.music.name }}</p>
            <p class="qp-track-artist">{{ track.music.artists?.join(' / ') || track.music.platform }}</p>
          </div>

          <div class="qp-track-actions" data-no-drag @click.stop>
            <button
              v-if="scope === 'personal' && hasRoom"
              type="button"
              class="qp-icon-btn qp-icon-btn--sm qp-icon-btn--accent"
              :aria-label="t('roomPlaylists.addToQueue')"
              :title="t('roomPlaylists.addToQueue')"
              :disabled="busy || !commands.canOperate"
              @click="commands.enqueue(track.music.platform, track.music.id)"
            >
              <Plus :size="15" :stroke-width="1.75" aria-hidden="true" />
            </button>
            <button
              v-if="canEdit || isLikedPlaylist"
              type="button"
              class="qp-icon-btn qp-icon-btn--sm qp-icon-btn--danger"
              :aria-label="t('queue.remove')"
              :title="t('queue.remove')"
              :disabled="busy"
              @click="deleteTrack(track)"
            >
              <HeartMinus v-if="isLikedPlaylist" :size="15" :stroke-width="1.75" aria-hidden="true" />
              <Minus v-else :size="15" :stroke-width="1.75" aria-hidden="true" />
            </button>
          </div>
        </div>

        <!-- Commentary Display -->
        <p
          v-if="track.notes && editingTrackId !== track.id"
          class="qp-commentary-display"
          :class="{ 'is-clickable': canComment }"
          @click="canComment && editNotes(track)"
        >
          {{ track.notes }}
        </p>

        <!-- Inline Commentary Textarea (no label, no hint text) -->
        <Transition name="qp-slide">
          <div v-if="editingTrackId === track.id" class="qp-commentary-wrap">
            <textarea
              v-model="trackNotes"
              rows="2"
              maxlength="1000"
              data-playlist-note
              class="qp-commentary-textarea"
              :aria-label="t('roomPlaylists.editNotes')"
              :placeholder="t('roomPlaylists.editNotes')"
              @keydown.enter.exact.prevent="saveNotes(track)"
              @keydown.esc.prevent="cancelNotes"
              @blur="cancelNotes"
            ></textarea>
          </div>
        </Transition>
      </div>

      <div
        v-if="playlistStore.loading && !playlistStore.selectedTracks.length"
        class="qp-skeleton-list"
        aria-busy="true"
        :aria-label="t('roomPlaylists.loading')"
      >
        <div v-for="i in 5" :key="i" class="qp-skeleton-row qp-skeleton-row--track">
          <div class="qp-skeleton-bar qp-skeleton-bar--idx animate-shimmer"></div>
          <div class="qp-skeleton-box qp-cover--36 animate-shimmer"></div>
          <div class="qp-skeleton-lines">
            <div class="qp-skeleton-bar animate-shimmer" :style="{ width: `${48 + (i * 13) % 34}%` }"></div>
            <div class="qp-skeleton-bar qp-skeleton-bar--sub animate-shimmer" :style="{ width: `${30 + (i * 9) % 22}%` }"></div>
          </div>
        </div>
      </div>

      <div v-else-if="!playlistStore.loading && !playlistStore.selectedTracks.length" class="qp-empty">
        <span class="qp-empty-icon" aria-hidden="true">
          <Music :size="22" :stroke-width="1.75" aria-hidden="true" />
        </span>
        <div class="qp-empty-desc">{{ t('roomPlaylists.emptyTracks') }}</div>
      </div>
    </div>

    <!-- Single 38px Footer Bar -->
    <footer class="qp-bottom-bar">
      <div v-if="editor === 'delete'" class="qp-delete-confirm">
        <span class="qp-delete-text" role="status">
          {{ t('roomPlaylists.deleteConfirm', { name: playlistStore.selectedPlaylist.name }) }}
        </span>
        <div class="qp-bottom-actions">
          <button type="button" class="qp-bar-btn qp-bar-btn--danger" :disabled="busy" @click="deleteSelected">
            {{ t('roomPlaylists.delete') }}
          </button>
          <button type="button" class="qp-bar-btn" :disabled="busy" @click="editor = null">
            {{ t('common.cancel') }}
          </button>
        </div>
      </div>

      <template v-else>
        <div class="qp-bottom-actions">
          <select
            v-model="exportFormat"
            class="qp-select qp-export-select"
            :aria-label="t('common.export')"
          >
            <option v-for="format in exportFormats" :key="format" :value="format">
              {{ format.toUpperCase() }}
            </option>
          </select>
          <button type="button" class="qp-bar-btn" :disabled="busy" @click="exportSelected">
            {{ t('common.export') }}
          </button>
        </div>

        <div v-if="canEdit" class="qp-bottom-actions">
          <button type="button" class="qp-bar-btn" :disabled="busy" @click="openRename">
            {{ t('roomPlaylists.rename') }}
          </button>
          <button type="button" class="qp-bar-btn qp-bar-btn--danger" :disabled="busy" @click="editor = 'delete'">
            {{ t('roomPlaylists.delete') }}
          </button>
        </div>
      </template>
    </footer>
  </div>
  </Transition>
</div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import type { ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Camera,
  ChevronLeft,
  Disc3,
  Download,
  HeartMinus,
  Minus,
  Music,
  Play,
  Plus,
} from 'lucide-vue-next'
import { useQuery } from '@tanstack/vue-query'
import { musicApi } from '../../../api/music'
import type { PlaylistTrack } from '../../../contracts/generated/models'
import { useLikedSongsStore } from '../../../domains/playback/likedSongs'
import { useRoomCommandStore } from '../../../domains/realtime/roomCommandStore'
import { bindPlaylistSort } from '../../../domains/playlists/playlistSort'
import {
  moveUserPlaylist,
  reorderPlaylistTracks,
  updatePlaylistTrackNotes,
  uploadPlaylistCover,
  type PlaylistScope,
} from '../../../domains/playlists/playlistService'
import { queryKeys } from '../../../domains/queryKeys'
import { useRoomStore } from '../../../stores/room'
import { useRoomPlaylistsStore } from '../../../stores/roomPlaylists'
import { useUserStore } from '../../../stores/user'
import { useUserPlaylistsStore } from '../../../stores/userPlaylists'
import CoverImage from '../../CoverImage.vue'
import PlaylistIndexView from './PlaylistIndexView.vue'
import PlaylistVirtualLikedView from './PlaylistVirtualLikedView.vue'
import './playlists-tab.css'

const props = defineProps<{
  scope: PlaylistScope['type']
}>()

const emit = defineEmits<{
  'update:scope': [value: PlaylistScope['type']]
  'update:busy': [value: boolean]
  'update:error': [value: string]
}>()

const commands = useRoomCommandStore()
const liked = useLikedSongsStore()
const room = useRoomStore()
const user = useUserStore()
const roomPlaylists = useRoomPlaylistsStore()
const personalPlaylists = useUserPlaylistsStore()
const { t } = useI18n()

const exportFormats = ['txt', 'csv', 'json'] as const
const scope = computed(() => props.scope)
const viewMode = ref<'index' | 'detail'>('index')
const viewingVirtualLiked = ref(false)
const playlistNavTransition = ref<'qp-push' | 'qp-pop'>('qp-push')
const playlistStore = computed(() => (scope.value === 'room' ? roomPlaylists : personalPlaylists))
const showVirtualLikedEntry = computed(() => (
  scope.value === 'personal'
  && !personalPlaylists.playlists.some(playlist => playlist.systemKey === 'liked-songs')
))
const requestScope = computed<PlaylistScope>(() => (
  scope.value === 'room'
    ? { type: 'room', roomId: room.currentRoomId }
    : { type: 'personal', publicId: user.publicId }
))
const hasRoom = computed(() => Boolean(room.currentRoomId))
const canEdit = computed(() => Boolean(playlistStore.value.selectedPlaylist && !playlistStore.value.selectedPlaylist.systemKey))
const isLikedPlaylist = computed(() => scope.value === 'personal' && playlistStore.value.selectedPlaylist?.systemKey === 'liked-songs')
const canComment = computed(() => canEdit.value || isLikedPlaylist.value)
const coverUrl = computed(() => playlistStore.value.selectedPlaylist?.coverUrl || playlistStore.value.selectedTracks[0]?.music.coverUrl || '')
const canSort = computed(() => (
  scope.value === 'personal'
  && !user.isGuest
  && (viewMode.value === 'index'
    ? personalPlaylists.playlists.filter(playlist => !playlist.systemKey).length > 1
    : canEdit.value
      && playlistStore.value.selectedTracks.length > 1
      && playlistStore.value.selectedTracks.length === playlistStore.value.selectedPlaylist?.trackCount)
))

const busy = ref(false)
const showCreateForm = ref(false)
const showImportBar = ref(false)
const newName = ref('')
const importPlatform = ref<string>('')
const playlistProviders = new Set(['netease', 'qq', 'bilibili', 'youtube', 'soundcloud'])
const platformsQuery = useQuery({
  queryKey: computed(() => queryKeys.platforms.byRoom(room.currentRoomId)),
  queryFn: ({ queryKey: [, roomId], signal }) => musicApi.getPlatforms(roomId, signal),
})
const importPlatforms = computed(() => platformsQuery.data.value?.filter(platform => playlistProviders.has(platform.id)) ?? [])

watch(importPlatforms, (platforms) => {
  if (!platforms.some(platform => platform.id === importPlatform.value)) {
    importPlatform.value = platforms[0]?.id ?? ''
  }
}, { immediate: true })

watch(busy, (val) => emit('update:busy', val))

const externalPlaylistId = ref('')
const exportFormat = ref<(typeof exportFormats)[number]>('txt')
const editor = ref<'rename' | 'delete' | null>(null)
const renameValue = ref('')
const editingTrackId = ref<string | null>(null)
const trackNotes = ref('')
const sortList = ref<HTMLElement | null>(null)
const coverInput = ref<HTMLInputElement | null>(null)
const renameInput = ref<HTMLInputElement | null>(null)
const indexViewRef = ref<InstanceType<typeof PlaylistIndexView> | null>(null)
const importInput = ref<HTMLInputElement | null>(null)

watch([sortList, canSort, busy, viewMode], ([list, enabled, pending], _, onCleanup) => {
  if (list && enabled && !pending) onCleanup(bindPlaylistSort(list, move))
}, { flush: 'post' })

watch([() => user.publicId, () => room.currentRoomId], goBack)

async function run(action: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  emit('update:error', '')
  try {
    await action()
  } catch (error) {
    emit('update:error', error instanceof Error ? error.message : t('roomPlaylists.actionFailed'))
  } finally {
    busy.value = false
  }
}

function goBack() {
  playlistNavTransition.value = 'qp-pop'
  viewMode.value = 'index'
  viewingVirtualLiked.value = false
  showImportBar.value = false
  editor.value = null
  editingTrackId.value = null
  emit('update:error', '')
}

function openVirtualLiked() {
  playlistNavTransition.value = 'qp-push'
  viewingVirtualLiked.value = true
  viewMode.value = 'detail'
  showCreateForm.value = false
  showImportBar.value = false
  editingTrackId.value = null
  editor.value = null
}

function saveLikedSongNotes(songKey: string, notes: string) {
  void run(() => liked.updateTrackNotes(songKey, notes))
}

async function toggleImportBar() {
  showImportBar.value = !showImportBar.value
  if (showImportBar.value) {
    await nextTick()
    importInput.value?.focus()
  }
}

function switchScope(next: PlaylistScope['type']) {
  if (busy.value || next === scope.value) return
  emit('update:scope', next)
  showCreateForm.value = false
  goBack()
  if (next === 'personal' && !user.isGuest) void run(() => personalPlaylists.loadPlaylists())
}

async function openCreatePlaylist() {
  if (viewMode.value === 'detail') goBack()
  showCreateForm.value = true
  await nextTick()
  indexViewRef.value?.focusCreateInput()
}

function closeCreatePlaylist() {
  showCreateForm.value = false
  newName.value = ''
}

function select(playlistId: string) {
  playlistNavTransition.value = 'qp-push'
  viewingVirtualLiked.value = false
  playlistStore.value.selectedPlaylistId = playlistId
  viewMode.value = 'detail'
  showCreateForm.value = false
  showImportBar.value = false
  editingTrackId.value = null
  editor.value = null
  void run(() => playlistStore.value.loadTracks(playlistId))
}

function create() {
  if (!newName.value) return
  void run(async () => {
    await playlistStore.value.createPlaylist(newName.value)
    newName.value = ''
    showCreateForm.value = false
  })
}

async function openRename() {
  if (!canEdit.value) return
  renameValue.value = playlistStore.value.selectedPlaylist?.name ?? ''
  editor.value = 'rename'
  await nextTick()
  renameInput.value?.select()
}

function cancelRename() {
  editor.value = null
}

function commitRename() {
  if (editor.value !== 'rename') return
  const id = playlistStore.value.selectedPlaylistId
  const current = playlistStore.value.selectedPlaylist?.name ?? ''
  if (!id || !renameValue.value || renameValue.value === current) {
    editor.value = null
    return
  }
  void run(async () => {
    await playlistStore.value.renamePlaylist(id, renameValue.value)
    editor.value = null
  })
}

function deleteSelected() {
  const id = playlistStore.value.selectedPlaylistId
  if (!id) return
  void run(async () => {
    await playlistStore.value.deletePlaylist(id)
    goBack()
  })
}

function importExternal() {
  const id = playlistStore.value.selectedPlaylistId
  if (!id || !importPlatform.value || !externalPlaylistId.value) return
  void run(async () => {
    if (scope.value === 'room') await roomPlaylists.importExternal(importPlatform.value, externalPlaylistId.value)
    else await personalPlaylists.importPlaylist(id, importPlatform.value, externalPlaylistId.value)
    externalPlaylistId.value = ''
    showImportBar.value = false
  })
}

function playSelected() {
  if (scope.value === 'room') roomPlaylists.playPlaylist()
  else void run(() => personalPlaylists.enqueue())
}

function uploadCover(event: Event) {
  if (!(event.target instanceof HTMLInputElement)) return
  const file = event.target.files?.[0]
  event.target.value = ''
  const id = playlistStore.value.selectedPlaylistId
  if (file && id && canEdit.value) void run(() => uploadPlaylistCover(requestScope.value, id, file))
}

function onTrackRowClick(track: PlaylistTrack) {
  if (!canComment.value) return
  if (editingTrackId.value === track.id) {
    cancelNotes()
    return
  }
  void editNotes(track)
}

async function editNotes(track: PlaylistTrack) {
  if (editingTrackId.value === track.id) return
  trackNotes.value = track.notes ?? ''
  editingTrackId.value = track.id
  await nextTick()
  sortList.value?.querySelector<HTMLTextAreaElement>('[data-playlist-note]')?.focus()
}

function cancelNotes() {
  editingTrackId.value = null
}

function saveNotes(track: PlaylistTrack) {
  if (editingTrackId.value !== track.id || busy.value) return
  const id = playlistStore.value.selectedPlaylistId
  const notes = trackNotes.value
  editingTrackId.value = null
  if (notes === (track.notes ?? '')) return
  void run(async () => {
    await updatePlaylistTrackNotes(requestScope.value, id, track.id, notes)
  })
}

function deleteTrack(track: PlaylistTrack) {
  void run(async () => {
    const playlistId = playlistStore.value.selectedPlaylistId
    if (isLikedPlaylist.value) {
      await liked.removeAndSync(`${track.music.platform}:${track.music.id}`)
      await personalPlaylists.loadPlaylists()
      await personalPlaylists.loadTracks(playlistId)
    } else {
      await playlistStore.value.deleteTrack(playlistId, track.id)
    }
  })
}

function reorderIds() {
  return viewMode.value === 'index'
    ? personalPlaylists.playlists.filter(playlist => !playlist.systemKey).map(playlist => playlist.id)
    : playlistStore.value.selectedTracks.map(track => track.id)
}

function moveBy(id: string, delta: number) {
  const ids = reorderIds()
  move(id, ids.indexOf(id) + delta)
}

function move(id: string, position: number) {
  const target = requestScope.value
  if (!canSort.value || target.type !== 'personal') return
  const ids = reorderIds()
  const previous = ids.indexOf(id)
  if (previous < 0 || position === previous || position < 0 || position >= ids.length) return
  if (viewMode.value === 'index') {
    void run(() => moveUserPlaylist(target, id, position))
  } else {
    ids.splice(previous, 1)
    ids.splice(position, 0, id)
    const playlistId = playlistStore.value.selectedPlaylistId
    void run(() => reorderPlaylistTracks(target, playlistId, ids))
  }
}

function exportSelected() {
  const id = playlistStore.value.selectedPlaylistId
  const format = exportFormat.value
  const currentScope = scope.value
  if (!id) return
  void run(async () => {
    const content = currentScope === 'room'
      ? await roomPlaylists.exportPlaylist(format, id)
      : await personalPlaylists.exportPlaylist(id, format)
    const mime = { txt: 'text/plain', csv: 'text/csv', json: 'application/json' }[format]
    const url = URL.createObjectURL(new Blob([content], { type: `${mime};charset=utf-8` }))
    const link = document.createElement('a')
    link.href = url
    link.download = `linkle-${currentScope}-playlist-${id}.${format}`
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 0)
  })
}

function setSortList(element: Element | ComponentPublicInstance | null) {
  if (element instanceof HTMLElement) sortList.value = element
}

defineExpose({
  openCreatePlaylist,
})
</script>
