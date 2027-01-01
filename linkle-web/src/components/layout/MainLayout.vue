<template>
  <div class="h-[var(--app-height)] w-full relative flex flex-col overflow-hidden bg-bg-base text-text-primary font-body text-body selection:bg-primary selection:text-on-primary" style="--top-bar-height: 64px;">
    <StageBackground />

      <!-- Standard M3 Top App Bar -->
      <header class="desktop-top-bar fixed top-0 z-50 grid h-[64px] w-full items-center gap-4 border-b border-outline-variant bg-surface-container-lowest/90 px-5 backdrop-blur-md">
        <div class="desktop-top-bar__room flex min-w-0 items-center gap-3">
          <div class="flex min-w-0 items-center">
            <button
              class="flex min-w-0 items-center gap-2 rounded-full border border-outline-variant bg-surface-container-low px-3.5 py-1.5 text-sm font-bold tracking-tight text-on-surface transition-colors hover:bg-surface-container-high focus-visible:ring-2 focus-visible:ring-[var(--accent-muted)]"
              @click="toggleRoomMenu"
              :aria-label="t('rooms.currentRoom', { name: currentRoomName })"
              :title="t('rooms.currentRoom', { name: currentRoomName })"
            >
              <span
                class="h-2 w-2 shrink-0 rounded-full"
                :class="realtimeConnection.connected ? 'bg-primary' : 'bg-error'"
                :title="realtimeConnection.connected ? t('settings.connected') : t('settings.disconnected')"
              />
              <span class="truncate">{{ currentRoomName }}</span>
              <span
                class="material-symbols-outlined text-[18px] text-on-surface-variant transition-transform duration-200"
                :class="{ 'rotate-180': isRoomMenuOpen }"
              >expand_more</span>
            </button>
          </div>
          <Transition name="mp-popover-fade">
          <div
            v-if="isRoomMenuOpen"
            class="absolute left-5 top-[60px] z-50 w-[340px] origin-top-left rounded-2xl border border-outline-variant bg-surface-container p-3.5 shadow-2xl"
          >
            <div class="mb-3 flex items-center justify-between px-1">
              <span class="font-micro text-[10px] font-bold uppercase tracking-[0.14em] text-on-surface-variant">{{ t('rooms.title') }}</span>
              <button class="rounded-full px-2 py-0.5 text-[11px] font-semibold text-primary transition-colors hover:bg-[var(--m3-state-hover)]" @click="roomStore.fetchRooms()">{{ t('common.refresh') }}</button>
            </div>
            <div class="max-h-[320px] space-y-1.5 overflow-y-auto pr-1 custom-scrollbar">
              <div
                v-for="room in roomStore.rooms"
                :key="room.roomId"
                class="group flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 transition-colors"
                :class="roomStore.currentRoomId === room.roomId ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface hover:bg-surface-container-high'"
              >
                <button
                  type="button"
                  class="flex min-w-0 flex-1 flex-col text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--accent-muted)] rounded-md"
                  @click="attemptSwitchRoom(room)"
                >
                  <span class="flex items-center gap-1.5 truncate font-compact text-sm font-semibold">
                    <span v-if="room.privateRoom" class="material-symbols-outlined text-[14px] text-primary" aria-hidden="true">lock</span>
                    <span class="truncate">{{ room.name }}</span>
                  </span>
                  <span class="text-[11px] opacity-75 font-mono tracking-tight">
                    {{ room.roomId === roomStore.currentRoomId ? Math.max(room.onlineCount || 0, presenceStore.count) : (room.onlineCount || 0) }} {{ t('settings.active').toLowerCase() }}
                  </span>
                </button>
                
                <div class="flex shrink-0 items-center gap-1.5">
                  <span v-if="roomStore.currentRoomId === room.roomId" class="h-2 w-2 rounded-full bg-primary" aria-hidden="true"></span>
                  <button
                    v-if="canDeleteRoom(room)"
                    type="button"
                    class="inline-flex h-7 w-7 items-center justify-center rounded-full opacity-0 group-hover:opacity-75 group-focus-within:opacity-75 focus-visible:opacity-100 hover:!opacity-100 hover:bg-[var(--error-soft-bg)] hover:text-error transition-all"
                    :aria-label="t('rooms.delete')"
                    :title="t('rooms.delete')"
                    @click="deleteRoom(room)"
                  >
                    <span class="material-symbols-outlined text-[17px]" aria-hidden="true">delete</span>
                  </button>
                </div>
              </div>
            </div>
            <div class="mt-3 flex gap-2 border-t border-outline-variant pt-3">
              <input
                v-model="newRoomName"
                class="min-w-0 flex-1 rounded-xl border border-outline-variant bg-surface-container-high px-3 py-2 text-sm outline-none focus:border-primary text-on-surface placeholder:text-on-surface-variant transition-colors"
                :placeholder="t('rooms.newRoomPlaceholder')"
                :aria-label="t('rooms.newRoomPlaceholder')"
                @keyup.enter="createRoom"
              />
              <button
                type="button"
                class="m3-filled-btn px-4 text-xs disabled:bg-surface-container-highest disabled:text-on-surface-variant disabled:opacity-65 disabled:cursor-not-allowed"
                :disabled="!newRoomName.trim() || (newRoomPrivate && !newRoomPassword.trim())"
                @click="createRoom"
              >
                {{ t('rooms.create') }}
              </button>
            </div>
            <label class="mt-2.5 flex items-center gap-2 text-xs text-on-surface-variant">
              <input v-model="newRoomPrivate" type="checkbox" class="h-4 w-4 accent-[var(--accent)]" />
              {{ t('rooms.createPrivate') }}
            </label>
            <input
              v-if="newRoomPrivate"
              v-model="newRoomPassword"
              type="password"
              class="mt-2 w-full rounded-xl border border-outline-variant bg-surface-container-high px-3 py-2 text-sm text-on-surface outline-none focus:border-primary"
              :placeholder="t('rooms.newRoomPassword')"
              autocomplete="new-password"
              @keyup.enter="createRoom"
            />
          </div>
          </Transition>
        </div>
          <button
            type="button"
            class="desktop-top-bar__search flex h-10 min-w-0 w-full cursor-pointer items-center gap-2.5 rounded-full border border-outline-variant bg-surface-container-high px-4 text-left transition-colors hover:bg-surface-container-highest focus-visible:ring-2 focus-visible:ring-[var(--accent-muted)]"
            :aria-label="t('search.searchAndAdd')"
            :title="t('search.searchAndAdd')"
            @click="handleSearchClick"
          >
            <span class="material-symbols-outlined text-on-surface-variant text-[18px]">search</span>
            <span class="text-on-surface-variant font-compact text-compact truncate">{{ t('search.placeholder') }}</span>
            <kbd class="ml-auto hidden sm:inline-flex items-center rounded-md border border-outline-variant bg-surface-container-highest px-1.5 py-0.5 font-mono text-[10px] font-medium text-on-surface-variant">Ctrl K</kbd>
          </button>
        <div class="desktop-top-bar__actions flex flex-shrink-0 items-center justify-end gap-2">
          <div ref="videoControls" class="flex items-center gap-2 empty:hidden" />

          <!-- Lightweight 3-Mode Workspace Segmented Switcher (Focus / Studio / Split) -->
          <div
            class="desktop-workspace-seg inline-flex shrink-0 items-center rounded-full border border-outline-variant bg-surface-container-low p-0.5"
            role="group"
            :aria-label="t('layout.editLayout')"
          >
            <button
              type="button"
              class="desktop-workspace-seg__btn"
              :class="{ 'is-active': effectiveWorkspaceMode === 'focus' }"
              :aria-pressed="effectiveWorkspaceMode === 'focus'"
              :title="t('layout.workspace.focusTitle')"
              @click="selectWorkspaceMode('focus')"
            >
              {{ t('layout.workspace.focus') }}
            </button>
            <button
              type="button"
              class="desktop-workspace-seg__btn"
              :class="{ 'is-active': effectiveWorkspaceMode === 'studio' }"
              :aria-pressed="effectiveWorkspaceMode === 'studio'"
              :title="t('layout.workspace.studioTitle')"
              @click="selectWorkspaceMode('studio')"
            >
              {{ t('layout.workspace.studio') }}
            </button>
            <button
              type="button"
              class="desktop-workspace-seg__btn"
              :class="{ 'is-active': effectiveWorkspaceMode === 'split' }"
              :aria-pressed="effectiveWorkspaceMode === 'split'"
              :title="t('layout.workspace.splitTitle')"
              @click="selectWorkspaceMode('split')"
            >
              {{ t('layout.workspace.split') }}
            </button>
          </div>

          <div class="relative">
            <button
              type="button"
              class="flex items-center gap-1.5 cursor-pointer rounded-full border border-outline-variant bg-surface-container-high py-1 pl-1 pr-2.5 transition-colors hover:bg-surface-container-highest focus-visible:ring-2 focus-visible:ring-[var(--accent-muted)]"
              :aria-label="t('settings.activeUsers')"
              :title="t('settings.activeUsers')"
              @click="toggleUserList"
            >
              <div class="flex -space-x-1.5 items-center">
                <div
                  v-for="user in visibleUsers"
                  :key="user.publicId || user.name"
                  class="flex h-7 w-7 items-center justify-center online-user-avatar text-on-primary-container"
                  :title="user.name"
                >
                  <span class="font-micro text-[10px] font-bold uppercase">{{ getInitials(user.name) }}</span>
                </div>
                <div
                  v-if="extraUserCount > 0"
                  class="flex h-7 min-w-7 items-center justify-center rounded-full border-2 border-surface-container-high bg-secondary-container px-1.5 text-on-secondary-container"
                  :title="t('settings.moreActiveUsers', { count: extraUserCount })"
                >
                  <span class="font-micro text-[10px] font-bold">+{{ extraUserCount }}</span>
                </div>
              </div>
              <span class="text-xs font-semibold tabular-nums text-on-surface-variant">{{ presenceStore.count }}</span>
            </button>

            <Transition name="mp-popover-fade">
            <div
              v-if="isUserListOpen"
              class="absolute right-0 top-12 z-50 w-[320px] origin-top-right overflow-y-auto rounded-2xl border border-outline-variant bg-surface-container shadow-2xl"
              style="max-height: min(520px, calc(var(--app-height) - 96px));"
            >
              <UserList />
            </div>
            </Transition>
          </div>

          <button @click="uiStore.toggleDarkMode" class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface" :aria-label="t('settings.toggleTheme')" :title="t('settings.toggleTheme')">
            <span class="material-symbols-outlined text-[20px]">{{ uiStore.isDarkMode ? 'light_mode' : 'dark_mode' }}</span>
          </button>

          <div class="relative">
            <button @click="toggleSettings" class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface" :aria-label="t('settings.title')" :title="t('settings.title')">
              <span class="material-symbols-outlined text-[20px]">settings</span>
            </button>

          </div>
        </div>
      </header>
      <Transition name="mp-modal-fade">
        <SettingsCenter v-if="isSettingsOpen" @close="isSettingsOpen = false" />
      </Transition>
      <PrivateRoomAccessDialog
        v-if="privateRoomDialogOpen"
        :open="privateRoomDialogOpen"
        :room="privateRoomDialogRoom"
        :loading="privateRoomDialogLoading"
        :error="privateRoomDialogError"
        @submit="submitPrivateRoomPassword"
        @cancel="closePrivateRoomDialog"
      />

      <!-- Main Immersive Canvas -->
      <main class="relative z-20 flex w-full items-center justify-center px-3 lg:px-4 pt-[var(--top-bar-height)]" style="height: var(--app-height);">
        <div
          class="flex w-full min-h-0 items-stretch overflow-visible transition-all duration-300"
          :style="{
            '--stage-scale': uiStore.mainStageScale,
            '--stage-height': 'calc(var(--app-height) / var(--global-zoom) - var(--top-bar-height) / var(--global-zoom) - 24px)',
            '--global-zoom': uiStore.globalZoomLevel,
            maxWidth: `min(calc(1680px * ${uiStore.mainStageScale}), calc((100% - 16px) / ${uiStore.globalZoomLevel}))`,
            height: 'var(--stage-height)',
            transform: `scale(${uiStore.globalZoomLevel})`,
            transformOrigin: 'center center'
          }"
          id="main-content-grid"
        >
          <slot />
        </div>
      </main>
  </div>
