<template>
  <DialogRoot :open="isOpen" @update:open="val => !val && emit('close')">
    <DialogPortal>
      <DialogOverlay class="mp-dialog-overlay fixed inset-0 z-[var(--z-overlay)] bg-[var(--overlay-backdrop)] backdrop-blur-sm" />
      <DialogContent class="mp-dialog-content fixed inset-0 z-[var(--z-overlay)] flex items-center justify-center p-6 sm:p-8 outline-none">
        <!-- Standard M3 Search Dialog Container -->
        <div class="w-full max-w-5xl h-[82vh] bg-surface-container-low rounded-[28px] border border-outline-variant shadow-2xl flex flex-col overflow-hidden">
          <!-- Search Header -->
          <div class="px-6 pt-5 pb-4 border-b border-outline-variant bg-surface-container-low">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-2.5">
                <span class="flex h-8 w-8 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
                  <span class="material-symbols-outlined text-[18px]">search</span>
                </span>
                <h2 class="text-lg font-bold tracking-tight text-on-surface">{{ t('search.title') }}</h2>
              </div>
              <div class="flex items-center gap-1.5">
                <button class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface" @click="refreshSearchSources" :aria-label="t('search.refreshSources')" :title="t('search.refreshSources')">
                  <span class="material-symbols-outlined text-[20px]">sync</span>
                </button>
                <button class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface" @click="emit('close')" :aria-label="t('common.close')" :title="t('common.close')">
                  <span class="material-symbols-outlined text-[20px]">close</span>
                </button>
              </div>
            </div>

            <div class="flex gap-3">
              <input
                type="text"
                v-model="keyword"
                :placeholder="searchPlaceholder"
                class="flex-1 bg-surface-container-high border border-outline-variant rounded-full px-5 py-2.5 text-sm focus:border-primary outline-none text-on-surface placeholder:text-on-surface-variant transition-colors"
                @keyup.enter="handleSearchAction"
              />
              <button
                @click="handleSearchAction"
                :disabled="!keyword.trim() && platform !== 'local' && searchType !== PLAYLIST_SEARCH_TYPE"
                class="m3-filled-btn px-6 text-xs disabled:bg-surface-container-highest disabled:text-on-surface-variant disabled:opacity-75"
                :aria-label="t('search.searchAria')"
                :title="t('search.searchAria')"
              >
                {{ t('search.title') }}
              </button>
            </div>

            <!-- Standard M3 Segmented Search Type Tabs -->
            <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
              <div class="inline-flex rounded-full border border-outline-variant bg-surface-container overflow-hidden" role="tablist" :aria-label="t('search.title')">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="searchType === SONG_SEARCH_TYPE"
                  @click="searchType = SONG_SEARCH_TYPE"
                  class="px-4 py-1.5 text-xs font-semibold border-r border-outline-variant transition-colors"
                  :class="searchType === SONG_SEARCH_TYPE ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)] hover:text-on-surface'"
                >
                  {{ t('search.song') }}
                </button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="searchType === ALBUM_SEARCH_TYPE"
                  @click="searchType = ALBUM_SEARCH_TYPE"
                  :disabled="!supportsAlbumSearch"
                  class="px-4 py-1.5 text-xs font-semibold border-r border-outline-variant transition-colors disabled:cursor-not-allowed disabled:opacity-40"
                  :class="searchType === ALBUM_SEARCH_TYPE ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)] hover:text-on-surface'"
                >
                  {{ t('search.album') }}
                </button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="searchType === PLAYLIST_SEARCH_TYPE"
                  @click="searchType = PLAYLIST_SEARCH_TYPE"
                  class="px-4 py-1.5 text-xs font-semibold transition-colors"
                  :class="searchType === PLAYLIST_SEARCH_TYPE ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)] hover:text-on-surface'"
                >
                  {{ t('search.playlist') }}
                </button>
              </div>

              <div v-if="platformSupportsVideo(platform)" class="flex items-center gap-2">
                <span class="font-micro text-micro text-on-surface-variant">{{ t('streamPreference.futureTracks') }}</span>
                <StreamModeToggle />
              </div>
            </div>
          </div>

          <!-- Main Results Area -->
          <div class="flex-1 flex overflow-hidden">
            <!-- Standard M3 Platform Navigation Rail -->
            <aside class="w-52 border-r border-outline-variant p-3.5 overflow-y-auto bg-surface-container-lowest/60" :aria-label="t('search.platforms')" v-if="searchType !== PLAYLIST_SEARCH_TYPE">
              <div class="mb-2 px-3 font-mono text-[10px] font-bold uppercase tracking-[0.14em] text-on-surface-variant">{{ t('search.platforms') }}</div>
              <div class="space-y-1">
                <button
                  v-for="p in platforms" :key="p.id"
                  @click="platform = p.id"
                  class="flex w-full items-center gap-2.5 text-left px-3.5 py-2.5 rounded-full text-[13px] font-semibold transition-colors"
                  :class="platform === p.id ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant hover:bg-[var(--m3-state-hover)] hover:text-on-surface'"
                >
                  <span class="h-2 w-2 shrink-0 rounded-full" :style="{ backgroundColor: platformDotColor(p.id) }" aria-hidden="true" />
                  <span class="truncate">{{ te(`platforms.${p.id}`) ? t(`platforms.${p.id}`) : p.label }}</span>
                </button>
              </div>
            </aside>

            <!-- Results -->
            <main class="flex-1 p-5 overflow-y-auto bg-surface-container-low space-y-2">
              <Transition name="search-fade" mode="out-in">
              <div v-if="loading" key="loading" class="space-y-2" aria-busy="true" :aria-label="t('search.loading')">
                <div v-for="i in 6" :key="i" class="flex items-center gap-4 rounded-lg p-3">
                  <div class="h-10 w-10 shrink-0 rounded animate-shimmer bg-[var(--surface-control)]"></div>
                  <div class="flex flex-1 flex-col gap-2">
                    <div class="h-3 w-3/5 rounded animate-shimmer bg-[var(--surface-control)]"></div>
                    <div class="h-2.5 w-2/5 rounded animate-shimmer bg-[var(--surface-control)]"></div>
                  </div>
                  <div class="h-7 w-7 shrink-0 rounded animate-shimmer bg-[var(--surface-control)]"></div>
                </div>
              </div>
              <div v-else-if="searchError" key="error" class="flex flex-col items-center justify-center py-20 text-center gap-3" role="status">
                <span class="material-symbols-outlined text-[36px] text-primary opacity-70">cloud_off</span>
                <p class="text-sm font-semibold text-text-primary">{{ t('search.failed') }}</p>
                <p class="text-xs text-text-secondary">{{ t('search.noResultsDesc') }}</p>
                <button @click="handleSearchAction" class="mt-1 px-4 py-1.5 rounded-md border border-border-default text-xs font-semibold text-text-secondary hover:text-text-primary hover:bg-[var(--surface-control-hover)] transition-colors">
                  {{ t('common.retry') }}
                </button>
              </div>
              <div v-else-if="displayItems.length === 0" key="empty" class="flex flex-col items-center justify-center text-center py-20 gap-2">
                <span class="flex h-12 w-12 items-center justify-center rounded-full bg-surface-container-high text-on-surface-variant mb-1">
                  <span class="material-symbols-outlined text-[24px]">library_music</span>
                </span>
                <div class="text-[15px] text-on-surface font-semibold">{{ emptyTitle }}</div>
                <div class="text-[12.5px] text-on-surface-variant max-w-sm leading-relaxed">{{ emptyMessage }}</div>
              </div>

              <div v-else :key="resultMode" class="space-y-2">
                <!-- Bulk Add for Playlist -->
                <div v-if="searchType === PLAYLIST_SEARCH_TYPE && playlistSongs.length > 0" class="mb-4 flex flex-wrap items-center justify-between gap-3 p-3 rounded-lg bg-primary/5 border border-primary/20">
                   <div class="flex items-center gap-3">
                      <span class="material-symbols-outlined text-primary">playlist_add_check</span>
                      <span class="text-[12px] font-bold text-primary">{{ t('search.playlistLoaded', { count: playlistSongs.length }) }}</span>
                   </div>
                   <div class="flex flex-wrap items-center gap-2">
                     <select
                       v-model="userPlaylistsStore.selectedPlaylistId"
                       class="h-8 rounded-full border border-border-default bg-surface-raised px-3 text-[11px] font-bold text-text-primary outline-none"
                       @focus="userPlaylistsStore.loadPlaylists"
                     >
                       <option value="">{{ t('personalPlaylists.newPlaylist') }}</option>
                       <option v-for="playlist in userPlaylistsStore.playlists" :key="playlist.id" :value="playlist.id">
                         {{ playlist.name }}
                       </option>
                     </select>
                     <button
                      @click="saveLoadedPlaylist"
                      class="px-4 py-1.5 bg-surface-raised text-primary border border-primary/30 rounded-full text-[10px] font-black uppercase tracking-widest hover:border-primary transition-all"
                     >
                       {{ t('personalPlaylists.saveAll') }}
                     </button>
                     <button 
                      @click="addAllPlaylistSongs"
                      class="px-4 py-1.5 bg-primary text-on-primary rounded-full text-[10px] font-black uppercase tracking-widest hover:bg-[var(--accent-hover)] transition-all shadow-lg shadow-primary/20"
                     >
                       {{ t('search.addAllSongs') }}
                     </button>
                   </div>
                </div>
                
                <div v-for="item in displayItems" :key="`${searchType}:${item.id}`" class="flex flex-col gap-1">
                  <div @click="resultMode === ALBUM_SEARCH_TYPE && toggleAlbum(item.id)" class="flex cursor-pointer items-center gap-3.5 rounded-xl border border-transparent bg-surface-container/60 p-3 transition-colors hover:border-outline-variant hover:bg-surface-container-high">
                    <CoverImage v-if="item.coverUrl" :src="item.coverUrl" :alt="item.name" class="w-10 h-10 rounded-lg object-cover" />
                    <div v-else class="flex h-10 w-10 items-center justify-center rounded-lg bg-surface-container-highest text-on-surface-variant">
                      <span class="material-symbols-outlined text-[20px]">{{ resultMode === 'album' ? 'album' : 'music_note' }}</span>
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="truncate text-on-surface font-compact text-[13.5px] font-semibold">{{ item.name }}</p>
                      <p class="truncate text-on-surface-variant text-[11.5px]">{{ formatArtists('artists' in item ? item.artists : item.artistName) }}</p>
                    </div>
                    <span
                      v-if="'duration' in item && item.duration && item.duration > 0"
                      class="shrink-0 font-mono text-[11.5px] tabular-nums text-on-surface-variant"
                    >
                      {{ formatShortDuration(item.duration) }}
                    </span>
                    <div class="flex items-center gap-1.5">
                      <button
                        v-if="resultMode === ALBUM_SEARCH_TYPE"
                        type="button"
                        @click.stop="toggleAlbum(item.id)"
                        class="inline-flex items-center gap-1 rounded-full border border-outline-variant bg-surface-container-high px-3 py-1 text-[11px] font-semibold text-on-surface-variant transition-colors hover:border-primary hover:text-primary"
                        :title="expandedAlbumIds.has(item.id) ? t('search.collapseAlbumSongs') : t('search.viewAlbumSongs')"
                        :aria-label="expandedAlbumIds.has(item.id) ? t('search.collapseAlbumSongs') : t('search.viewAlbumSongs')"
                      >
                        <span>{{ expandedAlbumIds.has(item.id) ? t('search.collapseAlbumSongs') : t('search.viewAlbumSongs') }}</span>
                        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ expandedAlbumIds.has(item.id) ? 'expand_less' : 'expand_more' }}</span>
                      </button>
                      <button
                        type="button"
                        @click.stop="handleAddClick(item)"
                        class="m3-tonal-btn h-8 px-3 text-xs"
                        :title="resultMode === ALBUM_SEARCH_TYPE ? t('search.addAlbum') : t('search.addSong')"
                        :aria-label="resultMode === ALBUM_SEARCH_TYPE ? t('search.addAlbum') : t('search.addSong')"
                      >
                        <span class="material-symbols-outlined text-[16px]" aria-hidden="true">{{ resultMode === 'album' ? 'library_add' : 'add' }}</span>
                        <span>{{ resultMode === 'album' ? t('search.addAlbum') : t('nav.queue') }}</span>
                      </button>
                      <button
                        v-if="resultMode !== ALBUM_SEARCH_TYPE"
                        type="button"
                        @click.stop="saveSingleSong(item)"
                        class="inline-flex h-8 w-8 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-primary"
                        :title="t('personalPlaylists.saveSong')"
                        :aria-label="t('personalPlaylists.saveSong')"
                      >
                        <span class="material-symbols-outlined text-[19px]" aria-hidden="true">playlist_add</span>
                      </button>
                    </div>
                  </div>

                  <!-- Album Songs List -->
                  <div v-if="resultMode === ALBUM_SEARCH_TYPE && expandedAlbumIds.has(item.id)" class="ml-14 space-y-1 mb-4 mt-1">
                    <div v-if="loadingAlbumIds.has(item.id)" class="space-y-1.5 py-2" aria-busy="true" :aria-label="t('search.loading')">
                      <div v-for="j in 3" :key="j" class="flex items-center gap-3 rounded-md px-3 py-2">
                        <div class="h-3 w-4 shrink-0 rounded animate-shimmer"></div>
                        <div class="flex flex-1 flex-col gap-1.5">
                          <div class="h-2.5 w-1/2 rounded animate-shimmer"></div>
                          <div class="h-2 w-1/3 rounded opacity-75 animate-shimmer"></div>
                        </div>
                      </div>
                    </div>
                    <div v-else-if="albumSongs[item.id]" class="space-y-1">
                      <!-- Album Multi-select Toolbar -->
                      <div class="flex items-center justify-between px-2 py-1 mb-2 bg-surface-raised rounded-md border border-border-default">
                         <div class="flex items-center gap-4">
                            <button @click="selectAllAlbumSongs(item.id)" class="text-[10px] font-black uppercase tracking-widest text-text-muted hover:text-primary transition-colors">
                               {{ t('search.selectAll') }}
                            </button>
                            <button @click="clearAlbumSongSelections(item.id)" class="text-[10px] font-black uppercase tracking-widest text-text-muted hover:text-error transition-colors">
                               {{ t('search.deselectAll') }}
                            </button>
                         </div>
                         <button 
                          v-if="hasSelectedSongs(item.id)"
                          @click="addSelectedSongs(item.id)"
                          class="px-3 py-1 bg-primary text-on-primary rounded-full text-[10px] font-black uppercase tracking-widest hover:bg-[var(--accent-hover)] transition-all shadow-md"
                         >
                            {{ t('search.addSelected') }}
                         </button>
                      </div>

                      <div 
                        v-for="(song, idx) in albumSongs[item.id]" :key="song.id"
                        class="group flex items-center gap-3 p-2 rounded-md hover:bg-surface-raised transition-colors cursor-pointer"
                        @click="toggleSongSelection(item.id, song.id)"
                      >
                         <div class="flex h-5 w-5 items-center justify-center rounded-full border transition-colors shrink-0" :class="isSongSelected(item.id, song.id) ? 'border-primary bg-primary text-on-primary' : 'border-border-default bg-transparent text-transparent'">
                            <span class="material-symbols-outlined text-[12px]">check</span>
                         </div>
                         <span class="text-[11px] font-mono text-text-tertiary w-4 shrink-0">{{ idx + 1 }}</span>
                         <div class="min-w-0 flex-1">
                            <p class="truncate text-[12px] text-text-primary font-bold">{{ song.name }}</p>
                            <p class="truncate text-[10px] text-text-muted">{{ formatArtists(song.artists) }}</p>
                         </div>
                         <button @click.stop="playerStore.enqueue(song.platform || platform, song.id)" class="text-text-muted hover:text-primary transition-colors opacity-0 group-hover:opacity-100 focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--border-accent)] rounded">
                            <span class="material-symbols-outlined text-[18px]">add_circle</span>
                         </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Pagination Control -->
                <div v-if="(searchType === SONG_SEARCH_TYPE || searchType === PLAYLIST_SEARCH_TYPE) && displayItems.length > 0 && (activeCurrentPage > 1 || activeCanGoNext)" class="pt-6 pb-4 flex items-center justify-center gap-6 border-t border-border-default/50 mt-4">
                   <!-- Prev -->
                   <button 
                    @click="prevPage"
                    :disabled="activeCurrentPage <= 1 || loading"
                    class="group flex items-center justify-center w-10 h-10 rounded-full text-text-muted hover:text-primary hover:bg-surface-raised disabled:opacity-30 disabled:hover:text-text-muted transition-all"
                    :title="t('search.prevPage')"
                   >
                     <span class="material-symbols-outlined text-[24px]">chevron_left</span>
                   </button>

                   <!-- Page Jump -->
                   <div class="flex items-center gap-3">
                      <input 
                        type="number"
                        :value="activeCurrentPage"
                        @keyup.enter="jumpToPage"
                        class="w-12 h-10 flex items-center justify-center rounded bg-surface-raised border border-border-default text-primary font-mono text-sm font-bold text-center outline-none focus:border-primary transition-colors [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                        min="1"
                        step="1"
                      />
                   </div>

                   <!-- Next -->
                   <button 
                    @click="nextPage"
                    :disabled="!activeCanGoNext || loading"
                    class="group flex items-center justify-center w-10 h-10 rounded-full text-text-muted hover:text-primary hover:bg-surface-raised disabled:opacity-30 disabled:hover:text-text-muted transition-all"
                    :title="t('search.nextPage')"
                   >
                     <span class="material-symbols-outlined text-[24px]">chevron_right</span>
                   </button>
                </div>
              </div>
              </Transition>
            </main>
          </div>
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoomCommandStore } from '../domains/realtime/roomCommandStore';
import { useUserPlaylistsStore } from '../stores/userPlaylists';
import { useSearchLogic } from '../composables/useSearchLogic';
import type { AlbumSummary } from '../api/music';
import type { Music } from '../contracts/generated/models';
import { useToast } from '../composables/useToast';
import { DialogRoot, DialogPortal, DialogOverlay, DialogContent } from 'reka-ui';
import CoverImage from './CoverImage.vue';
import StreamModeToggle from './ui/StreamModeToggle.vue';
import { platformSupportsVideo } from '../domains/playback/streamPreference';
import { formatShortDuration } from '../utils/format';
import {
  addAlbumSelections,
  clearAlbumSelections,
  hasAlbumSelections,
  isAlbumSongSelected,
  selectedAlbumSongs,
  toggleAlbumSongSelection
} from '../utils/selection';

