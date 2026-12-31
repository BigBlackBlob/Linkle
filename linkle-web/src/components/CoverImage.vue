<template>
  <div class="flex items-center justify-center overflow-hidden bg-[var(--surface-3)]">
    <img
        v-if="!hasError && normalizedSrc"
        :src="normalizedSrc"
        :alt="alt"
        :loading="loading"
        :decoding="decoding"
        referrerpolicy="no-referrer"
        class="h-full w-full object-cover transition-opacity duration-300"
        @error="hasError = true"
    />

    <div v-else class="cover-fallback flex h-full w-full items-center justify-center text-on-surface-variant">
      <div class="cover-fallback__disc flex h-1/2 w-1/2 max-h-20 max-w-20 min-h-6 min-w-6 items-center justify-center rounded-full bg-secondary-container/75 text-on-secondary-container">
        <Music class="h-1/2 w-1/2" :stroke-width="1.8" aria-hidden="true" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { Music } from 'lucide-vue-next';
import { withNavidromeResourceToken } from '../utils/audioUrl';

const props = defineProps({
  src: {
    type: String,
    default: ''
  },
  alt: {
    type: String,
    default: ''
  },
  loading: {
    type: String,
    default: 'lazy'
  },
  decoding: {
    type: String,
    default: 'async'
  }
});
const hasError = ref(false);

const normalizedSrc = computed(() => {
  if (typeof props.src !== 'string') return '';

  const trimmed = props.src.trim();
  if (!trimmed) return '';
  const withToken = withNavidromeResourceToken(trimmed);
  if (withToken !== trimmed) return withToken;
  if (trimmed.startsWith('//')) return `https:${trimmed}`;
  if (trimmed.startsWith('/') || trimmed.startsWith('data:') || trimmed.startsWith('blob:')) return trimmed;
  if (trimmed.startsWith('http://')) return trimmed.replace('http://', 'https://');

  return /^https?:\/\//.test(trimmed) ? trimmed : '';
});

watch(() => props.src, () => hasError.value = false);
</script>

<style scoped>
.cover-fallback {
  background: radial-gradient(circle at 32% 28%, var(--m3-surface-container-highest), var(--m3-surface-container));
}
</style>

