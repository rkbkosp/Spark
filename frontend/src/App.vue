<template>
  <n-config-provider :theme="darkTheme" :theme-overrides="themeOverrides">
    <div class="h-full">
      <RouterView />

      <button
        class="fixed right-4 bottom-4 z-50 border border-zinc-700 bg-zinc-900 text-zinc-100 rounded px-2 py-1 text-xs shadow-lg"
        @click="openSettings"
      >
        {{ t('nav.settings') }}
      </button>

      <n-drawer v-model:show="settingsVisible" :width="420" placement="right">
        <n-drawer-content :title="t('settings.title')">
          <div class="space-y-4">
            <div>
              <div class="text-xs text-zinc-500 mb-1">{{ t('settings.language') }}</div>
              <n-select v-model:value="language" :options="langOptions" @update:value="handleLanguageChange" />
            </div>

            <section class="rounded border border-zinc-800 bg-zinc-900/60 p-3 space-y-3">
              <div>
                <div class="text-sm font-medium text-zinc-100">{{ t('settings.text.title') }}</div>
                <div class="text-xs text-zinc-500 mt-1">{{ t('settings.text.desc') }}</div>
              </div>

              <n-radio-group v-model:value="settingsStore.settings.text.mode" name="text-mode">
                <n-space vertical size="small">
                  <n-radio value="volcengine">{{ t('settings.text.mode.volcengine') }}</n-radio>
                  <n-radio value="custom">{{ t('settings.text.mode.custom') }}</n-radio>
                </n-space>
              </n-radio-group>

              <n-input
                v-model:value="settingsStore.settings.text.model"
                :placeholder="t('settings.text.model.placeholder')"
              />

              <template v-if="settingsStore.settings.text.mode === 'volcengine'">
                <n-select
                  v-model:value="settingsStore.settings.text.volc_key_source"
                  :options="textVolcKeyOptions"
                />
                <n-input
                  v-if="settingsStore.settings.text.volc_key_source === 'manual'"
                  v-model:value="settingsStore.settings.text.volc_api_key"
                  type="password"
                  :placeholder="t('settings.text.volc_api_key.placeholder')"
                />
              </template>

              <template v-else>
                <n-select
                  v-model:value="settingsStore.settings.text.custom_interface"
                  :options="textCustomInterfaceOptions"
                />
                <n-input
                  v-model:value="settingsStore.settings.text.custom_base_url"
                  :placeholder="textBaseUrlPlaceholder"
                />
                <n-input
                  v-model:value="settingsStore.settings.text.custom_api_key"
                  type="password"
                  :placeholder="t('settings.text.custom_api_key.placeholder')"
                />
              </template>

              <div class="rounded border border-zinc-800 bg-zinc-950/50 p-3 space-y-2">
                <div class="flex items-center justify-between gap-3">
                  <div class="text-xs text-zinc-500">{{ t('settings.text.test.desc') }}</div>
                  <n-button size="small" secondary :loading="textTestLoading" @click="handleTestTextProcessing">
                    {{ t('settings.text.test.action') }}
                  </n-button>
                </div>

                <div v-if="textTestError" class="rounded border border-rose-500/40 bg-rose-500/10 px-3 py-2 text-xs text-rose-200 whitespace-pre-wrap">
                  {{ textTestError }}
                </div>

                <div
                  v-else-if="textTestResult"
                  class="rounded border px-3 py-2 space-y-2"
                  :class="textTestResult.matched ? 'border-emerald-500/40 bg-emerald-500/10' : 'border-amber-500/40 bg-amber-500/10'"
                >
                  <div class="flex items-center justify-between gap-3">
                    <div
                      class="text-xs font-medium"
                      :class="textTestResult.matched ? 'text-emerald-200' : 'text-amber-200'"
                    >
                      {{ textTestResult.matched ? t('settings.text.test.status.ok') : t('settings.text.test.status.unexpected') }}
                    </div>
                    <div class="text-xs text-zinc-400">{{ t('settings.text.test.elapsed', { ms: textTestResult.elapsed_ms }) }}</div>
                  </div>
                  <div class="text-xs text-zinc-300">
                    {{ t('settings.text.test.provider_model', { provider: formatTextProviderLabel(textTestResult.provider), model: textTestResult.model_id || '-' }) }}
                  </div>
                  <div class="grid grid-cols-1 gap-1 text-xs">
                    <div class="text-zinc-400">{{ t('settings.text.test.request', { text: textTestResult.request }) }}</div>
                    <div class="text-zinc-400">{{ t('settings.text.test.expected', { text: textTestResult.expected }) }}</div>
                    <div class="rounded bg-zinc-950/60 px-2 py-2 text-sm text-zinc-100 break-words whitespace-pre-wrap">{{ textTestResult.reply || '-' }}</div>
                  </div>
                </div>
              </div>
            </section>

            <section class="rounded border border-zinc-800 bg-zinc-900/60 p-3 space-y-2">
              <div class="text-sm font-medium text-zinc-100">{{ t('settings.image.title') }}</div>
              <div class="text-xs text-zinc-500">{{ t('settings.image.desc') }}</div>
              <n-input
                v-model:value="settingsStore.settings.image.api_key"
                type="password"
                :placeholder="t('settings.image.api_key.placeholder')"
              />
            </section>

            <section class="rounded border border-zinc-800 bg-zinc-900/60 p-3 space-y-2">
              <div class="text-sm font-medium text-zinc-100">{{ t('settings.video.title') }}</div>
              <div class="text-xs text-zinc-500">{{ t('settings.video.desc') }}</div>
              <n-input
                v-model:value="settingsStore.settings.video.api_key"
                type="password"
                :placeholder="t('settings.video.api_key.placeholder')"
              />
            </section>

            <div class="text-xs text-zinc-500">{{ t('settings.binding_hint') }}</div>

            <n-button type="primary" :loading="settingsStore.saving" @click="handleSaveSettings">
              {{ t('btn.save') }}
            </n-button>
          </div>
        </n-drawer-content>
      </n-drawer>
    </div>
  </n-config-provider>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { RouterView } from 'vue-router';
