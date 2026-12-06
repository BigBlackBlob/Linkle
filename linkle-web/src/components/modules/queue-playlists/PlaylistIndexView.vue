<template>
  <div class="qp-pane">
    <div class="qp-scope-bar">
      <div class="qp-capsule-group" role="tablist" :aria-label="t('roomPlaylists.title')">
        <button
          v-for="option in scopes"
          :key="option"
          type="button"
          role="tab"
          class="qp-capsule-btn"
          :class="{ 'is-active': scope === option }"
          :aria-selected="scope === option"
          :disabled="busy"
          @click="$emit('switch-scope', option)"
        >
          {{ t(option === 'room' ? 'roomPlaylists.roomScope' : 'roomPlaylists.personalScope') }}
        </button>
      </div>

      <button
        v-if="!(scope === 'personal' && isGuest)"
        type="button"
        class="qp-pill-btn qp-pill-btn--accent"
        :disabled="busy"
        @click="$emit('open-create')"
      >
        <Plus :size="15" :stroke-width="1.75" aria-hidden="true" />
        <span>{{ t('rooms.create') }}</span>
      </button>
    </div>

    <Transition name="qp-slide">
      <form
        v-if="showCreateForm && !(scope === 'personal' && isGuest)"
        class="qp-create-row"
        @submit.prevent="$emit('create')"
      >
        <input
          ref="createInput"
          :value="newName"
          maxlength="64"
          class="qp-input"
          :aria-label="t('roomPlaylists.newPlaceholder')"
          :placeholder="t('roomPlaylists.newPlaceholder')"
          :disabled="busy"
          @input="$emit('update:newName', ($event.target as HTMLInputElement).value.trim())"
          @keydown.esc.prevent="$emit('close-create')"
        />
        <button type="submit" class="qp-primary-btn qp-primary-btn--sm" :disabled="busy || !newName">
          {{ t('rooms.create') }}
        </button>
      </form>
    </Transition>

    <div
      :ref="setSortList"
      class="qp-scroll qp-pl-list"
      :aria-busy="loading"
    >
      <div v-if="showVirtualLikedEntry" class="qp-pl-row-wrap" data-no-drag>
        <button
          type="button"
          class="qp-pl-row"
          :class="{ 'is-selected': viewingVirtualLiked }"
          :disabled="busy"
          @click="$emit('open-virtual-liked')"
        >
          <span class="qp-cover qp-cover--40 qp-cover--liked" aria-hidden="true">
            <Heart :size="18" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
          </span>

          <span class="qp-pl-meta">
            <span class="qp-pl-name">{{ t('queue.liked') }}</span>
            <span class="qp-pl-sub">
              {{ likedCount }} {{ t('queue.tracks') }}
            </span>
          </span>

          <ChevronRight class="qp-chevron" :size="18" :stroke-width="1.75" aria-hidden="true" />
        </button>
      </div>

      <template v-if="scope === 'personal' && isGuest">
        <div class="qp-guest-note">
          <Lock :size="15" :stroke-width="1.75" aria-hidden="true" />
          <span>{{ t('roomPlaylists.personalUnavailable') }}</span>
        </div>
      </template>

      <template v-else>
        <div
          v-for="playlist in playlists"
          :key="playlist.id"
          class="qp-pl-row-wrap"
          :class="{ 'is-draggable': canSort && !playlist.systemKey }"
          :data-reorder-id="canSort && !playlist.systemKey ? playlist.id : undefined"
          @keydown.up.prevent="canSort && !playlist.systemKey && $emit('move-by', playlist.id, -1)"
          @keydown.down.prevent="canSort && !playlist.systemKey && $emit('move-by', playlist.id, 1)"
        >
          <button
            type="button"
            class="qp-pl-row"
            :class="{ 'is-selected': !viewingVirtualLiked && selectedPlaylistId === playlist.id }"
            :disabled="busy"
            @click="$emit('select', playlist.id)"
          >
            <CoverImage
              v-if="playlist.coverUrl"
              :src="playlist.coverUrl"
              alt=""
              class="qp-cover qp-cover--40"
            />
            <span
              v-else
              class="qp-cover qp-cover--40"
              :class="playlist.systemKey === 'liked-songs' ? 'qp-cover--liked' : 'qp-cover--placeholder'"
              aria-hidden="true"
            >
              <Heart v-if="playlist.systemKey === 'liked-songs'" :size="18" :stroke-width="1.75" fill="currentColor" aria-hidden="true" />
              <Disc3 v-else :size="18" :stroke-width="1.75" aria-hidden="true" />
            </span>

            <span class="qp-pl-meta">
              <span class="qp-pl-name">{{ playlist.name }}</span>
              <span class="qp-pl-sub">
                <template v-if="playlist.systemKey">
                  <span class="qp-sys-tag">{{ t('roomPlaylists.systemTag') }}</span> &middot;
                </template>
                {{ playlist.trackCount }} {{ t('queue.tracks') }}
              </span>
            </span>

            <ChevronRight class="qp-chevron" :size="18" :stroke-width="1.75" aria-hidden="true" />
          </button>
        </div>

        <div
          v-if="loading && !playlists.length"
          class="qp-skeleton-list"
          aria-busy="true"
          :aria-label="t('roomPlaylists.loading')"
        >
          <div v-for="i in 4" :key="i" class="qp-skeleton-row qp-skeleton-row--pl">
            <div class="qp-skeleton-box qp-cover--40 animate-shimmer"></div>
            <div class="qp-skeleton-lines">
              <div class="qp-skeleton-bar animate-shimmer" :style="{ width: `${52 + (i * 11) % 30}%` }"></div>
              <div class="qp-skeleton-bar qp-skeleton-bar--sub animate-shimmer" :style="{ width: `${28 + (i * 7) % 18}%` }"></div>
            </div>
          </div>
        </div>

        <div v-else-if="!loading && !playlists.length && !showVirtualLikedEntry" class="qp-empty">
          <span class="qp-empty-icon" aria-hidden="true">
            <ListMusic :size="22" :stroke-width="1.75" aria-hidden="true" />
          </span>
          <div class="qp-empty-desc">{{ t('roomPlaylists.empty') }}</div>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { ComponentPublicInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Disc3, Heart, ListMusic, Lock, Plus } from 'lucide-vue-next'
import type { PlaylistSummary } from '../../../contracts/generated/models'
import type { PlaylistScope } from '../../../domains/playlists/playlistService'
import CoverImage from '../../CoverImage.vue'

defineProps<{
  scope: PlaylistScope['type']
  busy: boolean
  isGuest: boolean
  loading: boolean
  canSort: boolean
  showCreateForm: boolean
  newName: string
  showVirtualLikedEntry: boolean
  viewingVirtualLiked: boolean
  likedCount: number
  playlists: PlaylistSummary[]
  selectedPlaylistId: string
  setSortList: (_element: Element | ComponentPublicInstance | null) => void
}>()

defineEmits<{
  'switch-scope': [next: PlaylistScope['type']]
  'open-create': []
  'close-create': []
  create: []
  'update:newName': [value: string]
  'open-virtual-liked': []
  select: [playlistId: string]
  'move-by': [id: string, delta: number]
}>()

const { t } = useI18n()
const scopes = ['room', 'personal'] as const
const createInput = ref<HTMLInputElement | null>(null)

defineExpose({
  focusCreateInput: () => createInput.value?.focus(),
})
</script>
