<template>
  <div
    class="group flex min-h-[56px] items-center gap-3 rounded-md border p-2.5 transition-colors focus-visible:ring-2 focus-visible:ring-[var(--accent-muted)]"
    :class="[
      active ? 'border-[var(--border-accent)] bg-accent-subtle' : 'border-transparent hover:bg-[var(--surface-control-hover)]',
      clickable ? 'cursor-pointer' : '',
      unplayable ? 'opacity-60' : ''
    ]"
    :role="clickable ? 'button' : undefined"
    :tabindex="clickable ? 0 : undefined"
    :aria-disabled="unplayable || undefined"
    :aria-label="clickable ? (ariaLabel || title) : undefined"
    @keydown.enter="$emit('activate', $event)"
    @keydown.space.prevent="$emit('activate', $event)"
  >
    <!-- Prefix Slot (optional) -->
    <div v-if="$slots.prefix" class="flex-shrink-0">
      <slot name="prefix" />
    </div>

    <!-- Cover -->
    <CoverImage v-if="coverUrl" :src="coverUrl" :alt="title" class="h-9 w-9 flex-shrink-0 rounded object-cover" />
    <div v-else class="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded bg-[var(--surface-control)]">
      <span class="material-symbols-outlined text-text-muted text-[20px]">music_note</span>
    </div>

    <!-- Main Content -->
    <div class="flex min-w-0 flex-1 flex-col justify-center overflow-hidden">
      <div v-if="$slots['title-badge']" class="flex min-w-0 items-center gap-1.5">
        <p class="text-text-primary font-compact truncate" :class="active ? 'text-primary' : ''">{{ title }}</p>
        <slot name="title-badge" />
      </div>
      <p v-else class="text-text-primary font-compact truncate" :class="active ? 'text-primary' : ''">{{ title }}</p>
      <p class="text-text-muted text-caption truncate">{{ artist }}</p>
    </div>

    <!-- Meta / Suffix Area -->
    <div class="relative flex min-w-[44px] flex-shrink-0 items-center justify-end gap-2">
      <!-- Show meta (e.g. duration) when resting; fade out on hover or keyboard focus-within when suffix actions appear -->
      <span
        class="pointer-events-none text-text-muted font-micro text-micro transition-opacity"
        :class="{ 'hidden md:inline md:group-hover:opacity-0 md:group-focus-within:opacity-0': $slots.suffix && !active }"
      >
        <slot name="meta" />
      </span>

      <!-- Active Equalizer icon -->
      <span v-if="active" class="material-symbols-outlined text-primary text-[20px]" aria-hidden="true">equalizer</span>

      <!-- Suffix (Actions): overlaid on the right on desktop so title keeps full width while buttons stay in Tab order and hit-testable on hover/focus -->
      <div
        v-if="$slots.suffix && !active"
        class="z-10 flex items-center text-text-primary gap-1 md:absolute md:right-0 md:pointer-events-none md:opacity-0 md:group-hover:pointer-events-auto md:group-hover:opacity-100 md:group-focus-within:pointer-events-auto md:group-focus-within:opacity-100 transition-opacity"
      >
        <slot name="suffix" />
      </div>
      <div
        v-if="$slots.suffix && active"
        class="flex items-center text-text-primary gap-1.5"
      >
        <slot name="suffix" />
      </div>
    </div>
  </div>
</template>

<script setup>
import CoverImage from '../CoverImage.vue';

defineProps({
  title: String,
  artist: String,
  coverUrl: String,
  active: Boolean,
  unplayable: Boolean,
  clickable: Boolean,
  ariaLabel: {
    type: String,
    default: ''
  }
});

defineEmits(['activate']);
</script>