const props = defineProps(['isOpen']);
const emit = defineEmits(['close']);
const playerStore = useRoomCommandStore();
const userPlaylistsStore = useUserPlaylistsStore();
const { t, te } = useI18n();
const SONG_SEARCH_TYPE = 'song';
const ALBUM_SEARCH_TYPE = 'album';
const PLAYLIST_SEARCH_TYPE = 'playlist';

const { 
  platform, platforms, supportsAlbumSearch, keyword, songs, albums, playlistSongs, loading, searchError, searchType, doSearch, loadPlatforms, refreshPlatformsAndClear, hasSubmittedSearch,
  currentPage, currentPlaylistPage, canGoNext, canGoPlaylistNext, nextPage, prevPage, addAllPlaylistSongs,
  albumSongs, loadingAlbumIds, expandedAlbumIds, toggleAlbum
} = useSearchLogic();

const PLATFORM_DOT_COLORS: Record<string, string> = {
  netease: '#D84E4E',
  bilibili: '#6DBCEB',
  youtube: '#E5534B',
  qq: '#31C27C',
  soundcloud: '#FF7700',
  navidrome: '#8A96E8',
  local: 'var(--accent)',
};
const platformDotColor = (id: string) => PLATFORM_DOT_COLORS[id] || 'var(--accent)';

