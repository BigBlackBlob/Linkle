<template>
  <div class="fixed inset-0 z-[var(--z-modal)] flex items-center justify-center ambient-canvas p-4">
    <main class="w-full max-w-[420px] rounded-2xl border border-outline-variant bg-surface-container-low px-6 py-7 shadow-xl">
      <div class="mb-7 flex items-center justify-between gap-3">
        <div class="brand-lockup" aria-hidden="true">
          <span class="material-symbols-outlined brand-lockup__mark">graphic_eq</span>
          <span class="brand-lockup__type">
            <span class="brand-lockup__name">Linkle</span>
          </span>
        </div>
        <button
          type="button"
          class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
          :aria-label="uiStore.isDarkMode ? '切换浅色模式' : '切换深色模式'"
          :title="uiStore.isDarkMode ? '切换浅色模式' : '切换深色模式'"
          @click="uiStore.toggleDarkMode"
        >
          <span class="material-symbols-outlined text-[20px]">{{ uiStore.isDarkMode ? 'light_mode' : 'dark_mode' }}</span>
        </button>
      </div>
      <template v-if="mode === 'loading'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">Linkle</h1>
        <p class="mt-2 text-sm text-on-surface-variant">正在恢复会话…</p>
      </template>

      <template v-else-if="mode === 'entry'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">欢迎来到 Linkle</h1>
        <p class="mt-1.5 text-sm leading-relaxed text-on-surface-variant">选择进入方式，房间将在下一步选择。</p>
        <div class="mt-6 space-y-2.5">
          <button type="button" class="m3-filled-btn min-h-[44px] w-full px-5 text-sm" @click="mode = 'guest'">
            以访客身份进入
          </button>
          <button type="button" class="m3-outlined-btn min-h-[44px] w-full px-5 text-sm" @click="mode = 'admin'">
            平台管理员登录
          </button>
        </div>
      </template>

      <template v-else-if="mode === 'error'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">暂时无法进入</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">Linkle 没有完成会话检查。</p>
      </template>

      <!-- 访客模式 -->
      <template v-else-if="mode === 'guest'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">欢迎来到 Linkle</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">输入昵称即可开始听歌</p>
        <form class="mt-6 space-y-3.5" @submit.prevent="enterAsGuest">
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="guest-name">昵称</label>
            <input id="guest-name" v-model.trim="guestName" autofocus maxlength="32" autocomplete="nickname"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface placeholder:text-on-surface-variant outline-none transition-colors focus:border-primary"
              placeholder="你想被怎样称呼" />
          </div>
          <button class="m3-filled-btn min-h-[44px] w-full px-5 text-sm"
            :disabled="loading || !guestName">
            {{ loading ? '正在进入…' : '立即进入' }}
          </button>
          <button type="button" class="w-full rounded-full py-2 text-sm font-medium text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            @click="mode = 'entry'">
            返回进入方式
          </button>
        </form>
      </template>

      <!-- 管理员登录模式 -->
      <template v-else-if="mode === 'admin'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">管理员登录</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">需要管理权限才能登录</p>
        <form class="mt-6 space-y-3.5" @submit.prevent="loginAdmin">
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="admin-username">管理员账号</label>
            <input id="admin-username" v-model.trim="adminUsername" autocomplete="username"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface outline-none transition-colors focus:border-primary" />
          </div>
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="admin-password">管理员密码</label>
            <input id="admin-password" v-model="adminPassword" type="password" autocomplete="current-password"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface outline-none transition-colors focus:border-primary" />
          </div>
          <button class="m3-tonal-btn min-h-[44px] w-full px-5 text-sm disabled:opacity-45"
            :disabled="loading || !adminUsername || !adminPassword">
            {{ loading ? '正在登录…' : '平台管理员登录' }}
          </button>
          <button type="button" class="w-full rounded-full py-2 text-sm font-medium text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            @click="mode = 'entry'">
            返回进入方式
          </button>
        </form>
      </template>

      <p v-if="errorMessage" class="mt-4 rounded-xl bg-[var(--error-soft-bg)] px-3.5 py-2.5 text-sm text-[var(--error-soft-text)]" role="alert">{{ errorMessage }}</p>
      <button v-if="mode === 'error'" type="button" class="m3-tonal-btn mt-4 min-h-[44px] w-full px-5 text-sm" @click="load">
        重试
      </button>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { authApi } from '../api/auth';
import { useUserStore } from '../stores/user';
import { useUiStore } from '../stores/ui';
import type { Session } from '../contracts/generated/models';
import { isAPIError } from '../transport/errors';

const userStore = useUserStore();
const uiStore = useUiStore();
type EntryMode = 'loading' | 'entry' | 'guest' | 'admin' | 'error';
const mode = ref<EntryMode>('loading');
const guestName = ref('');
const adminUsername = ref('');
const adminPassword = ref('');
const loading = ref(false);
const errorMessage = ref('');

const finish = (session: Session) => {
  userStore.initAccount(session);
};

const load = async () => {
  mode.value = 'loading';
  errorMessage.value = '';
  // 先尝试恢复已有会话
  try {
    const existing = await authApi.getAccountMe();
    finish(existing);
    return;
  } catch (error) {
    if (!isAPIError(error) || (error.status !== 401 && error.status !== 403)) {
      userStore.status = 'error';
      mode.value = 'error';
      errorMessage.value = '无法连接服务器，请检查网络后重试。';
      return;
    }
    userStore.status = 'anonymous';
  }

  mode.value = 'entry';
};

const enterAsGuest = async () => {
  if (!guestName.value || loading.value) return;
  loading.value = true;
  errorMessage.value = '';
  try {
    const session = await authApi.createGuestSession(guestName.value);
    finish(session);
  } catch (err) {
    errorMessage.value = '创建访客会话失败，请重试。';
    console.error('Guest session error:', err);
  } finally {
    loading.value = false;
  }
};

const loginAdmin = async () => {
  if (!adminUsername.value || !adminPassword.value || loading.value) return;
  loading.value = true;
  errorMessage.value = '';
  try {
    finish(await authApi.loginAccount(adminUsername.value, adminPassword.value));
  } catch {
    errorMessage.value = '管理员账号或密码无效。';
  } finally {
    loading.value = false;
  }
};

onMounted(load);
</script>
