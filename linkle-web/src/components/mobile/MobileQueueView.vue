<template>
  <section class="flex flex-col h-full bg-transparent relative overflow-hidden">
    <!-- Header / Tab View -->
    <header class="w-full z-40 bg-transparent border-b border-border-default pt-md px-md flex-shrink-0 safe-area-top">
      <div class="flex justify-between items-center mb-md">
        <h1 class="font-title text-title text-text-primary">{{ roomStore.currentRoom?.name || t('app.lounge') }}</h1>
        <div class="flex items-center gap-1">
          <button
            v-if="activeView === 'queue' && player.queue.length > 0 && user.hasDisplayName"
            type="button"
            :aria-label="selectionMode ? t('common.cancel') : t('queue.selectTracks')"
            :title="selectionMode ? t('common.cancel') : t('queue.selectTracks')"
            :disabled="!commands.canOperate"
            @click="toggleSelectionMode"
            class="w-[44px] h-[44px] flex items-center justify-center rounded-full hover:bg-surface-raised transition-colors"
          >
            <span class="material-symbols-outlined text-text-secondary" aria-hidden="true">{{ selectionMode ? 'close' : 'checklist' }}</span>
          </button>
          <button
            v-if="activeView === 'liked'"
            type="button"
            :aria-label="t('queue.exportLiked')"
            :title="t('queue.exportLiked')"
            @click="exportLikedSongs"
            :disabled="liked.likedSongs.length === 0"
            class="w-[44px] h-[44px] flex items-center justify-center rounded-full hover:bg-surface-raised transition-colors disabled:opacity-30"
          >
            <span class="material-symbols-outlined text-text-secondary" aria-hidden="true">download</span>
          </button>
          <button
            type="button"
            class="w-[44px] h-[44px] flex items-center justify-center rounded-full hover:bg-surface-raised transition-colors"
            :aria-label="t('nav.search')"
            :title="t('nav.search')"
            @click="ui.setMobileActiveTab('search')"
          >
            <span class="material-symbols-outlined text-text-secondary" aria-hidden="true">search</span>
          </button>
        </div>
      </div>
      <!-- Segmented Control -->
      <div v-if="!user.isGuest" class="mobile-segment mb-md">
        <button
          type="button"
          @click="activeView = 'queue'"
          class="mobile-segment__option font-compact text-xs font-semibold transition-all"
          :class="{ 'mobile-segment__option--active': activeView === 'queue' }"
        >
          {{ t('nav.queue') }}
        </button>
        <button
          type="button"
          @click="activeView = 'liked'"
          class="mobile-segment__option font-compact text-xs font-semibold transition-all"
          :class="{ 'mobile-segment__option--active': activeView === 'liked' }"
        >
          {{ t('queue.liked') }}
        </button>
      </div>
    </header>

    <!-- Main Content Area -->
    <main ref="queueScrollerRef" class="flex-1 min-h-0 overflow-y-auto px-md py-4 flex flex-col" @scroll.passive="onScroll">
      <template v-if="activeView === 'queue'">
        <div v-if="player.queue.length === 0" class="mobile-content-state">
          <span class="material-symbols-outlined mobile-content-state__icon">queue_music</span>
          <p class="font-compact text-compact">{{ t('queue.empty') }}</p>
        </div>

        <div v-else ref="queueListRef" class="flex flex-col shrink-0" :style="{ paddingBottom: `${bottomPadding}px` }">
          <div
            v-for="(item, index) in renderedQueue"
            :key="item.queueId"
            :data-queue-id="item.queueId"
            :style="index === QUEUE_INTERACTIVE_LIMIT ? { marginTop: `${topPadding}px` } : undefined"
            class="relative flex items-center h-[72px] px-sm rounded-xl"
            :class="{ 'bg-accent-subtle': isSelected(item.queueId), 'ring-1 ring-inset ring-primary': player.nowPlaying?.queueId === item.queueId }"
          >
            <div class="relative w-[44px] h-[44px] rounded-md overflow-hidden flex-shrink-0 mr-sm">
              <CoverImage :src="item.music?.coverUrl" class="w-full h-full object-cover" />
              <div v-if="selectionMode" class="absolute inset-0 bg-black/40 flex items-center justify-center">
                <div class="w-5 h-5 rounded-full border border-white flex items-center justify-center" :class="{ 'bg-primary border-primary': isSelected(item.queueId) }">
                  <Check v-if="isSelected(item.queueId)" :size="12" :stroke-width="2.25" class="text-on-primary" aria-hidden="true" />
                </div>
              </div>
            </div>
            <div class="flex-1 min-w-0">
              <div class="flex min-w-0 items-center gap-1.5">
                <p class="font-compact text-compact truncate font-semibold" :class="isSelected(item.queueId) ? 'text-primary' : 'text-text-primary'">
                  {{ item.music?.name }}
                </p>
                <VideoIntentBadge v-if="item.music?.preferredStream === 'video'" />
              </div>
              <p class="font-caption text-caption truncate" :class="isSelected(item.queueId) ? 'text-primary opacity-80' : 'text-text-secondary'">
                {{ formatArtists(item.music?.artists) }}
              </p>
            </div>
            <button
              v-if="selectionMode"
              type="button"
              class="absolute inset-0 rounded-xl"
              :aria-label="item.music?.name"
              :aria-pressed="isSelected(item.queueId)"
              @click="toggleSelected(item.queueId)"
            />
            <button
              v-else-if="item.queueId"
              type="button"
              :disabled="!commands.canOperate"
              :aria-label="t('queue.playNext')"
              :title="t('queue.playNext')"
              class="w-11 h-11 shrink-0 flex items-center justify-center text-on-surface-variant disabled:opacity-30"
              @click.stop="commands.topSong(item.queueId)"
            >
              <ChevronsUp :size="18" :stroke-width="1.75" aria-hidden="true" />
            </button>
            <span
              v-if="canDrag && index < QUEUE_INTERACTIVE_LIMIT"
              class="queue-drag-handle relative w-11 h-11 shrink-0 flex items-center justify-center touch-none select-none text-on-surface-variant"
            >
              <GripVertical :size="18" :stroke-width="1.75" aria-hidden="true" />
            </span>
          </div>
        </div>
      </template>

      <template v-else>
        <div v-if="liked.likedSongs.length === 0" class="mobile-content-state">
          <span class="material-symbols-outlined mobile-content-state__icon">favorite</span>
          <p class="font-compact text-compact">{{ t('queue.noLiked') }}</p>
        </div>

        <div v-else class="flex flex-col gap-xs">
          <div
            v-for="song in liked.likedSongs"
            :key="song.key"
            class="flex items-center p-sm rounded-xl hover:bg-surface-raised transition-colors group cursor-pointer"
          >
            <div class="relative w-[44px] h-[44px] rounded-md overflow-hidden flex-shrink-0 mr-sm">
              <CoverImage :src="song.coverUrl" class="w-full h-full object-cover" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="font-compact text-compact text-text-primary truncate font-semibold">{{ song.name }}</p>
              <p class="font-caption text-caption text-text-secondary truncate">{{ formatArtists(song.artists) }}</p>
            </div>
            <button
              type="button"
              @click="liked.removeAndSync(song.key)"
              class="w-11 h-11 flex items-center justify-center rounded-full hover:bg-[var(--error-soft-bg)] transition-colors text-on-surface-variant hover:text-error"
              :aria-label="t('queue.remove')"
              :title="t('queue.remove')"
            >
              <span class="material-symbols-outlined text-[20px]" aria-hidden="true">delete</span>
            </button>
          </div>
        </div>
      </template>
    </main>

    <!-- Action Bar for Selection Mode -->
    <Transition name="action-bar">
      <div v-if="selectionMode" class="shrink-0 mx-md mb-sm z-40 bg-surface-panel border border-border-default rounded-2xl p-md shadow-2xl backdrop-blur-xl">
        <div v-if="pendingDelete" class="flex flex-col gap-3">
          <p class="text-sm font-bold text-error text-center">{{ t('queue.deleteConfirm', { count: selectedCount }) }}</p>
          <div class="grid grid-cols-2 gap-2">
            <button @click="confirmDeleteSelected" class="py-sm rounded-lg bg-error text-white font-bold text-sm">{{ t('queue.remove') }}</button>
            <button @click="pendingDelete = false" class="py-sm rounded-lg bg-surface-raised text-text-primary font-bold text-sm">{{ t('queue.cancel') }}</button>
          </div>
        </div>
        <div v-else class="flex items-center justify-between">
          <div class="flex flex-col">
            <span class="text-xs font-bold text-primary">{{ selectedCount }} {{ t('queue.selected') }}</span>
            <button @click="selectAll" class="text-[10px] text-text-secondary uppercase tracking-widest text-left">{{ t('queue.all') }}</button>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              :aria-label="t('queue.top')"
              :title="t('queue.top')"
              @click="topSelected"
              :disabled="!hasSelection"
              class="w-11 h-11 flex items-center justify-center rounded-full bg-surface-raised text-primary disabled:opacity-30"
            >
              <ChevronsUp :size="18" :stroke-width="1.75" aria-hidden="true" />
            </button>
            <button
              type="button"
              :aria-label="t('queue.remove')"
              :title="t('queue.remove')"
              @click="requestDeleteSelected"
              :disabled="!hasSelection"
              class="w-11 h-11 flex items-center justify-center rounded-full bg-surface-raised text-error disabled:opacity-30"
            >
              <Trash2 :size="18" :stroke-width="1.75" aria-hidden="true" />
            </button>
            <button
              type="button"
              :aria-label="t('common.cancel')"
              :title="t('common.cancel')"
              @click="cancelSelection"
              class="w-11 h-11 flex items-center justify-center rounded-full bg-primary text-on-primary"
            >
              <span class="material-symbols-outlined" aria-hidden="true">close</span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </section>