</template>


<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onBeforeUnmount, ref } from 'vue';
import { useWindowSize } from '@vueuse/core';
import { useVideoViewStore } from '../../domains/playback/videoView';
import { useI18n } from 'vue-i18n';
import type { RoomSummary } from '../../contracts/generated/models';
import StageBackground from '../ui/StageBackground.vue';
import UserList from '../UserList.vue';

const SettingsCenter = defineAsyncComponent(() => import('../SettingsCenter.vue'));
const PrivateRoomAccessDialog = defineAsyncComponent(() => import('../PrivateRoomAccessDialog.vue'));
import { useUserStore } from '../../stores/user';
import { useUiStore, type DesktopWorkspaceMode } from '../../stores/ui';
import { ROOM_SWITCH_PASSWORD_REQUIRED, useRoomRealtimeCoordinator } from '../../domains/realtime/roomRealtimeCoordinator';
import { useRoomPresenceStore } from '../../domains/realtime/roomPresenceStore';
import { useRealtimeConnectionStore } from '../../domains/realtime/realtimeConnectionStore';
import { useRoomStore } from '../../stores/room';
import { extractErrorMessage } from '../../utils/errors';
import { useToast } from '../../composables/useToast';

const emit = defineEmits(['search', 'toggle-mobile-chat']);
const { t } = useI18n();
const userStore = useUserStore();
const uiStore = useUiStore();
const videoView = useVideoViewStore();
const videoControls = ref<HTMLElement | null>(null);
onMounted(() => { videoView.desktopControlTarget = videoControls.value; });
onBeforeUnmount(() => { videoView.desktopControlTarget = null; });
const presenceStore = useRoomPresenceStore();
const realtimeConnection = useRealtimeConnectionStore();
const realtimeCoordinator = useRoomRealtimeCoordinator();
const roomStore = useRoomStore();
const toast = useToast();


