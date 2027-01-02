import type { RoomAccessResult, RoomSummary, RoomUpdateInput } from '../contracts/generated/models'
import type { RequestOptions } from '../transport/httpClient'
import { httpClient as client } from '../transport/httpClient'

const roomPath = (roomId: string) => `/api/rooms/${encodeURIComponent(roomId)}`
const options = (signal?: AbortSignal): RequestOptions => signal ? { signal } : {}

export type BilibiliLivePlatform = 'netease' | 'bilibili'
export type OverlayLayout = 'rail' | 'bar'

export interface BilibiliLiveConfig {
  enabled: boolean
  liveRoomId: number
  defaultPlatform: BilibiliLivePlatform
  cooldownSeconds: number
  overlayToken?: string
}

export interface BilibiliLiveStatus {
  config: BilibiliLiveConfig
  state: 'disabled' | 'connecting' | 'connected' | 'error'
  resolvedRoomId?: number
  anchorUid?: number
  lastError?: string
  connectedAt?: number
  lastEventAt?: number
  handledCount: number
}

export interface AdminRoomOverview extends RoomSummary {
  bilibiliLive?: BilibiliLiveStatus
}

export interface OverlayTrack {
  queueId?: string
  id?: string
  name: string
  artists?: string[]
  coverUrl?: string
  platform: string
  durationMs: number
  currentPositionMs?: number
  enqueuedByName?: string
}

export interface OverlaySnapshot {
  roomId: string
  roomName: string
  serverTimestamp: number
  isPaused: boolean
  nowPlaying: OverlayTrack | null
  queue: OverlayTrack[]
  bilibiliLive: {
    enabled: boolean
    state: string
    liveRoomId: number
  }
}

export function buildOverlayUrl(
  roomId: string,
  token: string,
  layout: OverlayLayout = 'rail',
  transparent = true,
): string {
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  const params = new URLSearchParams({ token, layout })
  if (transparent) params.set('transparent', '1')
  return `${origin}/overlay/${encodeURIComponent(roomId)}?${params.toString()}`
}

export const roomApi = {
  list: (signal?: AbortSignal) => client.get<RoomSummary[]>('/api/rooms', options(signal)),
  getAdminOverview: (signal?: AbortSignal) =>
    client.get<AdminRoomOverview[]>('/api/admin/rooms/overview', options(signal)),
  reorderRooms: (roomIds: string[], signal?: AbortSignal) =>
    client.put<{ roomIds: string[] }, { roomIds: string[] }>('/api/admin/rooms/order', { roomIds }, options(signal)),
  verify: (roomId: string, password: string, signal?: AbortSignal) =>
    client.post<RoomAccessResult, { password: string }>(`${roomPath(roomId)}/verify`, { password }, options(signal)),
  update: (roomId: string, payload: RoomUpdateInput, signal?: AbortSignal) =>
    client.put<RoomSummary, RoomUpdateInput>(roomPath(roomId), payload, options(signal)),
  remove: (roomId: string, signal?: AbortSignal) => client.delete<void>(roomPath(roomId), options(signal)),
  getBilibiliLive: (roomId: string, signal?: AbortSignal) =>
    client.get<BilibiliLiveStatus>(`${roomPath(roomId)}/bilibili-live`, options(signal)),
  updateBilibiliLive: (roomId: string, payload: BilibiliLiveConfig, signal?: AbortSignal) =>
    client.put<BilibiliLiveStatus, BilibiliLiveConfig>(`${roomPath(roomId)}/bilibili-live`, payload, options(signal)),
  rotateOverlayToken: (roomId: string, signal?: AbortSignal) =>
    client.post<{ overlayToken: string }>(`${roomPath(roomId)}/overlay-token/rotate`, undefined, options(signal)),
  getOverlaySnapshot: (roomId: string, token: string, signal?: AbortSignal) =>
    client.get<OverlaySnapshot>(`/api/overlay/rooms/${encodeURIComponent(roomId)}`, {
      ...options(signal),
      params: { token },
    }),
}