const selectedSongs = ref(new Set<string>());

const hasSearched = computed(() => hasSubmittedSearch.value || songs.value.length > 0 || albums.value.length > 0 || playlistSongs.value.length > 0);
const activeCurrentPage = computed(() => searchType.value === PLAYLIST_SEARCH_TYPE ? currentPlaylistPage.value : currentPage.value);
const activeCanGoNext = computed(() => searchType.value === PLAYLIST_SEARCH_TYPE ? canGoPlaylistNext.value : canGoNext.value);

const resultMode = computed(() => {
  if (searchType.value === PLAYLIST_SEARCH_TYPE) return PLAYLIST_SEARCH_TYPE;
  return searchType.value === ALBUM_SEARCH_TYPE && supportsAlbumSearch.value ? ALBUM_SEARCH_TYPE : SONG_SEARCH_TYPE;
});
const displayItems = computed(() => {
  if (resultMode.value === PLAYLIST_SEARCH_TYPE) return playlistSongs.value;
  return resultMode.value === ALBUM_SEARCH_TYPE ? albums.value : songs.value;
});
const emptyTitle = computed(() => {
  if (resultMode.value === PLAYLIST_SEARCH_TYPE) return (hasSearched.value ? t('search.noPlaylist') : t('search.importPlaylist'));
  if (resultMode.value !== ALBUM_SEARCH_TYPE && platform.value === 'soundcloud' && !hasSearched.value) return t('search.soundcloudTitle');
  return resultMode.value === ALBUM_SEARCH_TYPE
    ? (hasSearched.value ? t('search.noAlbums') : t('search.searchAlbums'))
    : (hasSearched.value ? t('search.noResults') : t('search.searchSongs'));
});
const emptyMessage = computed(() => {
  if (resultMode.value === PLAYLIST_SEARCH_TYPE) return (hasSearched.value ? t('search.tryDifferent') : t('search.playlistHint'));
  if (resultMode.value !== ALBUM_SEARCH_TYPE && platform.value === 'soundcloud' && !hasSearched.value) return t('search.soundcloudHint');
  return resultMode.value === ALBUM_SEARCH_TYPE
    ? (hasSearched.value ? t('search.tryDifferent') : t('search.albumHint'))
    : (hasSearched.value ? t('search.noResultsDesc') : t('search.startHint'));
});