</template>

<script setup>
import { computed, ref, onMounted, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { Check, ChevronsUp, GripVertical, Trash2 } from 'lucide-vue-next';
import Sortable from 'sortablejs';
import { useRoomRuntimeStore } from '../../domains/realtime/roomRuntimeStore';
import { useRoomCommandStore } from '../../domains/realtime/roomCommandStore';
import { useLikedSongsStore } from '../../domains/playback/likedSongs';
import { useUserStore } from '../../stores/user';
import { useRoomStore } from '../../stores/room';
import { useUiStore } from '../../stores/ui';
import { createLikedSongsFilename, createLikedSongsText } from '../../utils/likedSongs';
import { buildQueueReorderPayload, buildQueueReorderPayloadFromDom, isQueueReorderSourceCurrent, restoreDraggedNode } from '../../utils/queueReorder';
import VideoIntentBadge from '../ui/VideoIntentBadge.vue';
import { useQueueSelection } from '../../composables/useQueueSelection';
import { QUEUE_INTERACTIVE_LIMIT, useVirtualQueue } from '../../composables/useVirtualQueue';
import CoverImage from '../CoverImage.vue';

const { t } = useI18n();
const player = useRoomRuntimeStore();
const commands = useRoomCommandStore();
const liked = useLikedSongsStore();
const user = useUserStore();
const roomStore = useRoomStore();
const ui = useUiStore();
const activeView = ref('queue');
watch(() => user.isGuest, guest => { if (guest) activeView.value = 'queue'; });
const queue = computed(() => player.queue);
const pendingDelete = ref(false);
const queueListRef = ref(null);
const queueScrollerRef = ref(null);
const { virtualized, interactiveQueue, visibleQueue, topPadding, bottomPadding, onScroll, observeScroller } = useVirtualQueue(queue);
const renderedQueue = computed(() => virtualized.value ? [...interactiveQueue.value, ...visibleQueue.value] : interactiveQueue.value);

const {
  selectionMode,
  selectedCount,
  selectedIds,
  hasSelection,
  exitSelectionMode,
  toggleSelectionMode,
  toggleSelected,
  isSelected,
  selectAll
} = useQueueSelection(queue);

onMounted(() => observeScroller(queueScrollerRef.value));

const canDrag = computed(() => selectionMode.value && !pendingDelete.value && commands.canOperate);
watch([queueListRef, canDrag], ([list, enabled], _, onCleanup) => {
  if (!list || !enabled) return;
  let dragAnchor = null;
  const sortable = new Sortable(list, {
    animation: 150,
    ghostClass: 'opacity-40',
    handle: '.queue-drag-handle',
    // onChoose runs before Sortable inserts its hidden clone next to the item.
    onChoose: (evt) => { dragAnchor = evt.item.nextSibling; },
    onMove: (evt) => [...list.children].indexOf(evt.related) < QUEUE_INTERACTIVE_LIMIT,
    onEnd: (evt) => {
      const payload = buildQueueReorderPayloadFromDom(evt)
        || (isQueueReorderSourceCurrent(queue.value, evt)
          ? buildQueueReorderPayload(queue.value, evt.oldIndex, evt.newIndex)
          : null);
      restoreDraggedNode(evt, dragAnchor);
      dragAnchor = null;
      if (payload && payload.oldIndex < QUEUE_INTERACTIVE_LIMIT && payload.newIndex < QUEUE_INTERACTIVE_LIMIT) commands.reorderQueue(payload.oldIndex, payload.newIndex, payload.queueId, payload.targetQueueId, payload.position);
      else if (evt.oldIndex !== evt.newIndex) commands.requestResync('queue-reorder-stale-dom', true);
    }
  });
  onCleanup(() => sortable.destroy());
}, { flush: 'post' });

const formatArtists = (artists) => Array.isArray(artists) && artists.length ? artists.join(' / ') : t('common.unknownArtist');

const exportLikedSongs = () => {
  if (!liked.likedSongs.length) return;
  const blob = new Blob([createLikedSongsText(liked.likedSongs)], { type: 'text/plain;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = createLikedSongsFilename();
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
};

const cancelSelection = () => {
  pendingDelete.value = false;
  exitSelectionMode();
};

const topSelected = () => {
  if (!hasSelection.value) return;
  const ids = selectedIds.value;
  commands.topSongs(ids);
  cancelSelection();
};

const requestDeleteSelected = () => {
  if (!hasSelection.value) return;
  pendingDelete.value = true;
};

const confirmDeleteSelected = () => {
  if (!hasSelection.value) return;
  const ids = selectedIds.value;
  commands.removeSongs(ids);
  cancelSelection();
};

watch([activeView, () => user.hasDisplayName, () => commands.canOperate, () => queue.value.length > 0], cancelSelection);
watch([selectionMode, selectedIds], () => { pendingDelete.value = false; });
</script>

<style scoped>
.safe-area-top {
  padding-top: calc(env(safe-area-inset-top) + 16px);
}
.action-bar-enter-active,
.action-bar-leave-active {
  transition: transform 300ms cubic-bezier(0.16, 1, 0.3, 1), opacity 200ms ease;
}
.action-bar-enter-from,
.action-bar-leave-to {
  opacity: 0;
  transform: translateY(20px) scale(0.95);
}
</style>
