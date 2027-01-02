<template>
  <section class="admin-rooms">
    <div class="rm-toolbar">
      <div class="rm-seg" role="group" :aria-label="t('settings.adminRooms.filter')">
        <button
          v-for="tab in filterTabs"
          :key="tab.id"
          type="button"
          class="rm-seg__btn"
          :class="{ 'is-active': filter === tab.id }"
          :aria-pressed="filter === tab.id"
          @click="filter = tab.id"
        >
          {{ tab.label }} <span class="rm-seg__count">{{ tab.count }}</span>
        </button>
      </div>

      <div class="rm-toolbar__right">
        <div class="rm-search">
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">search</span>
          <input
            v-model.trim="searchQuery"
            type="text"
            class="rm-search__input"
            :placeholder="t('settings.adminRooms.searchPlaceholder')"
            :aria-label="t('settings.adminRooms.searchPlaceholder')"
          />
        </div>

        <button
          type="button"
          class="rm-icon-btn"
          :disabled="busy || nonSystemRooms.length < 2"
          :title="t('settings.adminRooms.sortNatural')"
          :aria-label="t('settings.adminRooms.sortNatural')"
          @click="sortRoomsNaturally"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">sort_by_alpha</span>
        </button>

        <button
          type="button"
          class="rm-danger-btn"
          :disabled="busy || emptyCustomRooms.length === 0"
          :title="t('settings.adminRooms.cleanEmptyTitle')"
          @click="handleCleanEmpty"
        >
          <span class="material-symbols-outlined text-[16px]" aria-hidden="true">delete_sweep</span>
          <span>
            {{ confirmingClean
              ? t('settings.adminRooms.confirmCleanEmpty', { count: emptyCustomRooms.length })
              : t('settings.adminRooms.cleanEmpty', { count: emptyCustomRooms.length }) }}
          </span>
        </button>

        <button
          type="button"
          class="rm-icon-btn"
          :disabled="busy || loading"
          :title="t('common.refresh')"
          :aria-label="t('common.refresh')"
          @click="loadRooms"
        >
          <span class="material-symbols-outlined text-[18px]" aria-hidden="true">refresh</span>
        </button>
      </div>
    </div>

    <div v-if="filteredRooms.length" class="rm-list">
      <div v-for="entry in filteredRooms" :key="entry.roomId" class="rm-card">
        <div class="rm-row">
          <div class="rm-left">
            <div v-if="canReorder && !entry.system" class="rm-order-btns">
              <button
                type="button"
                class="rm-mini-btn"
                :disabled="busy || isFirstCustom(entry.roomId)"
                :title="t('settings.adminRooms.moveUp')"
                :aria-label="t('settings.adminRooms.moveUp')"
                @click="moveRoom(entry.roomId, -1)"
              >
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true">keyboard_arrow_up</span>
              </button>
              <button
                type="button"
                class="rm-mini-btn"
                :disabled="busy || isLastCustom(entry.roomId)"
                :title="t('settings.adminRooms.moveDown')"
                :aria-label="t('settings.adminRooms.moveDown')"
                @click="moveRoom(entry.roomId, 1)"
              >
                <span class="material-symbols-outlined text-[15px]" aria-hidden="true">keyboard_arrow_down</span>
              </button>
            </div>

            <span class="rm-type-ico" :class="{ 'is-private': entry.privateRoom }" :title="entry.privateRoom ? t('rooms.private') : t('rooms.public')">
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">{{ entry.privateRoom ? 'lock' : 'public' }}</span>
            </span>

            <div class="rm-info">
              <div class="rm-name-line">
                <span class="rm-name">{{ entry.name }}</span>
                <span class="rm-id">{{ entry.roomId }}</span>
              </div>
              <div class="rm-meta-line">
                <span class="rm-stat">
                  <span class="material-symbols-outlined text-[14px]" aria-hidden="true">group</span>
                  <span>{{ entry.onlineCount || 0 }}</span>
                </span>
                <span class="rm-stat">
                  <span class="rm-dot" :class="{ 'is-on': entry.bilibiliLive?.state === 'connected', 'is-err': entry.bilibiliLive?.state === 'error' }"></span>
                  <span>
                    {{ entry.bilibiliLive?.config?.enabled && entry.bilibiliLive?.config?.liveRoomId
                      ? `#${entry.bilibiliLive.config.liveRoomId}`
                      : t('settings.adminRooms.biliUnbound') }}
                  </span>
                </span>
              </div>
            </div>
          </div>

          <div class="rm-ops">
            <button
              type="button"
              class="rm-icon-btn"
              :disabled="!entry.bilibiliLive?.config?.overlayToken"
              :title="t('settings.adminRooms.copyOverlay')"
              :aria-label="t('settings.adminRooms.copyOverlay')"
              @click="copyOverlayLink(entry)"
            >
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">tv</span>
            </button>

            <button
              type="button"
              class="rm-icon-btn"
              :disabled="busy || roomStore.currentRoomId === entry.roomId"
              :title="t('settings.adminRooms.enterRoom')"
              :aria-label="t('settings.adminRooms.enterRoom')"
              @click="enterRoom(entry)"
            >
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">login</span>
            </button>

            <button
              type="button"
              class="rm-icon-btn"
              :class="{ 'is-active': editingRoomId === entry.roomId }"
              :disabled="busy || entry.system"
              :title="t('rooms.edit')"
              :aria-label="t('rooms.edit')"
              @click="toggleEdit(entry)"
            >
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">edit</span>
            </button>

            <button
              v-if="confirmDeleteId === entry.roomId"
              type="button"
              class="rm-danger-btn"
              :disabled="busy"
              @click="deleteRoom(entry)"
            >
              {{ t('common.delete') }}
            </button>
            <button
              v-else
              type="button"
              class="rm-icon-btn is-danger"
              :disabled="busy || entry.system"
              :title="t('rooms.delete')"
              :aria-label="t('rooms.delete')"
              @click="armDelete(entry.roomId)"
            >
              <span class="material-symbols-outlined text-[17px]" aria-hidden="true">delete</span>
            </button>
          </div>
        </div>

        <form v-if="editingRoomId === entry.roomId" class="rm-editor" @submit.prevent="saveEdit(entry)">
          <input
            v-model.trim="editForm.name"
            type="text"
            class="rm-input"
            maxlength="64"
            required
            :placeholder="t('rooms.newRoomPlaceholder')"
            :aria-label="t('settings.roomName')"
          />
          <label class="rm-switch">
            <input v-model="editForm.isPrivate" type="checkbox" />
            <span>{{ t('rooms.private') }}</span>
          </label>
          <input
            v-if="editForm.isPrivate"
            v-model="editForm.password"
            type="password"
            autocomplete="new-password"
            class="rm-input"
            :placeholder="entry.privateRoom ? t('settings.roomPasswordKeepPlaceholder') : t('rooms.newRoomPassword')"
            :aria-label="t('settings.roomPassword')"
          />
          <button
            type="submit"
            class="rm-filled-btn"
            :disabled="busy || !editForm.name || (editForm.isPrivate && !entry.privateRoom && !editForm.password)"
          >
            {{ t('common.done') }}
          </button>
        </form>
      </div>
    </div>

    <div v-else class="rm-empty">
      {{ loading ? t('settings.admin.loadingSources') : t('settings.adminRooms.empty') }}
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { buildOverlayUrl, roomApi, type AdminRoomOverview } from '../api/rooms'
import { useToast } from '../composables/useToast'
import { useRoomStore } from '../stores/room'
import { useRoomRealtimeCoordinator } from '../domains/realtime/roomRealtimeCoordinator'
import { extractErrorMessage } from '../utils/errors'