const searchPlaceholder = computed(() => {
  if (searchType.value === PLAYLIST_SEARCH_TYPE) return t('search.playlistPlaceholder');
  if (platform.value === 'soundcloud') return t('search.soundcloudPlaceholder');
  return t('search.placeholder');
});

watch(supportsAlbumSearch, (supported) => {
  if (!supported && searchType.value === ALBUM_SEARCH_TYPE) {
    searchType.value = SONG_SEARCH_TYPE;
  }
});

const handleSearchAction = () => doSearch();

const refreshSearchSources = async () => {
  await refreshPlatformsAndClear();
};

const handleAddClick = (song: Music | AlbumSummary) => {
  if (resultMode.value === ALBUM_SEARCH_TYPE) {
    playerStore.enqueueAlbum(platform.value, song.id);
    return;
  }
  playerStore.enqueue(('platform' in song && song.platform) || platform.value, song.id);
};

const toggleSongSelection = (albumId: string, songId: string) => {
  toggleAlbumSongSelection(selectedSongs.value, platform.value, albumId, songId);
};

const isSongSelected = (albumId: string, songId: string) => {
  return isAlbumSongSelected(selectedSongs.value, platform.value, albumId, songId);
};

const selectAllAlbumSongs = (albumId: string) => {
  const songs = albumSongs.value[albumId] || [];
  addAlbumSelections(selectedSongs.value, platform.value, albumId, songs);
};