import {
  NButton,
  NConfigProvider,
  darkTheme,
  NDrawer,
  NDrawerContent,
  NInput,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
} from 'naive-ui';
import { getLanguage, setLanguage, t } from '@/i18n.js';
import { appMessage } from '@/confirm.js';
import { useAppSettingsStore } from '@/stores/appSettings';
import { cleanupTaskNotifications, setupTaskNotifications } from '@/taskNotifications.js';
import { themeOverrides } from '@/theme.js';

const settingsVisible = ref(false);
const language = ref(getLanguage());
const settingsStore = useAppSettingsStore();
const textTestLoading = ref(false);
const textTestResult = ref(null);
const textTestError = ref('');

const langOptions = [
  { label: 'English', value: 'en' },
  { label: '简体中文', value: 'zh' },
];

const textVolcKeyOptions = computed(() => [
  { label: t('settings.text.volc_key_source.image'), value: 'image' },
  { label: t('settings.text.volc_key_source.video'), value: 'video' },
  { label: t('settings.text.volc_key_source.manual'), value: 'manual' },
]);

const textCustomInterfaceOptions = computed(() => [
  { label: t('settings.text.custom_interface.openai'), value: 'openai_compatible' },
  { label: t('settings.text.custom_interface.claude'), value: 'claude' },
]);

const textBaseUrlPlaceholder = computed(() => (
  settingsStore.settings.text.custom_interface === 'claude'
    ? t('settings.text.custom_base_url.placeholder_claude')
    : t('settings.text.custom_base_url.placeholder_openai')
));

function handleLanguageChange(next) {
  setLanguage(next);
  window.location.reload();
}

function resetTextTestState() {
  textTestResult.value = null;
  textTestError.value = '';
}

function formatTextProviderLabel(provider) {
  const normalized = String(provider || '').trim().toLowerCase();
  if (normalized === 'openai_compatible') return t('settings.text.custom_interface.openai');
  if (normalized === 'claude') return t('settings.text.custom_interface.claude');
  if (normalized === 'ark_custom' || normalized === 'ark_default') return t('settings.text.mode.volcengine');
  return provider || '-';
}

async function loadSettingsSilently(force = false) {
  try {
    await settingsStore.loadSettings(force);
  } catch (err) {
    console.error('[settings] load failed', err);
  }
}

async function openSettings() {
  settingsVisible.value = true;
  await loadSettingsSilently(true);
  resetTextTestState();
}

async function handleSaveSettings() {
  try {
    await settingsStore.saveSettings();
    settingsVisible.value = false;
    appMessage.success(t('settings.saved'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('settings.save_failed')));
  }
}

async function handleTestTextProcessing() {
  textTestLoading.value = true;
  textTestError.value = '';
  textTestResult.value = null;
  try {
    const payload = JSON.parse(JSON.stringify(settingsStore.settings || {}));
    const result = await window.go.main.App.TestTextProcessing(payload);
    textTestResult.value = result || null;
    if (result?.matched) {
      appMessage.success(t('settings.text.test.toast.ok', { ms: result.elapsed_ms }));
    } else {
      appMessage.warning(t('settings.text.test.toast.unexpected'));
    }
  } catch (err) {
    textTestError.value = String(err?.message || err || t('settings.text.test.toast.failed'));
    appMessage.error(textTestError.value);
  } finally {
    textTestLoading.value = false;
  }
}

function handleOpenSettingsEvent() {
  openSettings();
}

watch(
  () => [
    settingsStore.settings.text.mode,
    settingsStore.settings.text.model,
    settingsStore.settings.text.volc_key_source,
    settingsStore.settings.text.volc_api_key,
    settingsStore.settings.text.custom_interface,
    settingsStore.settings.text.custom_base_url,
    settingsStore.settings.text.custom_api_key,
    settingsStore.settings.image.api_key,
    settingsStore.settings.video.api_key,
  ],
  () => {
    if (!textTestLoading.value) {
      resetTextTestState();
    }
  },
);

onMounted(() => {
  loadSettingsSilently();
  setupTaskNotifications();
  window.addEventListener('spark:open-settings', handleOpenSettingsEvent);
});

onUnmounted(() => {
  window.removeEventListener('spark:open-settings', handleOpenSettingsEvent);
  void cleanupTaskNotifications();
});
</script>
