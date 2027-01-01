<template>
  <div class="layout-column relative flex h-full min-h-0 min-w-0 flex-col overflow-hidden">
    <div
      ref="moduleListRef"
      class="module-list flex h-full min-h-0 flex-1 flex-col gap-4 overflow-y-auto"
      :class="{ 'edit-mode': layoutStore.isEditMode }"
      :data-col-id="column.id"
    >
      <div
        v-for="moduleId in column.modules"
        :key="moduleId"
        class="layout-module-wrapper flex flex-1 flex-col min-h-0 transition-all overflow-hidden"
        :class="{ 'edit-mode-module rounded-xl border border-transparent bg-surface-raised/30': layoutStore.isEditMode }"
        :data-id="moduleId"
      >
        <!-- Module Header (Edit Mode Only) -->
        <div
          v-if="layoutStore.isEditMode"
          class="module-header flex h-10 shrink-0 items-center justify-between px-3 cursor-default"
        >
          <div class="flex items-center gap-2 overflow-hidden">
            <span class="module-drag-handle material-symbols-outlined text-[18px] cursor-grab active:cursor-grabbing text-[var(--text-tertiary)]">drag_indicator</span>
            <span class="text-[10px] font-bold uppercase tracking-wider text-[var(--text-secondary)] truncate">
              {{ te(`layout.modules.${moduleId}`) ? t(`layout.modules.${moduleId}`) : MODULE_MANIFEST[moduleId]?.label[locale === 'zh' ? 'zh' : 'en'] }}
            </span>
          </div>
          <button
            v-if="MODULE_MANIFEST[moduleId]?.removable"
            @click="layoutStore.removeModule(moduleId, column.id)"
            class="inline-flex h-7 w-7 items-center justify-center rounded-full text-[var(--text-secondary)] hover:bg-[var(--error-soft-bg)] hover:text-[var(--error)] transition-colors"
            :aria-label="t('common.remove')"
          >
            <span class="material-symbols-outlined text-[16px]">close</span>
          </button>
        </div>

        <!-- Module Content -->
        <div class="module-content flex-1 min-h-0" :class="{ 'pointer-events-none opacity-60': layoutStore.isEditMode }">
          <component :is="MODULE_MANIFEST[moduleId]?.component" />
        </div>
      </div>

      <!-- Add Module Button (Edit Mode Only) -->
      <div
        v-if="layoutStore.isEditMode && column.modules.length < layoutStore.maxModulesPerColumn"
        class="mt-auto py-4 flex justify-center"
      >
        <button
          @click="$emit('add-module', column.id)"
          class="flex items-center gap-2 px-4 py-2 rounded-full border border-dashed border-[var(--border-accent)] text-primary hover:bg-primary/10 transition-colors"
        >
          <span class="material-symbols-outlined text-[20px]">add</span>
          <span class="text-xs font-bold uppercase tracking-widest">{{ t('layout.addModule') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted, onBeforeUnmount, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useLayoutStore, type LayoutColumn } from '../stores/layout';
import { isModuleId, MODULE_MANIFEST } from './moduleManifest';
import Sortable from 'sortablejs';

const props = defineProps<{ column: LayoutColumn }>();

defineEmits<{ 'add-module': [columnId: string] }>();

const { t, te, locale } = useI18n();
const layoutStore = useLayoutStore();
const moduleListRef = ref<HTMLElement | null>(null);
let sortableInstance: Sortable | null = null;

const initSortable = () => {
  if (!moduleListRef.value || sortableInstance) return;

  sortableInstance = new Sortable(moduleListRef.value, {
    group: 'layout-modules',
    handle: '.module-drag-handle',
    draggable: '.layout-module-wrapper',
    animation: 180,
    ghostClass: 'sortable-ghost',
    dragClass: 'sortable-drag',
    onEnd: (evt) => {
      // Restore DOM state to let Vue handle re-render
      const { from, to, item, oldIndex, newIndex } = evt;
      const moduleId = item.getAttribute('data-id');
      const fromColId = from.getAttribute('data-col-id');
      const toColId = to.getAttribute('data-col-id');

      const restoreIndex = oldIndex === undefined || (from !== to || (newIndex !== undefined && oldIndex < newIndex))
        ? oldIndex
        : oldIndex + 1;
      from.insertBefore(item, restoreIndex === undefined ? null : from.children[restoreIndex] ?? null);

      if (isModuleId(moduleId) && fromColId !== null && toColId !== null) {
        layoutStore.moveModule(moduleId, fromColId, toColId, newIndex);
      }
    }
  });

};

const destroySortable = () => {
  if (sortableInstance) {
    sortableInstance.destroy();
    sortableInstance = null;
  }
};

watch(() => layoutStore.isEditMode, async (isEdit) => {
  if (isEdit) {
    await nextTick();
    initSortable();
  } else {
    destroySortable();
  }
});

watch(() => props.column.id, async () => {
  destroySortable();
  if (layoutStore.isEditMode) {
    await nextTick();
    initSortable();
  }
});

onMounted(async () => {
  if (!layoutStore.isEditMode) return;
  await nextTick();
  initSortable();
});

onBeforeUnmount(() => {
  destroySortable();
});
</script>

<style scoped>
.layout-module-wrapper {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  background: var(--m3-surface-container-low);
}

.module-header {
  background: var(--m3-surface-container);
  border-bottom: 1px solid var(--m3-outline-variant);
}

.layout-module-wrapper[data-id="lyrics"] {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  background: var(--m3-surface-container-lowest);
}

.layout-module-wrapper[data-id="nowplaying"] {
  border: 1px solid var(--m3-outline-variant);
  border-radius: 16px;
  background: var(--m3-surface-container-low);
}

.layout-module-wrapper[data-id="nowplaying"] > .module-content {
  padding: clamp(14px, 1.6vw, 22px);
}

.layout-module-wrapper[data-id="queue-playlists"] {
  background: var(--m3-surface-container-low);
}

.layout-column {
  container-name: stage-column;
  container-type: inline-size;
}

.module-list {
  scrollbar-width: none;
}
.module-list::-webkit-scrollbar {
  display: none;
}

.edit-mode.module-list {
  padding: 0.75rem;
  border-radius: 20px;
  border: 1px dashed var(--m3-outline-variant);
  background: color-mix(in srgb, var(--accent) 3%, transparent);
}

.edit-mode-module {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  border-color: var(--border-subtle);
}

.sortable-ghost {
  opacity: 0.35;
  background: var(--accent-subtle) !important;
  border-color: var(--border-accent) !important;
  border-style: dashed !important;
}

.sortable-drag {
  cursor: grabbing !important;
  transform: scale(1.01);
  border-color: var(--border-accent) !important;
  box-shadow: 0 14px 32px rgba(0, 0, 0, 0.42), 0 0 0 1px var(--border-accent) !important;
}
</style>
