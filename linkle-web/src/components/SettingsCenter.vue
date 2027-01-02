<template>
  <div class="settings-center">
    <div class="settings-center__shell mp-modal-panel" :class="{ 'settings-center__shell--mobile': mobile }">
      <header class="settings-center__header">
        <div>
          <h2 class="settings-center__title">{{ t('settings.title') }}</h2>
        </div>
        <button type="button" class="settings-center__close" :aria-label="t('common.close')" @click="$emit('close')">
          <span class="material-symbols-outlined">close</span>
        </button>
      </header>

      <div class="settings-center__body">
        <nav class="settings-center__nav" aria-label="Settings sections">
          <button
            v-for="section in sections"
            :key="section.id"
            type="button"
            class="settings-center__nav-item"
            :aria-label="section.label"
            :title="section.label"
            :class="{ 'settings-center__nav-item--active': activeSection === section.id }"
            @click="activeSection = section.id"
          >
            <span class="material-symbols-outlined text-[18px]">{{ section.icon }}</span>
            <span>{{ t(`settings.sectionNames.${section.id}`) }}</span>
          </button>
        </nav>

        <main class="settings-center__content">
          <Transition name="settings-fade" mode="out-in">
          <section v-if="activeSection === 'general'" key="general" class="settings-section">
            <h3 class="settings-section__title">{{ t('settings.general') }}</h3>
            <div class="settings-grid">
              <div class="settings-control-block">
                <div class="settings-control-block__header">
                  <span>{{ t('settings.theme') }}</span>
                </div>
                <div class="settings-segment">
                  <button type="button" :class="{ active: ui.isDarkMode }" @click="ui.isDarkMode || ui.toggleDarkMode()">
                    {{ t('settings.dark') }}
                  </button>
                  <button type="button" :class="{ active: !ui.isDarkMode }" @click="!ui.isDarkMode || ui.toggleDarkMode()">
                    {{ t('settings.light') }}
                  </button>
                </div>
              </div>
              <div class="settings-control-block">
                <div class="settings-control-block__header">
                  <span>{{ t('settings.language') }}</span>
                </div>
                <div class="settings-segment">
                  <button type="button" :class="{ active: ui.locale === 'zh' }" @click="ui.setLocale('zh')">
                    {{ t('settings.chinese') }}
                  </button>
                  <button type="button" :class="{ active: ui.locale === 'en' }" @click="ui.setLocale('en')">
                    {{ t('settings.english') }}
                  </button>
                </div>
              </div>
            </div>

            <div class="settings-control-block">
              <div class="settings-control-block__header">
                <span>{{ t('settings.stageDensity') }}</span>
                <strong>{{ Math.round(ui.mainStageScale * 100) }}%</strong>
              </div>
              <input :value="ui.mainStageScale" type="range" min="0.90" max="1.20" step="0.02" class="settings-range" @input="e => ui.setMainStageScale(e.target.value)" />
            </div>
            <div class="settings-control-block">
              <div class="settings-control-block__header">
                <span>{{ t('settings.globalZoom') }}</span>
                <strong>{{ Math.round(ui.globalZoomLevel * 100) }}%</strong>
              </div>
              <input :value="ui.globalZoomLevel" type="range" min="1.0" max="1.5" step="0.05" class="settings-range" @input="e => ui.setGlobalZoomLevel(e.target.value)" />
            </div>
            <div class="settings-control-block">
              <div class="settings-control-block__header">
                <span>{{ t('settings.mobileDensity') }}</span>
                <strong>{{ ui.mobileNowDensity }}</strong>
              </div>
              <div class="settings-segment">
                <button v-for="density in ['compact', 'standard', 'relaxed']" :key="density" type="button" :class="{ active: ui.mobileNowDensity === density }" @click="ui.setMobileNowDensity(density)">
                  {{ t(`settings.${density}`) }}
                </button>
              </div>
            </div>
            <fieldset class="min-w-0">
              <legend class="settings-section__title">{{ t('settings.platformVolumeOffsets') }}</legend>
              <div class="settings-grid">
                <label v-for="platform in volumePlatforms" :key="platform.id" class="settings-control-block">
                  <span class="settings-control-block__header">
                    <span>{{ t(`platforms.${platform.id}`, platform.label) }}</span>
                    <strong>{{ t('settings.decibels', { value: ui.getPlatformVolumeOffset(platform.id) }) }}</strong>
                  </span>
                  <input
                    type="range"
                    class="settings-range"
                    :value="ui.getPlatformVolumeOffset(platform.id)"
                    :min="MIN_PLATFORM_VOLUME_OFFSET_DB"
                    :max="MAX_PLATFORM_VOLUME_OFFSET_DB"
                    step="1"
                    :aria-label="t(`platforms.${platform.id}`, platform.label)"
                    :aria-valuetext="t('settings.decibels', { value: ui.getPlatformVolumeOffset(platform.id) })"
                    @input="e => ui.setPlatformVolumeOffset(platform.id, e.target.valueAsNumber)"
                  />
                </label>
              </div>
            </fieldset>
          </section>

          <section v-else-if="activeSection === 'members'" key="members" class="settings-section">
            <h3 class="settings-section__title">{{ t('settings.onlineMembers') }}</h3>
            <div class="settings-members">
              <div v-for="member in displayMembers" :key="member.publicId || member.name" class="settings-member">
                <span class="settings-member__avatar">{{ getInitials(member.name) }}</span>
                <span class="min-w-0">
                  <strong class="block truncate">{{ member.name }}</strong>
                  <small>{{ member.isGuest ? t('settings.guest') : t('settings.member') }}</small>
                </span>
              </div>
            </div>
          </section>

          <section v-else-if="activeSection === 'account'" key="account" class="settings-section">
            <PersonalInfoPanel @logged-out="$emit('close')" />
          </section>

          <section v-else-if="activeSection === 'room'" key="room" class="settings-section">
            <template v-if="canManageCurrentRoom">
              <h3 class="settings-section__title">{{ t('settings.currentRoom') }}</h3>
              <div class="settings-control-block">
                <label class="settings-control-block__header" for="settings-room-name">
                  <span>{{ t('settings.roomName') }}</span>
                </label>
                <input id="settings-room-name" v-model="roomForm.name" class="settings-input" maxlength="64" />
              </div>
              <label class="settings-row">
                <span>{{ t('rooms.createPrivate') }}</span>
                <input v-model="roomForm.isPrivate" type="checkbox" class="settings-checkbox" />
              </label>
              <div v-if="roomForm.isPrivate" class="settings-control-block">
                <label class="settings-control-block__header" for="settings-room-password">
                  <span>{{ t('rooms.password') }}</span>
                </label>
                <input id="settings-room-password" v-model="roomForm.password" type="password" class="settings-input" :placeholder="t('settings.keepRoomPassword')" />
                <label v-if="room.currentRoom.privateRoom" class="settings-row">
                  <span>{{ t('settings.keepExistingPassword') }}</span>
                  <input v-model="roomForm.keepExistingPassword" type="checkbox" class="settings-checkbox" />
                </label>
              </div>
              <p v-if="roomError" class="text-sm text-error">{{ roomError }}</p>
              <button class="settings-row" type="button" :disabled="savingRoom || !roomForm.name.trim()" @click="saveRoom">
                <span>{{ t('settings.saveRoom') }}</span>
                <strong>{{ savingRoom ? t('settings.saving') : t('common.done') }}</strong>
              </button>
            </template>

            <!-- Per-Room Bilibili Live Danmaku Integration -->
            <div v-if="canConfigureBilibiliLive" class="flex flex-col gap-3" :class="{ 'mt-5 border-t border-outline-variant pt-5': canManageCurrentRoom }">
              <div class="flex items-center justify-between gap-2">
                <h3 class="settings-section__title !m-0">{{ t('settings.bilibiliLive.title') }}</h3>
                <span
                  class="inline-flex items-center gap-1.5 rounded-full border border-outline-variant bg-surface-container-high px-2.5 py-0.5 text-[11px] font-semibold"
                  :class="biliLiveState === 'connected' ? 'text-primary' : biliLiveState === 'error' ? 'text-error' : 'text-on-surface-variant'"
                >
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="biliLiveState === 'connected' ? 'bg-primary' : biliLiveState === 'error' ? 'bg-error' : 'bg-on-surface-variant'"
                  />
                  <span>{{ t(`settings.bilibiliLive.state.${biliLiveState}`) }}</span>
                  <span v-if="biliLiveStatus?.resolvedRoomId && biliLiveState === 'connected'" class="font-mono opacity-80">#{{ biliLiveStatus.resolvedRoomId }}</span>
                </span>
              </div>

              <label class="settings-row">
                <span>{{ t('settings.bilibiliLive.enable') }}</span>
                <input v-model="biliLiveForm.enabled" type="checkbox" class="settings-checkbox" />
              </label>

              <div class="settings-control-block">
                <label class="settings-control-block__header" for="settings-bili-room-id">
                  <span>{{ t('settings.bilibiliLive.roomId') }}</span>
                </label>
                <input
                  id="settings-bili-room-id"
                  v-model="biliLiveForm.liveRoomId"
                  type="text"
                  inputmode="numeric"
                  class="settings-input"
                  :placeholder="t('settings.bilibiliLive.roomIdPlaceholder')"
                />
              </div>

              <div class="settings-control-block">
                <div class="settings-control-block__header">
                  <span>{{ t('settings.bilibiliLive.defaultPlatform') }}</span>
                </div>
                <div class="settings-segmented">
                  <button
                    type="button"
                    class="settings-segmented__btn"
                    :class="{ 'is-active': biliLiveForm.defaultPlatform === 'netease' }"
                    @click="biliLiveForm.defaultPlatform = 'netease'"
                  >
                    {{ t('platforms.netease') }}
                  </button>
                  <button
                    type="button"
                    class="settings-segmented__btn"
                    :class="{ 'is-active': biliLiveForm.defaultPlatform === 'bilibili' }"
                    @click="biliLiveForm.defaultPlatform = 'bilibili'"
                  >
                    {{ t('platforms.bilibili') }}
                  </button>
                </div>
                <p class="text-xs text-on-surface-variant">{{ t('settings.bilibiliLive.defaultPlatformHint') }}</p>
              </div>

              <div class="settings-control-block">
                <label class="settings-control-block__header" for="settings-bili-cooldown">
                  <span>{{ t('settings.bilibiliLive.cooldown') }}</span>
                  <strong>{{ biliLiveForm.cooldownSeconds }}s</strong>
                </label>
                <input
                  id="settings-bili-cooldown"
                  v-model.number="biliLiveForm.cooldownSeconds"
                  type="number"
                  min="0"
                  max="300"
                  step="5"
                  class="settings-input"
                />
              </div>

              <p class="text-xs text-on-surface-variant">{{ t('settings.bilibiliLive.commandsHint') }}</p>
              <p v-if="biliLiveStatus?.lastError && biliLiveState === 'error'" class="text-xs text-error">{{ biliLiveStatus.lastError }}</p>
              <p v-if="biliLiveError" class="text-sm text-error">{{ biliLiveError }}</p>
              <p v-if="biliLiveSaved" class="text-xs font-medium text-primary">{{ biliLiveSaved }}</p>

              <button
                class="settings-row"
                type="button"
                :disabled="savingBiliLive || (biliLiveForm.enabled && !parsedBiliRoomId)"
                @click="saveBilibiliLive"
              >
                <span>{{ t('settings.bilibiliLive.save') }}</span>
                <strong>{{ savingBiliLive ? t('settings.saving') : t('common.done') }}</strong>
              </button>

              <div v-if="biliOverlayUrl" class="settings-control-block mt-2 border-t border-outline-variant pt-3">
                <div class="settings-control-block__header">
                  <span>{{ t('settings.bilibiliLive.overlayTitle') }}</span>
                  <div class="flex items-center gap-1.5">
                    <button
                      type="button"
                      class="rounded-full px-2.5 py-1 text-[11px] font-semibold transition-colors"
                      :class="overlayLayout === 'rail' ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)]'"
                      @click="overlayLayout = 'rail'"
                    >
                      {{ t('settings.bilibiliLive.overlayRail') }}
                    </button>
                    <button
                      type="button"
                      class="rounded-full px-2.5 py-1 text-[11px] font-semibold transition-colors"
                      :class="overlayLayout === 'bar' ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)]'"
                      @click="overlayLayout = 'bar'"
                    >
                      {{ t('settings.bilibiliLive.overlayBar') }}
                    </button>
                    <label class="inline-flex cursor-pointer items-center gap-1 rounded-full border border-outline-variant px-2 py-0.5 text-[11px] text-on-surface-variant">
                      <input v-model="overlayTransparent" type="checkbox" class="accent-[var(--accent)]" />
                      <span>OBS</span>
                    </label>
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  <input
                    type="text"
                    readonly
                    :value="biliOverlayUrl"
                    class="settings-input flex-1 font-mono text-xs"
                    :aria-label="t('settings.bilibiliLive.overlayTitle')"
                  />
                  <button
                    type="button"
                    class="m3-tonal-btn h-9 px-3 text-xs shrink-0"
                    @click="copyBiliOverlayUrl"
                  >
                    {{ t('settings.invites.copy') }}
                  </button>
                  <button
                    type="button"
                    class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-outline-variant bg-surface-container-high text-on-surface-variant hover:text-on-surface"
                    :title="t('settings.bilibiliLive.overlayRotate')"
                    :aria-label="t('settings.bilibiliLive.overlayRotate')"
                    :disabled="rotatingOverlay"
                    @click="rotateBiliOverlayToken"
                  >
                    <span class="material-symbols-outlined text-[17px]" aria-hidden="true">refresh</span>
                  </button>
                </div>
              </div>
            </div>
          </section>

          <section v-else-if="activeSection === 'rooms'" key="rooms" class="settings-section">
            <h3 class="settings-section__title">{{ t('settings.sectionNames.rooms') }}</h3>
            <AdminRoomsPanel @close="$emit('close')" />
          </section>

          <section v-else :key="activeSection" class="settings-section">
            <AdminSettingsPanel :section="activeSection" />
          </section>
          </Transition>
        </main>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useQuery } from '@tanstack/vue-query';