const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { success, error } = useToast()
const roomStore = useRoomStore()
const realtime = useRoomRealtimeCoordinator()

const rooms = ref<AdminRoomOverview[]>([])
const loading = ref(false)
const busy = ref(false)
const filter = ref<'all' | 'public' | 'private' | 'empty'>('all')
const searchQuery = ref('')
const editingRoomId = ref<string | null>(null)
const editForm = ref({ name: '', isPrivate: false, password: '' })
const confirmDeleteId = ref<string | null>(null)
const confirmingClean = ref(false)

const nonSystemRooms = computed(() => rooms.value.filter(item => !item.system))
const emptyCustomRooms = computed(() => rooms.value.filter(item => !item.system && (item.onlineCount || 0) === 0))
const canReorder = computed(() => filter.value === 'all' && !searchQuery.value)

const filterTabs = computed(() => [
  { id: 'all' as const, label: t('settings.adminRooms.all'), count: rooms.value.length },
  { id: 'public' as const, label: t('rooms.public'), count: rooms.value.filter(r => !r.privateRoom).length },
  { id: 'private' as const, label: t('rooms.private'), count: rooms.value.filter(r => r.privateRoom).length },
  { id: 'empty' as const, label: t('settings.adminRooms.emptyOnly'), count: emptyCustomRooms.value.length },
])

const filteredRooms = computed(() => {
  const q = searchQuery.value.toLowerCase()
  return rooms.value.filter((item) => {
    if (filter.value === 'public' && item.privateRoom) return false
    if (filter.value === 'private' && !item.privateRoom) return false
    if (filter.value === 'empty' && (item.system || (item.onlineCount || 0) > 0)) return false
    if (q && !item.name.toLowerCase().includes(q) && !item.roomId.toLowerCase().includes(q)) return false
    return true
  })
})

