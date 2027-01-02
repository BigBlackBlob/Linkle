<template>
  <section class="flex flex-col h-full bg-transparent relative overflow-hidden">
    <!-- Header Section -->
    <header class="z-20 bg-transparent border-b border-outline-variant pt-md px-md pb-3 flex flex-col gap-3 flex-shrink-0 safe-area-top">
      <div class="flex items-baseline justify-between gap-2">
        <h1 class="font-title text-title text-on-surface">{{ t('chat.title') }}</h1>
        <span v-if="filteredMessages.length > 0" class="text-xs font-medium text-on-surface-variant tabular-nums">
          {{ filteredMessages.length }} {{ t('chat.messages', filteredMessages.length) }}
        </span>
      </div>

      <!-- Standard M3 Segmented Tabs -->
      <div class="mobile-segment">
        <button
          v-for="tab in ['CHAT', 'SYSTEM']"
          :key="tab"
          type="button"
          @click="activeTab = tab"
          class="mobile-segment__option font-compact text-xs font-semibold transition-all"
          :class="{ 'mobile-segment__option--active': activeTab === tab }"
        >
          {{ tab === 'CHAT' ? t('chat.tabChat') : t('chat.tabSystem') }}
        </button>
      </div>
    </header>

    <!-- Chat List Area -->
    <div ref="listRef" class="flex-1 overflow-y-auto px-md py-4 flex flex-col gap-4" @scroll="handleScroll">
      <div v-if="chat.isLoadingMore" class="flex justify-center py-2 text-primary">
        <span class="material-symbols-outlined animate-spin">refresh</span>
      </div>

      <div v-if="processedMessages.length === 0" class="mobile-content-state">
        <span class="material-symbols-outlined mobile-content-state__icon">chat_bubble</span>
        <p class="font-compact text-compact">{{ t('chat.empty') }}</p>
      </div>

      <div
        v-for="item in processedMessages"
        :key="item.msg.id"
        class="flex flex-col"
        :class="[
          isSelf(item.msg) ? 'items-end' : 'items-start',
          item.msg.type !== 'CHAT' ? 'items-center' : ''
        ]"
      >
        <div v-if="item.showTime" class="self-center my-2.5 text-[11px] font-mono text-on-surface-variant/75">
          {{ formatTime(item.msg.timestamp) }}
        </div>

        <template v-if="item.msg.type === 'CHAT'">
          <div v-if="!isSelf(item.msg)" class="mb-1 ml-2 text-xs font-medium text-on-surface-variant">
            {{ user.resolveName(item.msg.userId, item.msg.userName) }}
          </div>
          <div 
            class="max-w-[85%] px-4 py-2.5 rounded-2xl text-sm leading-relaxed break-words shadow-sm"
            :class="isSelf(item.msg) ? 'bg-primary-container text-on-primary-container rounded-tr-md' : 'bg-surface-container-high text-on-surface border border-outline-variant rounded-tl-md'"
          >
            {{ item.msg.content }}
          </div>
        </template>
        
        <div v-else class="max-w-[90%] px-4 py-1.5 rounded-full bg-surface-raised border border-border-default text-[11px] text-text-secondary text-center">
          {{ item.msg.content }}
        </div>
      </div>
    </div>

    <!-- Input Section -->
    <footer class="shrink-0 p-3 bg-surface-container border-t border-outline-variant">
      <form v-if="activeTab === 'CHAT'" class="flex items-center gap-2.5" @submit.prevent="send">
        <div class="flex-1 min-w-0 flex items-center bg-surface-container-high h-[44px] rounded-full px-4 border border-outline-variant focus-within:border-primary transition-colors group">
          <input 
            v-model="input"
            class="flex-1 bg-transparent border-none outline-none min-w-0 text-[16px] font-body text-on-surface placeholder:text-on-surface-variant w-full"
            :placeholder="t('chat.placeholder')" 
            type="text"
            autocomplete="off"
            enterkeyhint="send"
          />
        </div>
        <button
          type="submit"
          :disabled="!input.trim()"
          :aria-label="t('chat.send')"
          :title="t('chat.send')"
          class="w-[44px] h-[44px] flex items-center justify-center rounded-full bg-primary text-on-primary hover:brightness-105 active:scale-95 transition-all disabled:bg-surface-container-highest disabled:text-on-surface-variant disabled:opacity-75 disabled:scale-100"
        >
          <span class="material-symbols-outlined text-[20px]" aria-hidden="true">send</span>
        </button>
      </form>
      <div v-else class="h-[44px] flex items-center justify-center text-xs font-medium text-on-surface-variant">
        {{ t('chat.readOnly') }}
      </div>
    </footer>
  </section>
</template>

<script setup>
import { nextTick, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useChatViewModel } from '../../composables/useChatViewModel';

const { t } = useI18n();
const input = ref('');
const listRef = ref(null);
const activeTab = ref('CHAT');

const {
  chat,
  user,
  filteredMessages,
  processedMessages,
  isSelf,
  formatTime,
  markAsRead,
  sendMessage,
  scrollToBottom
} = useChatViewModel(activeTab);

const send = () => {
  if (!sendMessage(input.value)) return;
  input.value = '';
  scrollToBottom(listRef, true);
};

const handleScroll = (event) => {
  const el = event.target;
  if (el.scrollTop >= 20 || !chat.hasMore || chat.isLoadingMore) return;
  const oldHeight = el.scrollHeight;
  chat.loadMoreHistory();
  const unwatch = watch(() => chat.messages.length, async () => {
    await nextTick();
    const newHeight = el.scrollHeight;
    el.scrollTop = newHeight - oldHeight;
    unwatch();
  });
};

watch([() => processedMessages.value.length, activeTab], () => {
  markAsRead();
  scrollToBottom(listRef, true);
}, { immediate: true });
</script>

<style scoped>
.safe-area-top {
  padding-top: calc(env(safe-area-inset-top) + 16px);
}
</style>
