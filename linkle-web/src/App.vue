<!-- src/App.vue -->
<template>
  <!-- 全局 Toast 挂载点 -->
  <ToastNotification ref="toastInstance" />

  <div class="app-viewport w-full overflow-hidden font-sans">
    <AudioEngine />
    <!-- 1. 认证遮罩 -->
    <AuthOverlay v-if="!userStore.isAuthPassed" />

    <!-- 2. 启动页 (Start Screen - Standard M3 Room Picker) -->
    <!-- 注意：点击 Connect 后，我们先不销毁它，直到 socket 连接成功，或者直接切换布局 -->
    <div v-if="userStore.isAuthPassed && !hasStarted" class="absolute inset-0 z-[var(--z-overlay)] ambient-canvas flex flex-col items-center justify-center p-4 sm:p-6">
      <div class="m3-card w-full max-w-[460px] p-6 shadow-xl">
        <div class="mb-5 flex items-center justify-between gap-3">
          <div class="brand-lockup" aria-hidden="true">
            <span class="material-symbols-outlined brand-lockup__mark">graphic_eq</span>
            <span class="brand-lockup__type">
              <span class="brand-lockup__name">Linkle</span>
            </span>
          </div>
          <div class="flex items-center gap-1">
            <button
              type="button"
              class="inline-flex h-9 items-center justify-center rounded-full px-2.5 text-xs font-semibold text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
              :aria-label="$t('settings.language')"
              :title="$t('settings.language')"
              @click="uiStore.setLocale(uiStore.locale === 'zh' ? 'en' : 'zh')"
            >
              {{ uiStore.locale === 'zh' ? 'EN' : '中文' }}
            </button>
            <button
              type="button"
              class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
              :aria-label="$t('settings.toggleTheme')"
              :title="$t('settings.toggleTheme')"
              @click="uiStore.toggleDarkMode"
            >
              <span class="material-symbols-outlined text-[20px]" aria-hidden="true">{{ uiStore.isDarkMode ? 'light_mode' : 'dark_mode' }}</span>
            </button>
            <button
              type="button"
              class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
              :aria-label="$t('settings.account.logout')"
              :title="$t('settings.account.logout')"
              @click="userStore.logout()"
            >
              <LogOut :size="18" :stroke-width="1.9" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div class="mb-3 flex items-center justify-between">
          <span class="text-sm font-semibold tracking-tight text-on-surface">{{ $t('rooms.title') }}</span>
          <button @click="roomStore.fetchRooms" class="rounded-full px-2.5 py-1 text-xs font-semibold text-primary transition-colors hover:bg-[var(--m3-state-hover)]">{{ $t('common.refresh') }}</button>
        </div>

        <div class="grid max-h-[38vh] sm:max-h-56 gap-2 overflow-y-auto pr-0.5">
          <div
              v-for="room in roomStore.rooms"
              :key="room.roomId"
              class="flex items-center justify-between gap-2 rounded-xl border px-3.5 py-3 text-left transition-colors"
              :class="roomStore.currentRoomId === room.roomId ? 'border-primary/40 bg-secondary-container text-on-secondary-container' : 'border-outline-variant bg-surface-container text-on-surface hover:bg-surface-container-high'"
          >
            <button class="min-w-0 flex-1 text-left" @click="selectRoomBeforeStart(room)">
              <span class="flex items-center gap-1.5 truncate text-sm font-semibold">
                <span v-if="room.privateRoom" class="material-symbols-outlined text-[15px] text-primary">lock</span>
                <span class="truncate">{{ room.name }}</span>
              </span>
              <span class="mt-0.5 block text-xs opacity-75">{{ room.onlineCount || 0 }} {{ $t('settings.active').toLowerCase() }}</span>
            </button>
            <div v-if="canManageRoom(room)" class="flex flex-shrink-0 items-center gap-1">
              <button
                class="flex h-8 w-8 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
                :title="$t('rooms.edit')"
                :aria-label="$t('rooms.edit')"
                @click="openEditRoom(room)"
              >
                <span class="material-symbols-outlined text-[18px]">edit</span>
              </button>
              <button
                class="flex h-8 w-8 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--error-soft-bg)] hover:text-[var(--error-soft-text)]"
                :title="$t('rooms.delete')"
                :aria-label="$t('rooms.delete')"
                @click="openDeleteRoom(room)"
              >
                <span class="material-symbols-outlined text-[18px]">delete</span>
              </button>
            </div>
          </div>
        </div>

        <div v-if="userStore.capabilities.canCreateRoom" class="mt-4 border-t border-outline-variant pt-4">
          <div class="flex gap-2">
            <input
                v-model="newRoomName"
                class="min-w-0 flex-1 rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2 text-sm text-on-surface placeholder:text-on-surface-variant outline-none transition-colors focus:border-primary"
                placeholder="Create a room..."
                :aria-label="$t('rooms.newRoomPlaceholder')"
                @keyup.enter="createRoom"
            />
            <button
              type="button"
              @click="createRoom"
              :disabled="!newRoomName.trim() || (newRoomPrivate && !newRoomPassword.trim())"
              class="m3-tonal-btn px-4 py-2 text-sm disabled:bg-surface-container-highest disabled:text-on-surface-variant disabled:opacity-65 disabled:cursor-not-allowed"
            >
              {{ $t('rooms.create') }}
            </button>
          </div>
          <label class="mt-2.5 flex items-center gap-2 text-xs text-on-surface-variant">
            <input v-model="newRoomPrivate" type="checkbox" class="h-4 w-4 accent-[var(--accent)]" />
            {{ $t('rooms.createPrivate') }}
          </label>
          <input
            v-if="newRoomPrivate"
            v-model="newRoomPassword"
            type="password"
            class="mt-2 w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2 text-sm text-on-surface placeholder:text-on-surface-variant outline-none transition-colors focus:border-primary"
            :placeholder="$t('rooms.newRoomPassword')"
            autocomplete="new-password"
            @keyup.enter="createRoom"
          />
        </div>

        <button
            @click="startGame"
            :disabled="roomStore.transition.status === 'connecting'"
            class="m3-filled-btn mt-5 min-h-[46px] w-full px-6 text-base shadow-md"
        >
          {{ roomStore.transition.status === 'connecting' ? $t('common.connecting') : $t('rooms.enter', { name: roomStore.currentRoom?.name || $t('app.lounge') }) }}
        </button>

        <p v-if="roomStore.transition.status === 'failed' && !privateRoomDialogOpen" class="mt-3 rounded-xl bg-[var(--error-soft-bg)] px-3 py-2 text-center text-sm text-[var(--error-soft-text)]" role="alert">
          {{ roomStore.transition.error.message }}
        </p>
      </div>
    </div>

    <Transition name="mp-modal-fade">
    <div v-if="editingRoom" class="fixed inset-0 z-[var(--z-modal)] flex items-center justify-center bg-[var(--overlay-backdrop)] p-4 backdrop-blur-sm">
      <div class="mp-modal-panel w-full max-w-md rounded-[28px] border border-outline-variant bg-surface-container-high p-6 shadow-2xl">
        <div class="mb-5 flex items-center justify-between">
          <h2 class="text-lg font-bold text-on-surface">{{ $t('rooms.edit') }}</h2>
          <button
            type="button"
            class="flex h-8 w-8 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            :aria-label="$t('common.close')"
            :title="$t('common.close')"
            @click="closeRoomDialog"
          >
            <span class="material-symbols-outlined text-[20px]" aria-hidden="true">close</span>
          </button>
        </div>
        <div class="space-y-4">
          <label class="block">
            <span class="mb-1.5 block text-xs font-semibold text-on-surface-variant">{{ $t('rooms.nameLabel') }}</span>
            <input
              v-model="roomForm.name"
              class="w-full rounded-xl border border-outline-variant bg-surface-container px-3.5 py-2.5 text-sm text-on-surface outline-none focus:border-primary"
            />
          </label>
          <label class="flex items-center justify-between rounded-xl border border-outline-variant bg-surface-container px-3.5 py-2.5">
            <span class="text-sm font-medium text-on-surface">{{ $t('rooms.privateLounge') }}</span>
            <input v-model="roomForm.isPrivate" type="checkbox" class="h-4 w-4 accent-[var(--accent)]" />
          </label>
          <label v-if="roomForm.isPrivate" class="block">
            <span class="mb-1.5 block text-xs font-semibold text-on-surface-variant">{{ $t('rooms.password') }}</span>
            <input
              v-model="roomForm.password"
              type="password"
              class="w-full rounded-xl border border-outline-variant bg-surface-container px-3.5 py-2.5 text-sm text-on-surface outline-none focus:border-primary"
              :placeholder="roomForm.keepExistingPassword ? $t('rooms.keepPasswordPlaceholder') : $t('rooms.requiredPasswordPlaceholder')"
            />
          </label>
          <label v-if="roomForm.isPrivate && editingRoom.privateRoom" class="flex items-center gap-2 text-sm text-on-surface-variant">
            <input v-model="roomForm.keepExistingPassword" type="checkbox" class="h-4 w-4 accent-[var(--accent)]" />
            {{ $t('rooms.keepExistingPassword') }}
          </label>
          <div v-if="roomDialogError" class="text-sm text-[var(--error-soft-text)]">{{ roomDialogError }}</div>
        </div>
        <div class="mt-6 flex justify-end gap-2">
          <button class="m3-outlined-btn px-4 py-2 text-sm" @click="closeRoomDialog">{{ $t('common.cancel') }}</button>
          <button class="m3-filled-btn px-5 py-2 text-sm" @click="saveRoomEdit">{{ $t('rooms.save') }}</button>
        </div>
      </div>
    </div>
    </Transition>

    <Transition name="mp-modal-fade">
    <div v-if="deletingRoom" class="fixed inset-0 z-[var(--z-modal)] flex items-center justify-center bg-[var(--overlay-backdrop)] p-4 backdrop-blur-sm">
      <div class="mp-modal-panel w-full max-w-sm rounded-[28px] border border-outline-variant bg-surface-container-high p-6 shadow-2xl">
        <h2 class="text-lg font-bold text-on-surface">{{ $t('rooms.deleteTitle') }}</h2>
        <p class="mt-2 text-sm text-on-surface-variant">{{ $t('rooms.deleteConfirm', { name: deletingRoom.name }) }}</p>
        <div v-if="roomDialogError" class="mt-3 text-sm text-[var(--error-soft-text)]">{{ roomDialogError }}</div>
        <div class="mt-6 flex justify-end gap-2">
          <button class="m3-outlined-btn px-4 py-2 text-sm" @click="closeRoomDialog">{{ $t('common.cancel') }}</button>
          <button class="rounded-full bg-[var(--error-soft-bg)] px-5 py-2 text-sm font-semibold text-[var(--error-soft-text)] transition-all hover:brightness-110" @click="confirmDeleteRoom">{{ $t('rooms.delete') }}</button>
        </div>
      </div>
    </div>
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

    <!-- 3. 主界面 (当 hasStarted 为 true 时显示) -->
    <MobilePreviewShell v-if="hasStarted && isMobileLayout && usePreviewShell">
      <MobileLayout />
    </MobilePreviewShell>

    <MobileLayout v-else-if="hasStarted && isMobileLayout" />

    <MainLayout
      v-else-if="hasStarted"
      @search="handleSearchClick"
      @toggle-mobile-chat="handleMobileChat"
    >
      <template #default>
        <LayoutRenderer />
      </template>
    </MainLayout>

    <!-- 4. 全局弹窗 -->
    <SearchModal v-if="!isMobileLayout && (showSearch || hasOpenedSearch)" :isOpen="showSearch" @close="showSearch = false" />
    <NamePromptModal />
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, provide, ref, onMounted, onBeforeUnmount, watch } from 'vue';
import { LogOut } from 'lucide-vue-next';
import { usePhoneLayout } from './composables/useIsMobileLayout';
import { useRoomRealtimeCoordinator } from './domains/realtime/roomRealtimeCoordinator';
import { useRealtimeConnectionStore } from './domains/realtime/realtimeConnectionStore';
import { useUserStore } from './stores/user';
import { useUiStore } from './stores/ui';
import { useRoomStore } from './stores/room';
import { useToast } from './composables/useToast';
import { useShortcuts } from './composables/useShortcuts';
import { isAPIError } from './transport/errors';