const isFirstCustom = (roomId: string) => nonSystemRooms.value[0]?.roomId === roomId
const isLastCustom = (roomId: string) => nonSystemRooms.value[nonSystemRooms.value.length - 1]?.roomId === roomId

async function loadRooms() {
  loading.value = true
  try {
    rooms.value = await roomApi.getAdminOverview()
  } catch (e) {
    error(extractErrorMessage(e, t('settings.admin.commandFailed')))
  } finally {
    loading.value = false
  }
}

async function persistOrder(orderedCustomIds: string[]) {
  busy.value = true
  try {
    await roomApi.reorderRooms(orderedCustomIds)
    await Promise.all([loadRooms(), roomStore.fetchRooms()])
    success(t('settings.adminRooms.orderSaved'))
  } catch (e) {
    error(extractErrorMessage(e, t('settings.admin.commandFailed')))
  } finally {
    busy.value = false
  }
}

async function moveRoom(roomId: string, delta: -1 | 1) {
  const ids = nonSystemRooms.value.map(r => r.roomId)
  const index = ids.indexOf(roomId)
  const target = index + delta
  const currentId = ids[index]
  const targetId = ids[target]
  if (currentId === undefined || targetId === undefined) return
  const next = [...ids]
  next[index] = targetId
  next[target] = currentId
  await persistOrder(next)
}

async function sortRoomsNaturally() {
  const sorted = [...nonSystemRooms.value]
    .sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true, sensitivity: 'base' }))
    .map(r => r.roomId)
  await persistOrder(sorted)
}

function toggleEdit(entry: AdminRoomOverview) {
  confirmDeleteId.value = null
  if (editingRoomId.value === entry.roomId) {
    editingRoomId.value = null
    return
  }
  editingRoomId.value = entry.roomId
  editForm.value = {
    name: entry.name,
    isPrivate: Boolean(entry.privateRoom),
    password: '',
  }
}

async function saveEdit(entry: AdminRoomOverview) {
  busy.value = true
  try {
    await roomStore.updateRoom(entry.roomId, {
      name: editForm.value.name.trim(),
      isPrivate: editForm.value.isPrivate,
      ...(editForm.value.password ? { password: editForm.value.password } : {}),
      keepExistingPassword: editForm.value.isPrivate && Boolean(entry.privateRoom) && !editForm.value.password,
    })
    editingRoomId.value = null
    await loadRooms()
    success(t('settings.adminRooms.saved'))
  } catch (e) {
    error(extractErrorMessage(e, t('settings.roomSaveFailed')))
  } finally {
    busy.value = false
  }
}

function armDelete(roomId: string) {
  confirmDeleteId.value = roomId
  window.setTimeout(() => {
    if (confirmDeleteId.value === roomId) confirmDeleteId.value = null
  }, 4000)
}

async function deleteRoom(entry: AdminRoomOverview) {
  busy.value = true
  try {
    await roomStore.deleteRoom(entry.roomId)
    confirmDeleteId.value = null
    if (editingRoomId.value === entry.roomId) editingRoomId.value = null
    await loadRooms()
    success(t('settings.adminRooms.deleted'))
  } catch (e) {
    error(extractErrorMessage(e, t('settings.admin.commandFailed')))
  } finally {
    busy.value = false
  }
}

async function handleCleanEmpty() {
  if (!emptyCustomRooms.value.length) return
  if (!confirmingClean.value) {
    confirmingClean.value = true
    window.setTimeout(() => { confirmingClean.value = false }, 4000)
    return
  }
  confirmingClean.value = false
  busy.value = true
  try {
    const targets = emptyCustomRooms.value.map(r => r.roomId)
    for (const roomId of targets) {
      await roomStore.deleteRoom(roomId)
    }
    await loadRooms()
    success(t('settings.adminRooms.cleaned', { count: targets.length }))
  } catch (e) {
    error(extractErrorMessage(e, t('settings.admin.commandFailed')))
  } finally {
    busy.value = false
  }
}

async function copyOverlayLink(entry: AdminRoomOverview) {
  const token = entry.bilibiliLive?.config?.overlayToken
  if (!token) return
  const url = buildOverlayUrl(entry.roomId, token, 'rail', true)
  try {
    await navigator.clipboard.writeText(url)
    success(t('settings.bilibiliLive.overlayCopied'))
  } catch {
    error(t('settings.invites.copyFailed'))
  }
}

async function enterRoom(entry: AdminRoomOverview) {
  busy.value = true
  try {
    await realtime.switchRoom(entry.roomId)
    emit('close')
  } catch (e) {
    error(extractErrorMessage(e, t('settings.admin.commandFailed')))
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  void loadRooms()
})
</script>

