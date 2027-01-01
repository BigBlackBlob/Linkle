import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { STORAGE_KEYS } from '../constants/keys'
import { httpClient as client } from '../transport/httpClient'
import { musicApi, type CoverColorResult } from '../api/music'
import { withNavidromeResourceToken } from '../utils/audioUrl'
import { brandTheme, deriveCoverTheme } from '../utils/coverTheme'
import { getEffectiveVolume, normalizePlatformVolumeOffset, parsePlatformVolumeOffsets } from '../utils/playbackVolume'

/** The locales the interface ships with. */
export type UiLocale = 'en' | 'zh'

/** The tabs the mobile shell can show. */
export type MobileActiveTab = 'now' | 'queue' | 'search' | 'chat' | 'members'

/** How much vertical space the "now playing" view gives its content. */
export type MobileNowDensity = 'compact' | 'standard' | 'relaxed'

/** How lyrics are aligned inside their panel. */
export type LyricAlignment = 'left' | 'center' | 'right'

/** Desktop workspace layout presets for the unified studio shell. */
export type DesktopWorkspaceMode = 'focus' | 'studio' | 'split'

/**
 * The theme tokens the shell renders with.
 *
 * These are derived from the cover art colour, so the type mirrors what
 * `deriveCoverTheme` returns rather than what the API hands back.
 */
export type CoverTheme = typeof brandTheme.dark

/** The application configuration served by `/api/config`. */
interface AppConfig {
  authorName: string
  backWords: string
}

const MOBILE_ACTIVE_TABS: readonly MobileActiveTab[] = ['now', 'queue', 'search', 'chat', 'members']
const MOBILE_NOW_DENSITIES: readonly MobileNowDensity[] = ['compact', 'standard', 'relaxed']
const LYRIC_ALIGNMENTS: readonly LyricAlignment[] = ['left', 'center', 'right']
const DESKTOP_WORKSPACE_MODES: readonly DesktopWorkspaceMode[] = ['focus', 'studio', 'split']

function includes<T>(options: readonly T[], value: unknown): value is T {
  return options.includes(value as T)
}

/**
 * Whether the offsets map carries an entry for a platform.
 *
 * The project targets ES2020, where `Object.hasOwn` is not available, so the
 * call goes through the prototype method instead.
 */
function hasOffset(offsets: Partial<Record<string, number>>, platform: string): boolean {
  return Object.prototype.hasOwnProperty.call(offsets, platform)
}