// Components
import MainLayout from './components/layout/MainLayout.vue';
import LayoutRenderer from './layouts/LayoutRenderer.vue';
import AudioEngine from './components/AudioEngine.vue';
import AuthOverlay from './components/AuthOverlay.vue';
import NamePromptModal from './components/NamePromptModal.vue';
import ToastNotification from './components/ToastNotification.vue';

const SearchModal = defineAsyncComponent(() => import('./components/SearchModal.vue'));
const PrivateRoomAccessDialog = defineAsyncComponent(() => import('./components/PrivateRoomAccessDialog.vue'));
const MobileLayout = defineAsyncComponent(() => import('./components/mobile/MobileLayout.vue'));
const MobilePreviewShell = defineAsyncComponent(() => import('./components/mobile/MobilePreviewShell.vue'));

const player = useRoomRealtimeCoordinator();
const realtimeConnection = useRealtimeConnectionStore();
const userStore = useUserStore();
const uiStore = useUiStore();
const roomStore = useRoomStore();
const hasStarted = ref(false);
const pendingStart = ref(false);
const pendingRoomCreate = ref(null);
const showSearch = ref(false);
const hasOpenedSearch = ref(false);
watch(showSearch, (open) => {
  if (open) hasOpenedSearch.value = true;
});
const newRoomName = ref('');
const newRoomPrivate = ref(false);
const newRoomPassword = ref('');
const editingRoom = ref(null);
const deletingRoom = ref(null);
const roomDialogError = ref('');
const privateRoomDialogOpen = ref(false);
const privateRoomDialogRoom = ref(null);
const privateRoomDialogAction = ref('select');
const privateRoomDialogLoading = ref(false);
const privateRoomDialogError = ref('');
const roomForm = ref({
  name: '',
  isPrivate: false,
  password: '',
  keepExistingPassword: true
});
const toastInstance = ref(null);
const { register } = useToast();