<style scoped>
.admin-rooms {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.rm-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.rm-toolbar__right {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.rm-seg {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  border-radius: 9999px;
  background: var(--m3-surface-container-high);
  border: 1px solid var(--m3-outline-variant);
}

.rm-seg__btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  padding: 0 10px;
  border-radius: 9999px;
  font-size: 12px;
  font-weight: 600;
  color: var(--m3-on-surface-variant);
  transition: background 140ms ease, color 140ms ease;
}

.rm-seg__btn.is-active {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.rm-seg__count {
  font-variant-numeric: tabular-nums;
  opacity: 0.78;
}

.rm-search {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  width: 176px;
  padding: 0 11px;
  border-radius: 9999px;
  background: var(--m3-surface-container-high);
  border: 1px solid var(--m3-outline-variant);
  color: var(--m3-on-surface-variant);
}

.rm-search__input {
  width: 100%;
  min-width: 0;
  border: 0;
  background: transparent;
  color: var(--m3-on-surface);
  font-size: 12px;
  outline: none;
}

.rm-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.rm-card {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 14px;
  background: var(--m3-surface-container);
  overflow: hidden;
}

.rm-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
}

.rm-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1;
}

.rm-order-btns {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex-shrink: 0;
}

.rm-mini-btn {
  width: 22px;
  height: 16px;
  border-radius: 4px;
  border: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-high);
  color: var(--m3-on-surface-variant);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.rm-mini-btn:hover:not(:disabled) {
  color: var(--m3-on-surface);
  border-color: var(--accent);
}

.rm-mini-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.rm-type-ico {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--m3-surface-container-high);
  color: var(--m3-on-surface-variant);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.rm-type-ico.is-private {
  background: var(--m3-primary-container);
  color: var(--m3-on-primary-container);
}

.rm-info {
  min-width: 0;
  flex: 1;
}

.rm-name-line {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.rm-name {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--m3-on-surface);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rm-id {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11px;
  color: var(--m3-on-surface-variant);
  flex-shrink: 0;
}

.rm-meta-line {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--m3-on-surface-variant);
}

.rm-stat {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-variant-numeric: tabular-nums;
}

.rm-dot {
  width: 7px;
  height: 7px;
  border-radius: 9999px;
  background: var(--m3-outline);
}

.rm-dot.is-on {
  background: var(--accent);
}

.rm-dot.is-err {
  background: var(--error);
}

.rm-ops {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.rm-icon-btn {
  width: 34px;
  height: 34px;
  border-radius: 9999px;
  border: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-high);
  color: var(--m3-on-surface-variant);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background 140ms ease, color 140ms ease, border-color 140ms ease;
}

.rm-icon-btn:hover:not(:disabled) {
  color: var(--m3-on-surface);
  background: var(--m3-surface-container-highest);
  border-color: var(--m3-outline);
}

.rm-icon-btn.is-active {
  background: var(--m3-primary-container);
  color: var(--m3-on-primary-container);
  border-color: var(--border-accent);
}

.rm-icon-btn.is-danger:hover:not(:disabled) {
  color: var(--error-soft-text, var(--error));
  background: var(--error-soft-bg);
  border-color: var(--error);
}

.rm-icon-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.rm-danger-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 34px;
  padding: 0 12px;
  border-radius: 9999px;
  border: 1px solid var(--error);
  background: var(--error-soft-bg);
  color: var(--error-soft-text, var(--error));
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.rm-danger-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.rm-editor {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr) auto;
  gap: 8px;
  align-items: center;
  padding: 10px 12px;
  border-top: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-low);
}

.rm-input {
  height: 34px;
  width: 100%;
  min-width: 0;
  border-radius: 10px;
  border: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-high);
  padding: 0 11px;
  color: var(--m3-on-surface);
  font-size: 12.5px;
  outline: none;
}

.rm-input:focus {
  border-color: var(--accent);
}

.rm-switch {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 10px;
  border-radius: 10px;
  border: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-high);
  color: var(--m3-on-surface);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
}

.rm-switch input {
  accent-color: var(--accent);
}

.rm-filled-btn {
  height: 34px;
  padding: 0 14px;
  border-radius: 9999px;
  background: var(--accent);
  color: var(--on-primary);
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
}

.rm-filled-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.rm-empty {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 14px;
  padding: 20px;
  text-align: center;
  font-size: 12.5px;
  color: var(--m3-on-surface-variant);
}

@media (max-width: 680px) {
  .rm-editor {
    grid-template-columns: 1fr;
  }
  .rm-search {
    width: 100%;
  }
}
</style>
