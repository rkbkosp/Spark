<template>
  <n-config-provider :theme="darkTheme" :theme-overrides="themeOverrides">
    <n-message-provider>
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
    </n-message-provider>
  </n-config-provider>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { RouterView } from 'vue-router';
import {
  NButton,
  NConfigProvider,
  createDiscreteApi,
  darkTheme,
  NDrawer,
  NDrawerContent,
  NInput,
  NMessageProvider,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
} from 'naive-ui';
import { getLanguage, setLanguage, t } from '@/i18n.js';
import { useAppSettingsStore } from '@/stores/appSettings';

const settingsVisible = ref(false);
const language = ref(getLanguage());
const settingsStore = useAppSettingsStore();
const { message } = createDiscreteApi(['message']);

const themeOverrides = {
  common: {
    primaryColor: '#a1a1aa',
    primaryColorHover: '#d4d4d8',
    primaryColorPressed: '#71717a',
    textColorBase: '#f4f4f5',
    bodyColor: '#09090b',
    cardColor: '#18181b',
    borderColor: '#27272a',
    inputColor: '#18181b',
  },
  Input: {
    color: '#18181b',
    colorFocus: '#18181b',
    textColor: '#f4f4f5',
    placeholderColor: '#71717a',
    border: '1px solid #3f3f46',
    borderHover: '1px solid #52525b',
    borderFocus: '1px solid #a1a1aa',
  },
  Select: {
    peers: {
      InternalSelection: {
        color: '#18181b',
        textColor: '#f4f4f5',
        placeholderColor: '#71717a',
        border: '1px solid #3f3f46',
        borderHover: '1px solid #52525b',
        borderFocus: '1px solid #a1a1aa',
      },
    },
  },
  Tabs: {
    tabTextColorActiveLine: '#f4f4f5',
    tabTextColorHoverLine: '#d4d4d8',
    tabTextColorLine: '#a1a1aa',
    barColor: '#a1a1aa',
  },
};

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
}

async function handleSaveSettings() {
  try {
    await settingsStore.saveSettings();
    settingsVisible.value = false;
    message.success(t('settings.saved'));
  } catch (err) {
    message.error(String(err?.message || err || t('settings.save_failed')));
  }
}

function handleOpenSettingsEvent() {
  openSettings();
}

onMounted(() => {
  loadSettingsSilently();
  window.addEventListener('spark:open-settings', handleOpenSettingsEvent);
});

onUnmounted(() => {
  window.removeEventListener('spark:open-settings', handleOpenSettingsEvent);
});
</script>