const isSettingsOpen = ref(false);
const isUserListOpen = ref(false);
const isRoomMenuOpen = ref(false);
const newRoomName = ref('');
const newRoomPrivate = ref(false);
const newRoomPassword = ref('');
const privateRoomDialogOpen = ref(false);
const privateRoomDialogRoom = ref<RoomSummary | null>(null);
const privateRoomDialogLoading = ref(false);
const privateRoomDialogError = ref('');
const currentRoomName = computed(() => roomStore.currentRoom?.name || t('app.lounge'));
const visibleUsers = computed(() => presenceStore.users.slice(0, 3));
const extraUserCount = computed(() => Math.max(0, presenceStore.count - visibleUsers.value.length));
const { width: windowWidth } = useWindowSize();
const isNarrowViewport = computed(() => windowWidth.value <= 1080);
const effectiveWorkspaceMode = computed<DesktopWorkspaceMode>(() => (
  isNarrowViewport.value && !uiStore.narrowOverlayOpen ? 'focus' : uiStore.desktopWorkspaceMode
));
const selectWorkspaceMode = (mode: DesktopWorkspaceMode) => {
  if (isNarrowViewport.value) {
    if (mode === 'focus') {
      uiStore.setNarrowOverlayOpen(false);
    } else {
      uiStore.setDesktopWorkspaceMode(mode);
      uiStore.setNarrowOverlayOpen(true);
    }
    return;
  }
  uiStore.setDesktopWorkspaceMode(mode);
};