useShortcuts({
  onSearch: () => handleSearchClick(),
  onCloseModals: () => {
    showSearch.value = false;
  }
});

const phoneLayout = usePhoneLayout();
const isMobileLayout = computed(() => uiStore.forceMobileLayout || phoneLayout.value);
const usePreviewShell = computed(() => uiStore.forceMobileLayout && !phoneLayout.value);

const syncAppViewport = () => {
  const viewport = window.visualViewport;
  // Follow keyboard panning, but leave pinch zoom and its scrolling to the browser.
  const followViewport = viewport && viewport.scale === 1;
  const height = followViewport ? viewport.height : window.innerHeight;
  const top = followViewport ? Math.max(0, viewport.offsetTop) : 0;
  const style = document.documentElement.style;
  style.setProperty('--app-height', `${height}px`);
  style.setProperty('--app-top', `${top}px`);
};

const openPrivateRoomDialog = (room, action = 'select') => {
  privateRoomDialogRoom.value = room;
  privateRoomDialogAction.value = action;
  privateRoomDialogError.value = '';
  privateRoomDialogOpen.value = true;
};

const closePrivateRoomDialog = () => {
  privateRoomDialogOpen.value = false;
  privateRoomDialogRoom.value = null;
  privateRoomDialogAction.value = 'select';
  privateRoomDialogError.value = '';
  privateRoomDialogLoading.value = false;
};