import { musicApi } from '../api/music';
import { buildOverlayUrl, roomApi } from '../api/rooms';
import { queryKeys } from '../domains/queryKeys';
import PersonalInfoPanel from './PersonalInfoPanel.vue';

const AdminSettingsPanel = defineAsyncComponent(() => import('./AdminSettingsPanel.vue'));
const AdminRoomsPanel = defineAsyncComponent(() => import('./AdminRoomsPanel.vue'));
import { useUiStore } from '../stores/ui';
import { useUserStore } from '../stores/user';
import { useRoomStore } from '../stores/room';
import { useRoomPresenceStore } from '../domains/realtime/roomPresenceStore';
import { extractErrorMessage } from '../utils/errors';
import { MAX_PLATFORM_VOLUME_OFFSET_DB, MIN_PLATFORM_VOLUME_OFFSET_DB } from '../utils/playbackVolume';

defineProps({
  mobile: {
    type: Boolean,
    default: false
  }
});

defineEmits(['close']);

const { t } = useI18n();
const ui = useUiStore();
const user = useUserStore();
const room = useRoomStore();
const presence = useRoomPresenceStore();
const activeSection = ref('account');
const builtinVolumePlatforms = ['netease', 'soundcloud', 'bilibili', 'youtube', 'qq', 'local', 'navidrome']
  .map(id => ({ id, label: id }));
