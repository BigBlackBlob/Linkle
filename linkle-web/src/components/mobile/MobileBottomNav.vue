<template>
  <nav class="relative w-full bg-surface-container border-t border-outline-variant min-h-[72px] flex-shrink-0 flex items-stretch z-30 pb-[env(safe-area-inset-bottom)]">
    <button
      v-for="item in items"
      :key="item.key"
      type="button"
      role="tab"
      :aria-selected="active === item.key"
      :aria-label="item.ariaLabel"
      class="relative flex-1 flex flex-col items-center justify-center gap-1 py-1.5 transition-colors active:scale-95"
      :class="active === item.key ? 'text-on-surface' : 'text-on-surface-variant hover:text-on-surface'"
      @click="$emit('update:active', item.key)"
    >
      <span
        class="relative flex h-8 w-14 items-center justify-center rounded-full transition-colors"
        :class="active === item.key ? 'bg-secondary-container text-on-secondary-container' : 'bg-transparent'"
      >
        <span class="material-symbols-outlined text-[22px]" :style="active === item.key ? 'font-variation-settings: \'FILL\' 1;' : ''">
          {{ item.iconName }}
        </span>
        <span
          v-if="item.badge"
          class="absolute -top-0.5 right-0.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 text-[9px] font-bold text-on-primary ring-2 ring-surface-container z-10"
        >
          {{ item.badge }}
        </span>
      </span>
      <span
        class="text-[11px] leading-tight tracking-tight"
        :class="active === item.key ? 'font-bold text-on-surface' : 'font-medium text-on-surface-variant'"
      >
        {{ item.label }}
      </span>
    </button>
  </nav>
</template>

<script setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { useChatStore } from '../../stores/chat';
import { useRoomPresenceStore } from '../../domains/realtime/roomPresenceStore';

defineProps({
  active: {
    type: String,
    required: true
  }
});
defineEmits(['update:active']);

const { t } = useI18n();
const chat = useChatStore();
const presence = useRoomPresenceStore();
const onlineBadge = computed(() => {
  const count = presence.users.length;
  if (count <= 0) return '';
  return count > 99 ? '99+' : String(count);
});
const items = computed(() => [
  { key: 'now', label: t('nav.nowPlaying'), ariaLabel: t('nav.nowPlaying'), iconName: 'play_circle' },
  { key: 'queue', label: t('nav.queue'), ariaLabel: t('nav.queue'), iconName: 'queue_music' },
  { key: 'search', label: t('nav.search'), ariaLabel: t('nav.search'), iconName: 'search' },
  { key: 'chat', label: t('nav.chat'), ariaLabel: t('nav.chat'), iconName: 'chat', badge: chat.unreadCount > 0 ? (chat.unreadCount > 99 ? '99+' : chat.unreadCount) : '' },
  { key: 'members', label: t('nav.members'), ariaLabel: t('nav.members'), iconName: 'group', badge: onlineBadge.value }
]);
</script>

<style scoped>
/* Removed specific safe-area-bottom height as it is handled by padding and box-content */
</style>