onMounted(() => {
  uiStore.fetchConfig();
});

const handleSearchClick = () => {
  emit('search');
}

const toggleSettings = () => {
  isSettingsOpen.value = !isSettingsOpen.value;
  if (isSettingsOpen.value) isUserListOpen.value = false;
  if (isSettingsOpen.value) isRoomMenuOpen.value = false;
};

const toggleUserList = () => {
  isUserListOpen.value = !isUserListOpen.value;
  if (isUserListOpen.value) isSettingsOpen.value = false;
  if (isUserListOpen.value) isRoomMenuOpen.value = false;
};

const toggleRoomMenu = () => {
  isRoomMenuOpen.value = !isRoomMenuOpen.value;
  if (isRoomMenuOpen.value) {
    isSettingsOpen.value = false;
    isUserListOpen.value = false;
    roomStore.fetchRooms();
  }
};

const openPrivateRoomDialog = (room: RoomSummary) => {
  privateRoomDialogRoom.value = room;
  privateRoomDialogError.value = '';
  privateRoomDialogOpen.value = true;
};

const closePrivateRoomDialog = () => {
  privateRoomDialogOpen.value = false;
  privateRoomDialogRoom.value = null;
  privateRoomDialogError.value = '';
  privateRoomDialogLoading.value = false;
};