const platformsQuery = useQuery({
  queryKey: computed(() => queryKeys.platforms.byRoom(room.currentRoomId)),
  queryFn: ({ queryKey: [, roomId], signal }) => musicApi.getPlatforms(roomId, signal),
  enabled: computed(() => activeSection.value === 'general')
});
const volumePlatforms = computed(() => [
  ...builtinVolumePlatforms,
  ...(platformsQuery.data.value ?? []).filter(platform => platform.subsonic && !builtinVolumePlatforms.some(({ id }) => id === platform.id))
]);
const savingRoom = ref(false);
const roomError = ref('');
const roomForm = ref({ name: '', isPrivate: false, password: '', keepExistingPassword: true });
const currentRoomCapabilities = computed(() => user.capabilitiesForRoom(room.currentRoom.creatorPublicId));
const canManageCurrentRoom = computed(() => !room.currentRoom.system && currentRoomCapabilities.value.canManageCurrentRoom);
const canConfigureBilibiliLive = computed(() => currentRoomCapabilities.value.canManageCurrentRoom);

const biliLiveStatus = ref(null);
const biliLiveForm = ref({
  enabled: false,
  liveRoomId: '',
  defaultPlatform: 'netease',
  cooldownSeconds: 45,
});
const savingBiliLive = ref(false);
const rotatingOverlay = ref(false);
const overlayLayout = ref('rail');
const overlayTransparent = ref(true);
const biliLiveError = ref('');
const biliLiveSaved = ref('');
const biliLiveState = computed(() => biliLiveStatus.value?.state || 'disabled');
const biliOverlayUrl = computed(() => {
  const token = biliLiveStatus.value?.config?.overlayToken;
  if (!token || !room.currentRoomId) return '';
  return buildOverlayUrl(room.currentRoomId, token, overlayLayout.value, overlayTransparent.value);
});
const copyBiliOverlayUrl = async () => {
  if (!biliOverlayUrl.value) return;
  try {
    await navigator.clipboard.writeText(biliOverlayUrl.value);
    biliLiveSaved.value = t('settings.bilibiliLive.overlayCopied');
  } catch {
    biliLiveError.value = t('settings.invites.copyFailed');
  }
};
const rotateBiliOverlayToken = async () => {
  if (!canConfigureBilibiliLive.value || !room.currentRoomId) return;
  rotatingOverlay.value = true;
  biliLiveError.value = '';
  try {
    const res = await roomApi.rotateOverlayToken(room.currentRoomId);
    if (biliLiveStatus.value?.config) {
      biliLiveStatus.value = {
        ...biliLiveStatus.value,
        config: { ...biliLiveStatus.value.config, overlayToken: res.overlayToken },
      };
    }
    biliLiveSaved.value = t('settings.bilibiliLive.overlayRotated');
  } catch (error) {
    biliLiveError.value = extractErrorMessage(error, t('settings.bilibiliLive.saveFailed'));
  } finally {
    rotatingOverlay.value = false;
  }
};
const parsedBiliRoomId = computed(() => {
  const n = Number.parseInt(String(biliLiveForm.value.liveRoomId || '').trim(), 10);
  return Number.isFinite(n) && n > 0 ? n : 0;
});

