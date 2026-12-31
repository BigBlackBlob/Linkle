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
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="h-8 rounded-full border border-outline-variant bg-surface-container px-2.5 text-[11px] font-semibold text-on-surface-variant transition-colors hover:bg-surface-container-high hover:text-on-surface"
            :aria-label="t('settings.language')"
            :title="t('settings.language')"
            @click="uiStore.setLocale(uiStore.locale === 'zh' ? 'en' : 'zh')"
          >
            {{ uiStore.locale === 'zh' ? 'EN' : '中文' }}
          </button>
          <button
            type="button"
            class="flex h-9 w-9 items-center justify-center rounded-full text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            :aria-label="t('settings.toggleTheme')"
            :title="t('settings.toggleTheme')"
            @click="uiStore.toggleDarkMode"
          >
            <span class="material-symbols-outlined text-[20px]">{{ uiStore.isDarkMode ? 'light_mode' : 'dark_mode' }}</span>
          </button>
        </div>
      </div>
      <template v-if="mode === 'loading'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">Linkle</h1>
        <p class="mt-2 text-sm text-on-surface-variant">{{ t('auth.entry.restoring') }}</p>
      </template>

      <template v-else-if="mode === 'entry'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">{{ t('auth.entry.welcome') }}</h1>
        <p class="mt-1.5 text-sm leading-relaxed text-on-surface-variant">{{ t('auth.entry.chooseMethod') }}</p>
        <div class="mt-6 space-y-2.5">
          <button type="button" class="m3-filled-btn min-h-[44px] w-full px-5 text-sm" @click="mode = 'guest'">
            {{ t('auth.entry.guestButton') }}
          </button>
          <button type="button" class="m3-outlined-btn min-h-[44px] w-full px-5 text-sm" @click="mode = 'admin'">
            {{ t('auth.entry.adminButton') }}
          </button>
        </div>
      </template>

      <template v-else-if="mode === 'error'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">{{ t('auth.entry.unableTitle') }}</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">{{ t('auth.entry.unableDesc') }}</p>
      </template>

      <!-- Guest Mode -->
      <template v-else-if="mode === 'guest'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">{{ t('auth.entry.welcome') }}</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">{{ t('auth.entry.guestSubtitle') }}</p>
        <form class="mt-6 space-y-3.5" @submit.prevent="enterAsGuest">
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="guest-name">{{ t('auth.entry.nicknameLabel') }}</label>
            <input id="guest-name" v-model.trim="guestName" autofocus maxlength="32" autocomplete="nickname"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface placeholder:text-on-surface-variant outline-none transition-colors focus:border-primary"
              :placeholder="t('auth.entry.nicknamePlaceholder')" />
          </div>
          <button class="m3-filled-btn min-h-[44px] w-full px-5 text-sm"
            :disabled="loading || !guestName">
            {{ loading ? t('auth.entry.entering') : t('auth.entry.enterNow') }}
          </button>
          <button type="button" class="w-full rounded-full py-2 text-sm font-medium text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            @click="mode = 'entry'">
            {{ t('auth.entry.backToEntry') }}
          </button>
        </form>
      </template>

      <!-- Admin Sign-in Mode -->
      <template v-else-if="mode === 'admin'">
        <h1 class="text-xl font-semibold tracking-tight text-on-surface">{{ t('auth.entry.adminTitle') }}</h1>
        <p class="mt-1.5 text-sm text-on-surface-variant">{{ t('auth.entry.adminSubtitle') }}</p>
        <form class="mt-6 space-y-3.5" @submit.prevent="loginAdmin">
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="admin-username">{{ t('auth.entry.adminUsernameLabel') }}</label>
            <input id="admin-username" v-model.trim="adminUsername" autocomplete="username"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface outline-none transition-colors focus:border-primary" />
          </div>
          <div class="space-y-1.5">
            <label class="block text-xs font-medium text-on-surface-variant" for="admin-password">{{ t('auth.entry.adminPasswordLabel') }}</label>
            <input id="admin-password" v-model="adminPassword" type="password" autocomplete="current-password"
              class="w-full rounded-xl border border-outline-variant bg-surface-container-high px-3.5 py-2.5 text-sm text-on-surface outline-none transition-colors focus:border-primary" />
          </div>
          <button class="m3-tonal-btn min-h-[44px] w-full px-5 text-sm disabled:opacity-45"
            :disabled="loading || !adminUsername || !adminPassword">
            {{ loading ? t('auth.entry.signingIn') : t('auth.entry.adminButton') }}
          </button>
          <button type="button" class="w-full rounded-full py-2 text-sm font-medium text-on-surface-variant transition-colors hover:bg-[var(--m3-state-hover)] hover:text-on-surface"
            @click="mode = 'entry'">
            {{ t('auth.entry.backToEntry') }}
          </button>
        </form>
      </template>

      <p v-if="errorMessage" class="mt-4 rounded-xl bg-[var(--error-soft-bg)] px-3.5 py-2.5 text-sm text-[var(--error-soft-text)]" role="alert">{{ errorMessage }}</p>
      <button v-if="mode === 'error'" type="button" class="m3-tonal-btn mt-4 min-h-[44px] w-full px-5 text-sm" @click="load">
        {{ t('common.retry') }}
      </button>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { authApi } from '../api/auth';
import { useUserStore } from '../stores/user';
import { useUiStore } from '../stores/ui';
import type { Session } from '../contracts/generated/models';
import { isAPIError } from '../transport/errors';

const { t } = useI18n();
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
  try {
    const existing = await authApi.getAccountMe();
    finish(existing);
    return;
  } catch (error) {
    if (!isAPIError(error) || (error.status !== 401 && error.status !== 403)) {
      userStore.status = 'error';
      mode.value = 'error';
      errorMessage.value = t('auth.entry.networkError');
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
    errorMessage.value = t('auth.entry.guestFailed');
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
    errorMessage.value = t('auth.entry.adminInvalid');
  } finally {
    loading.value = false;
  }
};

onMounted(load);
</script>
