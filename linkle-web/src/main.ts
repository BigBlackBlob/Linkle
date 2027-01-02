import { createApp, h, watch } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import './style.css'
import App from './App.vue'
import LiveOverlayApp from './components/overlay/LiveOverlayApp.vue'
import type { OverlayLayout } from './api/rooms'
import { useUiStore } from './stores/ui'
import { i18n } from './i18n/index'
import { queryClient } from './app/providers'
import { removeObsoleteStorage } from './preferences/legacyStorage'

function parseOverlayRoute(): { roomId: string; token: string; layout: OverlayLayout; transparent: boolean } | null {
  const match = window.location.pathname.match(/^\/overlay\/([^/]+)\/?$/)
  const rawRoomId = match?.[1]
  if (!rawRoomId) return null
  const params = new URLSearchParams(window.location.search)
  const rawLayout = params.get('layout')?.toLowerCase()
  const layout: OverlayLayout = rawLayout === 'bar' ? 'bar' : 'rail'
  const rawTransparent = params.get('transparent')?.toLowerCase()
  const transparent = rawTransparent === '1' || rawTransparent === 'true'
  return {
    roomId: decodeURIComponent(rawRoomId),
    token: params.get('token') ?? '',
    layout,
    transparent,
  }
}

removeObsoleteStorage()
const pinia = createPinia()
const overlayRoute = parseOverlayRoute()
const app = overlayRoute
  ? createApp({ render: () => h(LiveOverlayApp, overlayRoute) })
  : createApp(App)

app.config.errorHandler = (error, instance, info) => {
  console.error('Unhandled Vue error', {
    error,
    info,
    component: instance?.$options?.name || 'anonymous'
  })
}

app.use(pinia)
app.use(VueQueryPlugin, { queryClient })
app.use(i18n)
const uiStore = useUiStore(pinia)
watch(() => uiStore.locale, (locale) => {
  i18n.global.locale.value = locale
}, { immediate: true })
document.documentElement.classList.toggle('dark', uiStore.isDarkMode)
document.documentElement.classList.toggle('light', !uiStore.isDarkMode)
app.mount('#app')