const loadBilibiliLive = async () => {
  if (!canConfigureBilibiliLive.value || !room.currentRoomId) return;
  biliLiveError.value = '';
  try {
    const status = await roomApi.getBilibiliLive(room.currentRoomId);
    biliLiveStatus.value = status;
    biliLiveForm.value = {
      enabled: Boolean(status.config?.enabled),
      liveRoomId: status.config?.liveRoomId ? String(status.config.liveRoomId) : '',
      defaultPlatform: status.config?.defaultPlatform === 'bilibili' ? 'bilibili' : 'netease',
      cooldownSeconds: Number.isFinite(status.config?.cooldownSeconds) ? status.config.cooldownSeconds : 45,
    };
  } catch {
    // Keep defaults if endpoint is unavailable in lightweight tests
  }
};

const saveBilibiliLive = async () => {
  if (!canConfigureBilibiliLive.value || !room.currentRoomId) return;
  biliLiveError.value = '';
  biliLiveSaved.value = '';
  savingBiliLive.value = true;
  try {
    const cooldown = Math.max(0, Math.min(300, Number(biliLiveForm.value.cooldownSeconds) || 0));
    const status = await roomApi.updateBilibiliLive(room.currentRoomId, {
      enabled: Boolean(biliLiveForm.value.enabled),
      liveRoomId: parsedBiliRoomId.value,
      defaultPlatform: biliLiveForm.value.defaultPlatform === 'bilibili' ? 'bilibili' : 'netease',
      cooldownSeconds: cooldown,
    });
    biliLiveStatus.value = status;
    biliLiveForm.value.cooldownSeconds = status.config.cooldownSeconds;
    biliLiveSaved.value = t('settings.bilibiliLive.saved');
  } catch (error) {
    biliLiveError.value = extractErrorMessage(error, t('settings.bilibiliLive.saveFailed'));
  } finally {
    savingBiliLive.value = false;
  }
};

