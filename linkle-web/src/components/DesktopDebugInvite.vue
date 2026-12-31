<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { roomApi } from '../api/rooms'
import { httpClient } from '../transport/httpClient'

const { t } = useI18n()
const local = ['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname)
const rooms = ref<Awaited<ReturnType<typeof roomApi.list>>>([])
const roomId = ref('')
const code = ref('')
const expiresAt = ref(0)
const busy = ref(false)
const message = ref('')
async function loadRooms() {
  busy.value = true
  try {
    rooms.value = await roomApi.list()
    roomId.value = rooms.value[0]?.roomId ?? ''
    message.value = rooms.value.length ? '' : t('settings.admin.debugInvite.noRooms')
  } catch { message.value = t('settings.admin.debugInvite.loadFailed') }
  finally { busy.value = false }
}
onMounted(() => { if (local) void loadRooms() })
async function generate() {
  busy.value = true
  code.value = ''
  message.value = ''
  try {
    const result = await httpClient.post<{ code: string; expiresAt: number }, { label: string }>(
      `/api/dev/rooms/${encodeURIComponent(roomId.value)}/invites`, { label: t('settings.admin.debugInvite.title') })
    code.value = result.code
    expiresAt.value = result.expiresAt
  } catch { message.value = t('settings.admin.debugInvite.generateFailed') }
  finally { busy.value = false }
}
async function copy() {
  try { await navigator.clipboard.writeText(code.value); message.value = t('settings.admin.debugInvite.copied') }
  catch { message.value = t('settings.admin.debugInvite.copyFailed') }
}
</script>

<template>
  <section v-if="local" class="debug-invite" aria-labelledby="debug-invite-title">
    <h3 id="debug-invite-title">{{ t('settings.admin.debugInvite.title') }}</h3>
    <div class="invite-row">
      <label for="debug-invite-room">{{ t('settings.admin.debugInvite.room') }}</label>
      <select id="debug-invite-room" v-model="roomId" :disabled="busy" @change="code = ''; message = ''">
        <option v-for="room in rooms" :key="room.roomId" :value="room.roomId">{{ room.name }}</option>
      </select>
      <button type="button" :disabled="busy" @click="loadRooms">{{ t('common.refresh') }}</button>
    </div>
    <div class="invite-row">
      <span>{{ t('settings.admin.debugInvite.localOnly') }}</span>
      <button type="button" :disabled="busy || !roomId" @click="generate">
        {{ busy ? t('settings.admin.debugInvite.generating') : t('settings.admin.debugInvite.generate') }}
      </button>
    </div>
    <template v-if="code">
      <div class="invite-row">
        <input :value="code" readonly :aria-label="t('settings.admin.debugInvite.codeLabel')" @focus="($event.target as HTMLInputElement).select()">
        <button type="button" @click="copy">{{ t('settings.admin.debugInvite.copy') }}</button>
      </div>
      <p>{{ expiresAt >= 253402300799000 ? t('settings.admin.debugInvite.permanentHint') : t('settings.admin.debugInvite.expiresHint', { time: new Date(expiresAt).toLocaleString() }) }}</p>
      <p>{{ t('settings.admin.debugInvite.redeemHint') }}</p>
    </template>
    <p v-if="message" role="status">{{ message }}</p>
  </section>
</template>

<style scoped>
.debug-invite {
  padding: 16px 18px;
  border: 1px dashed var(--m3-outline-variant);
  border-radius: 16px;
  background: var(--m3-surface-container-low);
  color: var(--m3-on-surface);
}
.debug-invite h3 { font-size: 13.5px; margin-bottom: 10px; font-weight: 600; color: var(--m3-on-surface-variant); }
.invite-row { display: flex; align-items: center; gap: 10px; padding: 5px 0; }
.invite-row > span, .invite-row > label { flex: 1; font-size: 12px; color: var(--m3-on-surface-variant); }
.invite-row input, .invite-row select {
  min-width: 0;
  min-height: 36px;
  flex: 1;
  border: 1px solid var(--m3-outline-variant);
  border-radius: 12px;
  background: var(--m3-surface-container-high);
  padding: 7px 12px;
  color: var(--m3-on-surface);
  font-size: 13px;
}
.invite-row button {
  min-height: 36px;
  border: 1px solid var(--m3-outline-variant);
  border-radius: 9999px;
  background: var(--m3-surface-container-high);
  padding: 7px 14px;
  color: var(--m3-on-surface);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.invite-row button:disabled { opacity: .45; cursor: default; }
.debug-invite p { margin-top: 8px; color: var(--m3-on-surface-variant); font-size: 12px; }
</style>