const selectRoomBeforeStart = (room) => {
  if (!room?.roomId) return;
  if (room.privateRoom && !roomStore.hasValidRoomAccess(room.roomId)) {
    openPrivateRoomDialog(room, 'select');
    return;
  }
  roomStore.setCurrentRoom(room.roomId);
};

const startGame = () => {
  const room = roomStore.currentRoom;
  if (room?.privateRoom && !roomStore.hasValidRoomAccess(room.roomId)) {
    openPrivateRoomDialog(room, 'start');
    return;
  }
  pendingStart.value = true;
  roomStore.beginConnection(room.roomId);
  player.connect();
};

watch(() => realtimeConnection.hasInitialSnapshot, (ready) => {
  if (!ready || !pendingStart.value) return;
  pendingStart.value = false;
  roomStore.commitTransition(roomStore.currentRoomId);
  hasStarted.value = true;
  const createAfterConnect = pendingRoomCreate.value;
  pendingRoomCreate.value = null;
  createAfterConnect?.();
});

// A logout or revoked session ends the room lifecycle as well. Without this
// reset, a newly created guest session would inherit the previous screen
// while its realtime connection (and Presence snapshot) had already closed.
watch(() => userStore.isAuthPassed, (isAuthenticated, wasAuthenticated) => {
  if (isAuthenticated || !wasAuthenticated) return;
  player.resetRoomState();
  hasStarted.value = false;
  pendingStart.value = false;
  pendingRoomCreate.value = null;
  showSearch.value = false;
  closePrivateRoomDialog();
});

watch(() => roomStore.transition.status, (status) => {
  if (status !== 'failed') return;
  pendingStart.value = false;
  pendingRoomCreate.value = null;
  const room = roomStore.currentRoom;
  if (room?.privateRoom && !roomStore.hasValidRoomAccess(room.roomId)) {
    openPrivateRoomDialog(room, hasStarted.value ? 'reconnect' : 'start');
  }
});