watch([activeSection, () => room.currentRoomId], ([section]) => {
  if (section === 'room') {
    biliLiveSaved.value = '';
    void loadBilibiliLive();
  }
}, { immediate: true });

const sections = computed(() => {
  const baseSections = [
    { id: 'account', icon: 'account_circle', label: t('settings.account.title') },
    { id: 'general', icon: 'tune', label: t('settings.general') },
    { id: 'members', icon: 'group', label: t('settings.onlineMembers') }
  ];
  const result = [...baseSections];
  if (canManageCurrentRoom.value || canConfigureBilibiliLive.value) {
    result.push({ id: 'room', icon: 'meeting_room', label: t('settings.currentRoom') });
  }
  if (user.capabilities.canManageSite) result.push(
    { id: 'rooms', icon: 'view_list', label: t('settings.sectionNames.rooms') },
    { id: 'library', icon: 'library_music', label: t('settings.admin.localLibrary') },
    { id: 'sources', icon: 'dns', label: t('settings.admin.sourceManager') },
    { id: 'admin', icon: 'admin_panel_settings', label: t('settings.admin.title') }
  );
  return result;
});

watch(() => room.currentRoom, (current) => {
  roomForm.value = {
    name: current.name || '',
    isPrivate: Boolean(current.privateRoom),
    password: '',
    keepExistingPassword: Boolean(current.privateRoom)
  };
}, { immediate: true });

