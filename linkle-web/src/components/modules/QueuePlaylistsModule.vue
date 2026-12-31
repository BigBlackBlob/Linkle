<template>
  <section class="qp-module" :aria-label="t('queue.title')">
    <!-- Standard M3 Segmented Button Header -->
    <header class="qp-header">
      <nav class="qp-seg" role="tablist" :aria-label="t('queue.title')">
        <button
          type="button"
          role="tab"
          class="qp-seg-btn"
          :class="{ 'is-active': activeTab === 'queue' }"
          :aria-selected="activeTab === 'queue'"
          @click="setActiveTab('queue')"
        >
          <span class="truncate">{{ t('queue.upNext') }}</span>
          <span class="qp-count">{{ formatCount(queue.length) }}</span>
        </button>

        <button
          type="button"
          role="tab"
          class="qp-seg-btn"
          :class="{ 'is-active': activeTab === 'playlists' }"
          :aria-selected="activeTab === 'playlists'"
          @click="setActiveTab('playlists')"
        >
          <span class="truncate">{{ t('layout.modules.playlists') }}</span>
          <span class="qp-count">{{ formatCount(playlistTabCount) }}</span>
        </button>

        <button
          v-if="includeChat"
          type="button"
          role="tab"
          class="qp-seg-btn"
          :class="{ 'is-active': activeTab === 'chat' }"
          :aria-selected="activeTab === 'chat'"
          @click="setActiveTab('chat')"
        >
          <span class="truncate">{{ t('chat.title') }}</span>
          <span v-if="chatStore.unreadCount > 0 && activeTab !== 'chat'" class="qp-count qp-count--unread">{{ formatCount(chatStore.unreadCount) }}</span>
        </button>
      </nav>
    </header>

    <p v-if="errorMessage || playlistStore.error" class="qp-error-bar" role="alert">
      {{ errorMessage || playlistStore.error }}
    </p>

    <Transition name="qp-tab-fade" mode="out-in">
      <QueueTabPane
        v-if="activeTab === 'queue'"
        ref="queuePaneRef"
        key="queue"
        @update:selection-mode="queueSelectionMode = $event"
      />
      <PlaylistsTabPane
        v-else-if="activeTab === 'playlists'"
        ref="playlistsPaneRef"
        key="playlists"
        v-model:scope="scope"
        @update:busy="playlistsBusy = $event"
        @update:error="errorMessage = $event"
      />
      <ChatModule
        v-else
        key="chat"
        :embedded="true"
        class="flex-1 min-h-0"
      />
    </Transition>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PlaylistScope } from '../../domains/playlists/playlistService'
import { useRoomRuntimeStore } from '../../domains/realtime/roomRuntimeStore'
import { useRoomPlaylistsStore } from '../../stores/roomPlaylists'
import { useUserPlaylistsStore } from '../../stores/userPlaylists'
import { useUserStore } from '../../stores/user'
import { useChatStore } from '../../stores/chat'
import { useUiStore } from '../../stores/ui'
import QueueTabPane from './queue-playlists/QueueTabPane.vue'
import PlaylistsTabPane from './queue-playlists/PlaylistsTabPane.vue'
import ChatModule from './ChatModule.vue'
import './queue-playlists/qp-shared.css'

const props = withDefaults(defineProps<{
  includeChat?: boolean
}>(), {
  includeChat: false,
})

const runtime = useRoomRuntimeStore()
const roomPlaylists = useRoomPlaylistsStore()
const personalPlaylists = useUserPlaylistsStore()
const userStore = useUserStore()
const chatStore = useChatStore()
const uiStore = useUiStore()
const { t } = useI18n()

type TabId = 'queue' | 'playlists' | 'chat'
const localTab = ref<TabId>('queue')
const activeTab = computed<TabId>({
  get: () => (props.includeChat ? uiStore.desktopSideSheetTab : (localTab.value === 'chat' ? 'queue' : localTab.value)),
  set: (val) => {
    if (props.includeChat) {
      uiStore.setDesktopSideSheetTab(val)
    } else {
      localTab.value = val
    }
  },
})

const setActiveTab = (tab: TabId) => {
  activeTab.value = tab
}

const scope = ref<PlaylistScope['type']>('room')
const queueSelectionMode = ref(false)
const playlistsBusy = ref(false)
const errorMessage = ref('')

const queuePaneRef = ref<InstanceType<typeof QueueTabPane> | null>(null)
const playlistsPaneRef = ref<InstanceType<typeof PlaylistsTabPane> | null>(null)

const queue = computed(() => runtime.queue)
const playlistStore = computed(() => (scope.value === 'room' ? roomPlaylists : personalPlaylists))
const playlistTabCount = computed(() => {
  const roomCount = roomPlaylists.playlists.length
  const personalCount = userStore.isGuest ? 0 : personalPlaylists.playlists.length
  return roomCount + personalCount
})

watch(activeTab, () => {
  errorMessage.value = ''
})

const formatCount = (count: number) => (count > 99 ? '99+' : String(count))

onMounted(() => {
  void roomPlaylists.loadPlaylists()
  if (!userStore.isGuest && userStore.isSignedIn) {
    void personalPlaylists.loadPlaylists().catch(() => {})
  }
})
</script>

<style scoped>
.qp-module {
  container-type: inline-size;
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-height: 0;
  background: transparent;
  color: var(--m3-on-surface);
  overflow: hidden;
}

.qp-module :is(button, input, select, textarea, [tabindex]):focus-visible {
  outline: 2px solid var(--border-accent);
  outline-offset: 2px;
}

.qp-header {
  padding: 10px 10px 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border-bottom: 1px solid var(--m3-outline-variant);
  flex-shrink: 0;
}

/* Standard M3 Segmented Button */
.qp-seg {
  display: flex;
  flex: 1;
  min-width: 0;
  border: 1px solid var(--m3-outline-variant);
  border-radius: var(--radius-full);
  overflow: hidden;
  background: var(--m3-surface-container-low);
}

.qp-seg-btn {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 0 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 600;
  color: var(--m3-on-surface-variant);
  border-right: 1px solid var(--m3-outline-variant);
  white-space: nowrap;
  transition: background-color var(--motion-exit) var(--motion-ease-standard),
    color var(--motion-exit) var(--motion-ease-standard);
}

.qp-seg-btn:last-child {
  border-right: 0;
}

.qp-seg-btn:hover:not(.is-active) {
  background: var(--m3-state-hover);
  color: var(--m3-on-surface);
}

.qp-seg-btn.is-active {
  background: var(--m3-secondary-container);
  color: var(--m3-on-secondary-container);
}

.qp-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: var(--radius-full);
  font-size: 10px;
  font-weight: 700;
  background: var(--m3-state-hover);
  color: inherit;
  opacity: 0.85;
}

.qp-count--unread {
  background: var(--accent);
  color: var(--on-primary);
  opacity: 1;
}

.qp-header-actions {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
}

@container (max-width: 310px) {
  .qp-header {
    padding: 8px 8px 6px;
  }

  .qp-seg-btn {
    padding: 0 5px;
    font-size: 11px;
    gap: 3px;
  }
}
</style>