const attemptSwitchRoom = async (room: RoomSummary) => {
  if (!room?.roomId) return;
  try {
    await realtimeCoordinator.switchRoom(room.roomId);
    isRoomMenuOpen.value = false;
  } catch (error) {
    if (error && typeof error === 'object' && 'code' in error && error.code === ROOM_SWITCH_PASSWORD_REQUIRED) {
      openPrivateRoomDialog(room);
      return;
    }
    toast.error(extractErrorMessage(error, 'Could not switch Lounge'));
  }
};

const submitPrivateRoomPassword = async (password: string) => {
  const room = privateRoomDialogRoom.value;
  if (!room?.roomId) return;
  privateRoomDialogLoading.value = true;
  privateRoomDialogError.value = '';
  try {
    await realtimeCoordinator.switchRoom(room.roomId, password);
    closePrivateRoomDialog();
    isRoomMenuOpen.value = false;
  } catch (error) {
    privateRoomDialogError.value = extractErrorMessage(error, 'Room password could not be verified');
  } finally {
    privateRoomDialogLoading.value = false;
  }
};

const createRoom = () => {
  const name = newRoomName.value.trim();
  const password = newRoomPassword.value;
  if (!name || (newRoomPrivate.value && !password.trim())) return;
  if (userStore.isGuest) {
    userStore.setPostNameAction(() => roomStore.createRoom(name, { isPrivate: newRoomPrivate.value, password }));
    userStore.showNameModal = true;
    return;
  }
  roomStore.createRoom(name, { isPrivate: newRoomPrivate.value, password });
  newRoomName.value = '';
  newRoomPrivate.value = false;
  newRoomPassword.value = '';
};

const canDeleteRoom = (room: RoomSummary) => !room.system && userStore.capabilitiesForRoom(room.creatorPublicId).canManageCurrentRoom;

const deleteRoom = (room: RoomSummary) => {
  roomStore.deleteRoom(room.roomId);
};

const getInitials = (name = '') => {
  const normalized = String(name).trim();
  if (!normalized) return '?';
  const [first, second] = normalized.split(/\s+/);
  if (first && second) return `${first.charAt(0)}${second.charAt(0)}`.toUpperCase();
  return normalized.slice(0, 2).toUpperCase();
};
</script>

<style scoped>
.desktop-top-bar {
  grid-template-columns: minmax(0, 1fr) minmax(220px, 400px) minmax(0, 1fr);
}

@media (max-width: 1200px) {
  .desktop-top-bar {
    grid-template-columns: minmax(0, 1fr) minmax(190px, 280px) minmax(0, 1fr);
  }
}

@media (max-width: 960px) {
  .desktop-top-bar {
    grid-template-columns: auto minmax(160px, 1fr) auto;
  }
}

.desktop-workspace-seg__btn {
  display: inline-flex;
  height: 28px;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-full);
  padding: 0 11px;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  color: var(--m3-on-surface-variant);
  transition: background-color var(--motion-exit) var(--motion-ease-standard),
    color var(--motion-exit) var(--motion-ease-standard);
}

.desktop-workspace-seg__btn:hover {
  color: var(--m3-on-surface);
}

.desktop-workspace-seg__btn.is-active {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.online-user-avatar {
  border-radius: 50%;
  background: var(--m3-primary-container);
  box-shadow: 0 0 0 1.5px var(--m3-surface-container-high);
}

.desktop-top-bar__actions { min-width: 0; }
.desktop-top-bar__search > .material-symbols-outlined { flex-shrink: 0; }
</style>