const saveRoom = async () => {
  if (!canManageCurrentRoom.value) return;
  roomError.value = '';
  savingRoom.value = true;
  try {
    await room.updateRoom(room.currentRoomId, {
      name: roomForm.value.name.trim(),
      isPrivate: roomForm.value.isPrivate,
      password: roomForm.value.password || undefined,
      keepExistingPassword: roomForm.value.keepExistingPassword
    });
  } catch (error) {
    roomError.value = extractErrorMessage(error, t('settings.roomSaveFailed'));
  } finally {
    savingRoom.value = false;
  }
};

const displayMembers = computed(() => presence.users);

const getInitials = (name = '') => {
  const normalized = String(name).trim();
  if (!normalized) return '?';
  const parts = normalized.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
  return normalized.slice(0, 2).toUpperCase();
};
</script>

<style scoped>
.settings-center {
  position: fixed;
  inset: 0;
  z-index: var(--z-modal);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px;
  background: var(--overlay-backdrop);
  backdrop-filter: blur(14px);
}

.settings-center__shell {
  display: flex;
  width: min(1040px, 100%);
  height: min(760px, calc(var(--app-height) - 64px));
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--m3-outline-variant);
  border-radius: 28px;
  background: var(--m3-surface-container-low);
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.42);
}

.settings-center__shell--mobile {
  width: 100%;
  height: 100%;
  border: 0;
  border-radius: 0;
}

.settings-center__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 24px;
  border-bottom: 1px solid var(--m3-outline-variant);
}

.settings-center__eyebrow {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--m3-on-surface-variant);
}

.settings-center__title {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: -0.015em;
  color: var(--m3-on-surface);
}

.settings-center__close {
  display: grid;
  width: 36px;
  height: 36px;
  place-items: center;
  border-radius: 9999px;
  color: var(--m3-on-surface-variant);
  transition: background 160ms var(--motion-ease-out), color 160ms var(--motion-ease-out), box-shadow 160ms var(--motion-ease-out);
}

.settings-center__close:hover {
  background: var(--m3-state-hover);
  color: var(--m3-on-surface);
}

.settings-center__close:focus-visible,
.settings-center__nav-item:focus-visible,
.settings-row:focus-visible,
.settings-segment button:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--focus-ring);
}

.settings-center__body {
  display: grid;
  min-height: 0;
  flex: 1;
  grid-template-columns: 220px 1fr;
}

.settings-center__nav {
  min-height: 0;
  overflow-y: auto;
  border-right: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-lowest);
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.settings-center__nav-item {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  border-radius: 9999px;
  padding: 10px 14px;
  text-align: left;
  font-size: 13px;
  font-weight: 600;
  color: var(--m3-on-surface-variant);
  transition: background 160ms var(--motion-ease-out), color 160ms var(--motion-ease-out), box-shadow 160ms var(--motion-ease-out);
}