export const useUiStore = defineStore('ui', () => {
  const mobileNowDensityOptions = MOBILE_NOW_DENSITIES
  const initialTheme = localStorage.getItem('theme') || 'dark'
  const isDarkMode = ref(initialTheme !== 'light')
  const locale = ref<UiLocale>(localStorage.getItem('mp_locale') === 'zh' ? 'zh' : 'en')
  localStorage.removeItem('mp_auto_lite_mode')
  const forceMobileLayout = ref(localStorage.getItem('mp_force_mobile_layout') === 'true')
  const mobilePreviewWidth = ref(parseInt(localStorage.getItem('mp_mobile_preview_width') || '390', 10))
  const mobileActiveTabOptions = MOBILE_ACTIVE_TABS
  const storedMobileActiveTab = localStorage.getItem('mp_mobile_active_tab')
  const mobileActiveTab = ref<MobileActiveTab>(includes(MOBILE_ACTIVE_TABS, storedMobileActiveTab) ? storedMobileActiveTab : 'now')
  const mobileNowDensity = ref<MobileNowDensity>(includes(MOBILE_NOW_DENSITIES, localStorage.getItem('mp_mobile_now_density')) ? localStorage.getItem('mp_mobile_now_density') as MobileNowDensity : 'standard')
  const mainStageScale = ref(Number(localStorage.getItem('mp_main_stage_scale') || 1))
  const globalZoomLevel = ref(Number(localStorage.getItem('mp_global_zoom_level') || 1))
  const volume = ref(getEffectiveVolume(parseFloat(localStorage.getItem(STORAGE_KEYS.VOLUME) || '0.5')))
  const platformVolumeOffsets = ref(parsePlatformVolumeOffsets(localStorage.getItem(STORAGE_KEYS.PLATFORM_VOLUME_OFFSETS)))
  const showLyricTranslation = ref(localStorage.getItem(STORAGE_KEYS.LYRIC_TRANSLATION) !== 'false')
  const showLyricRomanization = ref(localStorage.getItem(STORAGE_KEYS.LYRIC_ROMANIZATION) === 'true')
  const lyricAlignment = ref<LyricAlignment>(includes(LYRIC_ALIGNMENTS, localStorage.getItem('mp_lyric_alignment')) ? localStorage.getItem('mp_lyric_alignment') as LyricAlignment : 'center')
  const storedWorkspaceMode = localStorage.getItem('mp_desktop_workspace_mode')
  const storedSideSheet = localStorage.getItem('mp_desktop_side_sheet_open')
  const initialWorkspaceMode: DesktopWorkspaceMode = includes(DESKTOP_WORKSPACE_MODES, storedWorkspaceMode)
    ? storedWorkspaceMode
    : (storedSideSheet === 'false' ? 'focus' : 'studio')
  const desktopWorkspaceMode = ref<DesktopWorkspaceMode>(initialWorkspaceMode)
  const narrowOverlayOpen = ref(false)
  const storedSideWidth = parseInt(localStorage.getItem('mp_desktop_side_sheet_width') || '360', 10)
  const desktopSideSheetWidth = ref(Number.isFinite(storedSideWidth) ? Math.max(280, Math.min(520, storedSideWidth)) : 360)
  const desktopSideSheetOpen = computed({
    get: () => desktopWorkspaceMode.value !== 'focus',
    set: (open: boolean) => {
      if (!open) {
        desktopWorkspaceMode.value = 'focus'
      } else if (desktopWorkspaceMode.value === 'focus') {
        desktopWorkspaceMode.value = 'studio'
      }
    },
  })
  const storedDesktopLyrics = localStorage.getItem('mp_desktop_lyrics_open')
  const desktopLyricsOpen = ref(storedDesktopLyrics === null ? true : storedDesktopLyrics !== 'false')
  const desktopSideSheetTab = ref<'queue' | 'playlists' | 'chat'>(
    (['queue', 'playlists', 'chat'] as const).includes(localStorage.getItem('mp_desktop_side_sheet_tab') as 'queue' | 'playlists' | 'chat')
      ? (localStorage.getItem('mp_desktop_side_sheet_tab') as 'queue' | 'playlists' | 'chat')
      : 'queue'
  )

  const authorName = ref('ThorNex')
  const backWords = ref('LINKLE')
  const dynamicAccent = ref<CoverColorResult | null>(null)
  const lastAccentCoverUrl = ref('')

  const activeTheme = computed<CoverTheme>(() => deriveCoverTheme(dynamicAccent.value?.accent, isDarkMode.value))
  const stageGradient = computed(() => activeTheme.value.stageGradient)

  const hexToRgbChannels = (hexColor: string): string | null => {
    const match = /^#([\da-f]{2})([\da-f]{2})([\da-f]{2})$/i.exec(hexColor.trim())
    if (!match) return null
    return `${parseInt(match[1]!, 16)} ${parseInt(match[2]!, 16)} ${parseInt(match[3]!, 16)}`
  }

  const syncThemeClass = (val: boolean): void => {
    const root = document.documentElement
    root.classList.add('theme-switching')
    root.classList.toggle('dark', val)
    root.classList.toggle('light', !val)
    syncAccentVariables()
    void root.offsetHeight
    root.classList.remove('theme-switching')
  }

  const syncAccentVariables = (): void => {
    const root = document.documentElement
    const active = activeTheme.value
    root.style.setProperty('--accent', active.accent)
    const accentRgb = hexToRgbChannels(active.accent)
    if (accentRgb) root.style.setProperty('--accent-rgb', accentRgb)
    root.style.setProperty('--accent-hover', active.accentHover)
    root.style.setProperty('--accent-muted', active.accentMuted)
    root.style.setProperty('--accent-subtle', active.accentSubtle)
    root.style.setProperty('--border-accent', active.borderAccent)
    root.style.setProperty('--stage-tint', active.stageTint)
    root.style.setProperty('--stage-gradient', active.stageGradient)

    const m3 = active.m3
    if (m3) {
      const m3Pairs: Array<[string, string, string?]> = [
        ['--m3-surface-container-lowest', m3.surfaceContainerLowest, '--m3-surface-container-lowest-rgb'],
        ['--m3-surface-container-low', m3.surfaceContainerLow, '--m3-surface-container-low-rgb'],
        ['--m3-surface-container', m3.surfaceContainer, '--m3-surface-container-rgb'],
        ['--m3-surface-container-high', m3.surfaceContainerHigh, '--m3-surface-container-high-rgb'],
        ['--m3-surface-container-highest', m3.surfaceContainerHighest, '--m3-surface-container-highest-rgb'],
        ['--m3-primary-container', m3.primaryContainer, '--m3-primary-container-rgb'],
        ['--m3-secondary-container', m3.secondaryContainer, '--m3-secondary-container-rgb'],
      ]
      for (const [varName, hexVal, rgbVar] of m3Pairs) {
        root.style.setProperty(varName, hexVal)
        const rgb = rgbVar ? hexToRgbChannels(hexVal) : null
        if (rgbVar && rgb) root.style.setProperty(rgbVar, rgb)
      }
      root.style.setProperty('--m3-on-primary-container', m3.onPrimaryContainer)
      root.style.setProperty('--m3-on-secondary-container', m3.onSecondaryContainer)
      root.style.setProperty('--m3-on-surface', m3.onSurface)
      root.style.setProperty('--m3-on-surface-variant', m3.onSurfaceVariant)
      root.style.setProperty('--m3-outline', m3.outline)
      root.style.setProperty('--m3-outline-variant', m3.outlineVariant)
      root.style.setProperty('--m3-state-hover', m3.stateHover)
      root.style.setProperty('--m3-state-pressed', m3.statePressed)
    }
  }

  const setDesktopWorkspaceMode = (mode: DesktopWorkspaceMode): void => {
    if (includes(DESKTOP_WORKSPACE_MODES, mode)) {
      desktopWorkspaceMode.value = mode
      narrowOverlayOpen.value = mode !== 'focus'
    }
  }

  const setNarrowOverlayOpen = (open: boolean): void => {
    narrowOverlayOpen.value = !!open
  }

  const setDesktopSideSheetWidth = (width: number): void => {
    if (!Number.isFinite(width)) return
    desktopSideSheetWidth.value = Math.round(Math.max(280, Math.min(520, width)))
  }

  const toggleDesktopSideSheet = (): void => {
    desktopWorkspaceMode.value = desktopWorkspaceMode.value === 'focus' ? 'studio' : 'focus'
  }

  const setDesktopSideSheetOpen = (open: boolean): void => {
    desktopSideSheetOpen.value = !!open
  }

  const toggleDesktopLyrics = (): void => {
    desktopLyricsOpen.value = !desktopLyricsOpen.value
  }

  const setDesktopLyricsOpen = (open: boolean): void => {
    desktopLyricsOpen.value = !!open
  }

  const setDesktopSideSheetTab = (tab: 'queue' | 'playlists' | 'chat'): void => {
    desktopSideSheetTab.value = tab
    desktopSideSheetOpen.value = true
  }

  const setForceMobileLayout = (val: boolean): void => {
    forceMobileLayout.value = !!val
  }

  const toggleForceMobileLayout = (): void => {
    forceMobileLayout.value = !forceMobileLayout.value
  }

  const setMobilePreviewWidth = (val: unknown): void => {
    const next = Number(val)
    if (!Number.isFinite(next)) return
    mobilePreviewWidth.value = Math.max(320, Math.min(768, next))
  }

  const setMobileActiveTab = (tab: MobileActiveTab): void => {
    if (includes(MOBILE_ACTIVE_TABS, tab)) {
      mobileActiveTab.value = tab
    }
  }

  const setMobileNowDensity = (value: MobileNowDensity): void => {
    if (includes(MOBILE_NOW_DENSITIES, value)) {
      mobileNowDensity.value = value
    }
  }

  const toggleDarkMode = (): void => {
    isDarkMode.value = !isDarkMode.value
  }

  const setLocale = (newLocale: UiLocale): void => {
    locale.value = newLocale
  }

  const setVolume = (val: number): void => {
    volume.value = getEffectiveVolume(val)
  }

  const getPlatformVolumeOffset = (platform: string | undefined): number => {
    if (!platform) return 0
    const offsets = platformVolumeOffsets.value
    return hasOffset(offsets, platform) ? (offsets[platform] ?? 0) : 0
  }

  const setPlatformVolumeOffset = (platform: string, offsetDb: number): void => {
    const next = normalizePlatformVolumeOffset(offsetDb)
    if (next === getPlatformVolumeOffset(platform)) return
    const offsets = { ...platformVolumeOffsets.value, [platform]: next }
    if (next === 0) delete offsets[platform]
    platformVolumeOffsets.value = offsets
  }

  const toggleLyricTranslation = (): void => {
    showLyricTranslation.value = !showLyricTranslation.value
  }

  const setLyricTranslation = (val: boolean): void => {
    showLyricTranslation.value = !!val
  }

  const toggleLyricRomanization = (): void => {
    showLyricRomanization.value = !showLyricRomanization.value
  }

  const setLyricRomanization = (val: boolean): void => {
    showLyricRomanization.value = !!val
  }

  const setLyricAlignment = (val: LyricAlignment): void => {
    if (includes(LYRIC_ALIGNMENTS, val)) {
      lyricAlignment.value = val
    }
  }

  const setMainStageScale = (val: string | number): void => {
    const num = parseFloat(String(val))
    if (!isNaN(num)) {
      mainStageScale.value = Math.max(0.90, Math.min(1.20, num))
    }
  }

  const setGlobalZoomLevel = (val: string | number): void => {
    const num = parseFloat(String(val))
    if (!isNaN(num)) {
      globalZoomLevel.value = Math.max(1.0, Math.min(1.5, num))
    }
  }

  const fetchConfig = async (): Promise<void> => {
    try {
      const config = await client.get<AppConfig>('/api/config')
      authorName.value = config.authorName
      backWords.value = config.backWords
    } catch (e) {
      console.error('Failed to fetch config', e)
    }
  }

  let accentRequestRevision = 0
  let pendingAccentUrl = ''

  const clearDynamicAccent = (): void => {
    accentRequestRevision++
    pendingAccentUrl = ''
    lastAccentCoverUrl.value = ''
    dynamicAccent.value = null
    syncAccentVariables()
  }

  const setDynamicAccent = (accentSet: CoverColorResult): void => {
    // Keep the extracted color, not a theme-normalized result, for subsequent theme switches.
    dynamicAccent.value = accentSet
    syncAccentVariables()
  }

  const updateAccentFromCover = async (coverUrl: string | undefined): Promise<void> => {
    if (!coverUrl) {
      clearDynamicAccent()
      return
    }

    const requestUrl = withNavidromeResourceToken(coverUrl)

    if (requestUrl === pendingAccentUrl) return
    const revision = ++accentRequestRevision
    pendingAccentUrl = ''
    // Remember completed failures too, so remounted views keep the fallback.
    if (requestUrl === lastAccentCoverUrl.value) return
    pendingAccentUrl = requestUrl

    // Deduplicate broadcasts for one cover without dropping a different track's cover.
    try {
      const accentSet = await musicApi.extractCoverColor(requestUrl)
      if (revision !== accentRequestRevision) return
      if (accentSet?.accent) {
        lastAccentCoverUrl.value = requestUrl
        setDynamicAccent(accentSet)
      } else {
        clearDynamicAccent()
        lastAccentCoverUrl.value = requestUrl
      }
    } catch (e) {
      if (revision !== accentRequestRevision) return
      console.warn('Failed to update accent from cover', e)
      clearDynamicAccent()
      lastAccentCoverUrl.value = requestUrl
    } finally {
      if (revision === accentRequestRevision) pendingAccentUrl = ''
    }
  }

  // 监听音量变化并持久化
  watch(platformVolumeOffsets, (offsets) => {
    try {
      localStorage.setItem(STORAGE_KEYS.PLATFORM_VOLUME_OFFSETS, JSON.stringify(offsets))
    } catch {
      // Keep the setting active for this session if storage is unavailable.
    }
  })

  watch(volume, (newVal) => {
    localStorage.setItem(STORAGE_KEYS.VOLUME, newVal.toString())
  })

  watch(showLyricTranslation, (newVal) => {
    localStorage.setItem(STORAGE_KEYS.LYRIC_TRANSLATION, newVal.toString())
  })

  watch(showLyricRomanization, (newVal) => {
    localStorage.setItem(STORAGE_KEYS.LYRIC_ROMANIZATION, newVal.toString())
  })

  watch(forceMobileLayout, (newVal) => {
    localStorage.setItem('mp_force_mobile_layout', newVal.toString())
  })

  watch(mobilePreviewWidth, (newVal) => {
    localStorage.setItem('mp_mobile_preview_width', newVal.toString())
  })

  watch(mobileActiveTab, (newVal) => {
    localStorage.setItem('mp_mobile_active_tab', newVal)
  })

  watch(mobileNowDensity, (newVal) => {
    localStorage.setItem('mp_mobile_now_density', newVal)
  })

  watch(mainStageScale, (newVal) => {
    localStorage.setItem('mp_main_stage_scale', newVal.toString())
  })

  watch(globalZoomLevel, (newVal) => {
    localStorage.setItem('mp_global_zoom_level', newVal.toString())
  })

  watch(locale, (newVal) => {
    localStorage.setItem('mp_locale', newVal)
  })

  watch(desktopWorkspaceMode, (newVal) => {
    localStorage.setItem('mp_desktop_workspace_mode', newVal)
    localStorage.setItem('mp_desktop_side_sheet_open', String(newVal !== 'focus'))
  })

  watch(desktopSideSheetWidth, (newVal) => {
    localStorage.setItem('mp_desktop_side_sheet_width', String(newVal))
  })

  watch(desktopLyricsOpen, (newVal) => {
    localStorage.setItem('mp_desktop_lyrics_open', String(newVal))
  })

  watch(desktopSideSheetTab, (newVal) => {
    localStorage.setItem('mp_desktop_side_sheet_tab', newVal)
  })

  watch(isDarkMode, (newVal) => {
    localStorage.setItem('theme', newVal ? 'dark' : 'light')
    syncThemeClass(newVal)
  }, { immediate: true })

  return {
    forceMobileLayout,
    setForceMobileLayout,
    toggleForceMobileLayout,
    mobilePreviewWidth,
    setMobilePreviewWidth,
    mobileActiveTab,
    setMobileActiveTab,
    mobileNowDensity,
    setMobileNowDensity,
    mainStageScale,
    setMainStageScale,
    globalZoomLevel,
    setGlobalZoomLevel,
    isDarkMode,
    toggleDarkMode,
    locale,
    setLocale,
    volume,
    setVolume,
    platformVolumeOffsets,
    getPlatformVolumeOffset,
    setPlatformVolumeOffset,
    showLyricTranslation,
    toggleLyricTranslation,
    showLyricRomanization,
    toggleLyricRomanization,
    setLyricRomanization,
    setLyricTranslation,
    lyricAlignment,
    setLyricAlignment,
    desktopWorkspaceMode,
    setDesktopWorkspaceMode,
    narrowOverlayOpen,
    setNarrowOverlayOpen,
    desktopSideSheetWidth,
    setDesktopSideSheetWidth,
    desktopSideSheetOpen,
    toggleDesktopSideSheet,
    setDesktopSideSheetOpen,
    desktopLyricsOpen,
    toggleDesktopLyrics,
    setDesktopLyricsOpen,
    desktopSideSheetTab,
    setDesktopSideSheetTab,
    authorName,
    backWords,
    fetchConfig,
    dynamicAccent,
    activeTheme,
    stageGradient,
    clearDynamicAccent,
    setDynamicAccent,
    updateAccentFromCover,
  }
})
