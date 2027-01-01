<template>
  <section class="flex flex-col h-full bg-transparent relative overflow-hidden">
    <header class="z-20 bg-transparent border-b border-outline-variant pt-md px-md pb-3 flex flex-col gap-2.5 flex-shrink-0 safe-area-top">
      <div class="flex items-baseline justify-between gap-3">
        <h1 class="font-title text-title text-on-surface truncate">
          {{ t('settings.onlineMembers') }}
        </h1>
        <span
          data-testid="mobile-members-count"
          class="flex-shrink-0 text-xs font-medium text-on-surface-variant tabular-nums"
        >
          {{ t('userList.onlineCount', { count: presenceStore.users.length }) }}
        </span>
      </div>

      <div
        v-if="nowPlaying"
        data-testid="mobile-members-dj-spotlight"
        class="flex items-center gap-2 rounded-xl border border-outline-variant bg-surface-container-low px-3 py-2 text-xs text-on-surface-variant"
      >
        <span class="material-symbols-outlined shrink-0 text-[16px] text-primary" aria-hidden="true">music_note</span>
        <span class="truncate font-semibold text-on-surface">{{ nowPlaying.music?.name }}</span>
        <span class="shrink-0 opacity-60" aria-hidden="true">·</span>
        <span class="shrink-0 truncate">{{ djName }}</span>
      </div>
    </header>

    <main class="flex-1 overflow-y-auto px-md py-3 pb-6">
      <UserList grouped hide-header />
    </main>
  </section>
</template>

<script setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoomPresenceStore } from '../../domains/realtime/roomPresenceStore';
import { useRoomRuntimeStore } from '../../domains/realtime/roomRuntimeStore';
import UserList from '../UserList.vue';

const { t } = useI18n();
const presenceStore = useRoomPresenceStore();
const runtimeStore = useRoomRuntimeStore();

const nowPlaying = computed(() => runtimeStore.nowPlaying);
const djName = computed(() => {
  const current = nowPlaying.value;
  if (!current) return '';
  if (current.enqueuedBy) return current.enqueuedBy;
  const matched = presenceStore.users.find(u => u.publicId === current.enqueuedById);
  return matched?.name || t('userList.dj');
});
</script>

<style scoped>
.safe-area-top {
  padding-top: calc(env(safe-area-inset-top) + 16px);
}
</style>
