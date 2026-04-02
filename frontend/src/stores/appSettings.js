import { defineStore } from 'pinia';

function defaultSettings() {
  return {
    text: {
      mode: 'volcengine',
      model: '',
      volc_key_source: 'image',
      volc_api_key: '',
      custom_interface: 'openai_compatible',
      custom_base_url: '',
      custom_api_key: '',
    },
    image: {
      api_key: '',
    },
    video: {
      api_key: '',
    },
  };
}

function normalizeSettings(source = {}) {
  const base = defaultSettings();
  return {
    text: {
      ...base.text,
      ...(source.text || {}),
    },
    image: {
      ...base.image,
      ...(source.image || {}),
    },
    video: {
      ...base.video,
      ...(source.video || {}),
    },
  };
}

export const useAppSettingsStore = defineStore('appSettings', {
  state: () => ({
    settings: defaultSettings(),
    loading: false,
    saving: false,
    loaded: false,
    error: '',
  }),

  actions: {
    applySettings(source) {
      this.settings = normalizeSettings(source);
      this.loaded = true;
      this.error = '';
      return this.settings;
    },

    async loadSettings(force = false) {
      if (this.loading) return this.settings;
      if (this.loaded && !force) return this.settings;

      this.loading = true;
      this.error = '';
      try {
        const data = await window.go.main.App.GetAppSettings();
        return this.applySettings(data || {});
      } catch (err) {
        this.error = String(err?.message || err || 'Failed to load settings');
        throw err;
      } finally {
        this.loading = false;
      }
    },

    async saveSettings() {
      this.saving = true;
      this.error = '';
      try {
        await window.go.main.App.UpdateAppSettings(this.settings);
        return await this.loadSettings(true);
      } catch (err) {
        this.error = String(err?.message || err || 'Failed to save settings');
        throw err;
      } finally {
        this.saving = false;
      }
    },
  },
});