const submitPrivateRoomPassword = async (password) => {
  const room = privateRoomDialogRoom.value;
  if (!room?.roomId) return;
  privateRoomDialogLoading.value = true;
  privateRoomDialogError.value = '';
  try {
    await roomStore.verifyRoomAccess(room.roomId, password);
    roomStore.setCurrentRoom(room.roomId);
    const shouldStart = privateRoomDialogAction.value === 'start';
    const shouldReconnect = privateRoomDialogAction.value === 'reconnect';
    closePrivateRoomDialog();
    if (shouldStart) {
      startGame();
    } else if (shouldReconnect) {
      roomStore.beginConnection(room.roomId);
      player.reconnectToCurrentRoom();
    }
  } catch (error) {
    privateRoomDialogError.value = isAPIError(error) ? error.message : 'Room password could not be verified';
  } finally {
    privateRoomDialogLoading.value = false;
  }
};

const createRoom = () => {
  const name = newRoomName.value.trim();
  const password = newRoomPassword.value;
  if (!name || (newRoomPrivate.value && !password.trim())) return;

  const submitCreate = () => {
    roomStore.createRoom(name, { isPrivate: newRoomPrivate.value, password });
    newRoomName.value = '';
    newRoomPrivate.value = false;
    newRoomPassword.value = '';
  };

  if (!hasStarted.value) {
    pendingRoomCreate.value = submitCreate;
    startGame();
    return;
  }

  if (userStore.isGuest) {
    userStore.setPostNameAction(() => submitCreate());
    userStore.showNameModal = true;
    return;
  }

  submitCreate();
};

const canManageRoom = (room) => !room?.system && userStore.capabilitiesForRoom(room.creatorPublicId).canManageCurrentRoom;

const closeRoomDialog = () => {
  editingRoom.value = null;
  deletingRoom.value = null;
  roomDialogError.value = '';
};

const openEditRoom = (room) => {
  if (!canManageRoom(room)) return;
  editingRoom.value = room;
  deletingRoom.value = null;
  roomDialogError.value = '';
  roomForm.value = {
    name: room.name || '',
    isPrivate: Boolean(room.privateRoom),
    password: '',
    keepExistingPassword: Boolean(room.privateRoom)
  };
};

const saveRoomEdit = async () => {
  if (!editingRoom.value) return;
  roomDialogError.value = '';
  const name = roomForm.value.name.trim();
  if (!name) {
    roomDialogError.value = 'Room name cannot be empty';
    return;
  }
  if (roomForm.value.isPrivate && !roomForm.value.keepExistingPassword && !roomForm.value.password.trim()) {
    roomDialogError.value = 'Private Lounge password is required';
    return;
  }
  try {
    await roomStore.updateRoom(editingRoom.value.roomId, {
      name,
      isPrivate: roomForm.value.isPrivate,
      password: roomForm.value.password,
      keepExistingPassword: roomForm.value.keepExistingPassword
    });
    closeRoomDialog();
  } catch (error) {
    roomDialogError.value = error?.response?.data?.message || 'Failed to update Lounge';
  }
};

const openDeleteRoom = (room) => {
  if (!canManageRoom(room)) return;
  deletingRoom.value = room;
  editingRoom.value = null;
  roomDialogError.value = '';
};

const confirmDeleteRoom = async () => {
  if (!deletingRoom.value) return;
  roomDialogError.value = '';
  try {
    await roomStore.deleteRoom(deletingRoom.value.roomId);
    closeRoomDialog();
  } catch (error) {
    roomDialogError.value = error?.response?.data?.message || 'Failed to delete Lounge';
  }
};

const handleSearchClick = () => {
  // 简单的搜索逻辑代理
  if (!userStore.hasDisplayName) {
    userStore.setPostNameAction(() => { showSearch.value = true; });
    userStore.showNameModal = true;
  } else {
    showSearch.value = true;
  }
};

provide('openSearch', handleSearchClick);

const handleMobileChat = () => {
  // chat is a layout module on desktop; no overlay needed
};

onMounted(() => {

  roomStore.fetchRooms();
  syncAppViewport();
  window.addEventListener('resize', syncAppViewport);
  window.addEventListener('orientationchange', syncAppViewport);
  window.visualViewport?.addEventListener('resize', syncAppViewport);
  window.visualViewport?.addEventListener('scroll', syncAppViewport);

  const params = new URLSearchParams(window.location.search);
  const mobilePreview = params.get('mobilePreview');
  if (mobilePreview === '1') uiStore.setForceMobileLayout(true);
  if (mobilePreview === '0') uiStore.setForceMobileLayout(false);

  if (toastInstance.value) register(toastInstance.value);
});

onBeforeUnmount(() => {
  window.removeEventListener('resize', syncAppViewport);
  window.removeEventListener('orientationchange', syncAppViewport);
  window.visualViewport?.removeEventListener('resize', syncAppViewport);
  window.visualViewport?.removeEventListener('scroll', syncAppViewport);
});
</script>