const clearAlbumSongSelections = (albumId: string) => {
  const songs = albumSongs.value[albumId] || [];
  clearAlbumSelections(selectedSongs.value, platform.value, albumId, songs);
};

const hasSelectedSongs = (albumId: string) => {
  const songs = albumSongs.value[albumId] || [];
  return hasAlbumSelections(selectedSongs.value, platform.value, albumId, songs);
};

const addSelectedSongs = (albumId: string) => {
  const songs = albumSongs.value[albumId] || [];
  const toAdd = selectedAlbumSongs(selectedSongs.value, platform.value, albumId, songs);
  if (toAdd.length === 0) return;
  
  toAdd.forEach(s => {
    playerStore.enqueue(s.platform || platform.value, s.id);
  });
  
  clearAlbumSongSelections(albumId);
};

onMounted(() => {
  loadPlatforms();
});
const jumpToPage = (event: KeyboardEvent) => {
  if (!(event.target instanceof HTMLInputElement)) return;
  const page = Math.max(1, Number.parseInt(event.target.value, 10) || 1);
  doSearch(page);
};

const formatArtists = (artists: string | string[] | undefined) => {
  if (Array.isArray(artists)) return artists.join(' / ');
  return artists || t('common.unknownArtist');
};

const saveLoadedPlaylist = async () => {
  const result = await userPlaylistsStore.addTracksToSelected(playlistSongs.value, t('personalPlaylists.defaultName'));
  if (!result) return;
  useToast().success(t('personalPlaylists.savedResult', { added: result.addedCount, skipped: result.skippedCount }));
};

const saveSingleSong = async (song: Music | AlbumSummary) => {
  if (!('platform' in song)) return;
  const result = await userPlaylistsStore.addTracksToSelected([song], t('personalPlaylists.defaultName'));
  if (!result) return;
  useToast().success(t('personalPlaylists.savedResult', { added: result.addedCount, skipped: result.skippedCount }));
};
</script>

<style scoped>
.search-tab-indicator {
  position: absolute;
  left: 0;
  bottom: -1px;
  height: 2px;
  border-radius: var(--radius-full);
  background: var(--accent);
  pointer-events: none;
  transition: transform var(--motion-enter) var(--motion-ease-standard),
    width var(--motion-enter) var(--motion-ease-standard);
}

.search-fade-enter-active {
  transition: opacity var(--motion-enter) var(--motion-ease-standard),
    transform var(--motion-enter) var(--motion-ease-standard);
}

.search-fade-leave-active {
  transition: opacity 110ms var(--motion-ease-in);
}

.search-fade-enter-from {
  opacity: 0;
  transform: translateY(3px);
}

.search-fade-leave-to {
  opacity: 0;
}
</style>
