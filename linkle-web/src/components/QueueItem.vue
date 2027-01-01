<template>
  <TrackListItem
    :title="item.music.name"
    :artist="artistLine"
    :cover-url="item.music.coverUrl"
    :active="selected"
    :class="selectionMode ? 'cursor-pointer' : ''"
    @click="handleRowClick"
  >
    <template v-if="item.music.preferredStream === 'video'" #title-badge>
      <VideoIntentBadge />
    </template>

    <template #prefix>
      <div v-if="selectionMode" class="flex h-5 w-5 items-center justify-center rounded-full border transition-colors" :class="selected ? 'border-primary bg-primary text-on-primary' : 'border-border-default bg-surface-raised text-transparent'" @click.stop="emit('toggle-select')">
        <Check :size="12" :stroke-width="2.25" aria-hidden="true" />
      </div>
      <div v-else class="relative flex h-5 w-5 shrink-0 items-center justify-center">
        <span
          v-if="index !== undefined"
          class="font-mono text-[11px] tabular-nums text-on-surface-variant/75 transition-opacity"
          :class="player.canOperate && index < 50 ? 'group-hover:opacity-0' : ''"
        >{{ String(index + 1).padStart(2, '0') }}</span>
        <GripVertical
          v-if="player.canOperate && (index === undefined || index < 50)"
          :size="15"
          :stroke-width="1.75"
          class="absolute text-text-tertiary opacity-0 transition-opacity group-hover:opacity-75 cursor-grab select-none"
          aria-hidden="true"
        />
      </div>
    </template>

    <template #meta>
      <span v-if="item.status === 'DOWNLOADING'" class="text-primary">{{ t('queue.loading') }}</span>
      <span v-else-if="item.status === 'FAILED'" class="text-error">{{ t('queue.failed') }}</span>
      <span v-else-if="item.music?.duration > 0" class="font-mono text-[11.5px] tabular-nums text-on-surface-variant">{{ formatShortDuration(item.music.duration) }}</span>
    </template>

    <template #suffix>
      <button
        v-if="!selectionMode"
        type="button"
        @click.stop="player.topSong(item.queueId)"
        class="inline-flex h-7 w-7 items-center justify-center rounded-full text-text-tertiary transition-colors hover:bg-[var(--surface-control-hover)] hover:text-primary active:scale-95"
        :title="t('queue.playNext')"
        :aria-label="t('queue.playNext')"
      >
        <ChevronsUp :size="18" :stroke-width="1.75" aria-hidden="true" />
      </button>
      <button
        v-if="!selectionMode"
        type="button"
        @click.stop="player.removeSong(item.queueId)"
        class="inline-flex h-7 w-7 items-center justify-center rounded-full text-text-tertiary transition-colors hover:bg-[var(--error-soft-bg)] hover:text-error active:scale-95"
        :title="t('queue.remove')"
        :aria-label="t('queue.remove')"
      >
        <Trash2 :size="17" :stroke-width="1.75" aria-hidden="true" />
      </button>
    </template>
  </TrackListItem>
</template>

<script setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { Check, ChevronsUp, GripVertical, Trash2 } from 'lucide-vue-next';
import { useRoomCommandStore } from '../domains/realtime/roomCommandStore';
import { formatShortDuration } from '../utils/format';
import TrackListItem from './ui/TrackListItem.vue';
import VideoIntentBadge from './ui/VideoIntentBadge.vue';

const props = defineProps({
  item: {
    type: Object,
    required: true
  },
  index: {
    type: Number,
    default: undefined
  },
  selectionMode: {
    type: Boolean,
    default: false
  },
  selected: {
    type: Boolean,
    default: false
  }
});

const emit = defineEmits(['toggle-select']);

const { t } = useI18n();
const player = useRoomCommandStore();
const artistLine = computed(() => Array.isArray(props.item.music?.artists) && props.item.music.artists.length
  ? props.item.music.artists.join(' / ')
  : t('common.unknownArtist'));

const handleRowClick = () => {
  if (props.selectionMode) {
    emit('toggle-select');
  }
};

</script>