.settings-center__nav-item:hover {
  background: var(--m3-state-hover);
  color: var(--m3-on-surface);
}

.settings-center__nav-item--active {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.settings-center__nav-item--active:hover {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.settings-center__content {
  min-height: 0;
  overflow-y: auto;
  padding: 22px 24px;
}

.settings-section {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.settings-section__title {
  font-size: 16px;
  font-weight: 700;
  color: var(--m3-on-surface);
}

.settings-input {
  width: 100%;
  border: 1px solid var(--m3-outline-variant);
  border-radius: 12px;
  background: var(--m3-surface-container-high);
  padding: 10px 14px;
  color: var(--m3-on-surface);
  outline: none;
}

.settings-input:focus {
  border-color: var(--accent);
}

.settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.settings-row,
.settings-control-block,
.settings-member {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  background: var(--m3-surface-container);
}

.settings-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 16px;
  color: var(--m3-on-surface-variant);
  transition: background 160ms var(--motion-ease-out), color 160ms var(--motion-ease-out), box-shadow 160ms var(--motion-ease-out);
}

.settings-row:hover {
  background: var(--m3-surface-container-high);
}

.settings-row strong,
.settings-control-block strong {
  color: var(--m3-on-surface);
}

.settings-checkbox,
.settings-range {
  accent-color: var(--accent);
}

.settings-control-block {
  padding: 14px 16px;
}

.settings-control-block__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
  font-size: 13px;
  font-weight: 500;
  color: var(--m3-on-surface-variant);
}

.settings-range {
  width: 100%;
}

.settings-segment {
  display: flex;
  border-radius: 9999px;
  border: 1px solid var(--m3-outline-variant);
  background: var(--m3-surface-container-low);
  overflow: hidden;
}

.settings-segment button {
  flex: 1;
  border-radius: 0;
  border-right: 1px solid var(--m3-outline-variant);
  padding: 8px 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--m3-on-surface-variant);
  background: transparent;
  transition: background 160ms var(--motion-ease-out), color 160ms var(--motion-ease-out), box-shadow 160ms var(--motion-ease-out);
}

.settings-segment button:last-child {
  border-right: 0;
}

.settings-segment button:hover:not(.active) {
  background: var(--m3-state-hover);
  color: var(--m3-on-surface);
}

.settings-segment button.active {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.settings-fade-enter-active {
  transition: opacity var(--motion-enter) var(--motion-ease-standard),
    transform var(--motion-enter) var(--motion-ease-standard);
}

.settings-fade-leave-active {
  transition: opacity 110ms var(--motion-ease-in);
}

.settings-fade-enter-from {
  opacity: 0;
  transform: translateY(4px);
}

.settings-fade-leave-to {
  opacity: 0;
}

.settings-members {
  display: grid;
  gap: 10px;
}

.settings-member {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
}

.settings-member__avatar {
  display: grid;
  width: 36px;
  height: 36px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--text-primary);
  font-size: 12px;
  font-weight: 600;
}

.settings-member small {
  color: var(--text-tertiary);
}

@media (max-width: 720px) {
  .settings-center {
    padding: 0;
  }

  .settings-center__body {
    grid-template-columns: 1fr;
    grid-template-rows: auto minmax(0, 1fr);
  }

  .settings-center__nav {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 6px;
    overflow-x: auto;
    padding: 10px 12px;
    border-right: 0;
    border-bottom: 1px solid var(--m3-outline-variant);
    scrollbar-width: none;
  }

  .settings-center__nav::-webkit-scrollbar {
    display: none;
  }

  .settings-center__close {
    width: 44px;
    height: 44px;
  }

  .settings-center__nav-item {
    flex: 0 0 auto;
    width: auto;
    min-width: auto;
    min-height: 44px;
    flex-direction: row;
    justify-content: center;
    gap: 6px;
    padding: 0 14px;
    text-align: center;
    font-size: 13px;
    line-height: 1.2;
    white-space: nowrap;
  }

  .settings-grid {
    grid-template-columns: 1fr;
  }
}
</style>
