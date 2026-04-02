import { h } from 'vue';
import { createDiscreteApi, darkTheme, NInput } from 'naive-ui';
import { themeOverrides } from '@/theme.js';
import { t } from '@/i18n.js';
import { ClipboardSetText } from '../wailsjs/runtime/runtime.js';

let cachedUi = null;

function getUi() {
  if (!cachedUi) {
    cachedUi = createDiscreteApi(
      ['dialog', 'message'],
      {
        configProviderProps: {
          theme: darkTheme,
          themeOverrides,
        },
      },
    );
  }
  return cachedUi;
}

export function getDialogApi() {
  return getUi().dialog;
}

function normalizeMessageText(value) {
  if (value instanceof Error) {
    return String(value.message || value);
  }
  return String(value || '').trim();
}

async function copyText(text) {
  const value = String(text || '');
  if (!value) return false;
  try {
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(value);
      return true;
    }
  } catch {
    // Fall through to the Wails runtime clipboard API.
  }

  try {
    await ClipboardSetText(value);
    return true;
  } catch {
    return false;
  }
}

function showErrorDialog(message) {
  const text = normalizeMessageText(message);
  if (!text) return;

  const dialog = getDialogApi();
  dialog.create({
    title: t('error.dialog_title'),
    positiveText: t('btn.copy'),
    negativeText: t('btn.close'),
    maskClosable: true,
    closeOnEsc: true,
    content: () => h('div', { class: 'space-y-3' }, [
      h('div', { class: 'text-sm text-zinc-300 whitespace-pre-wrap' }, t('error.dialog_hint')),
      h(NInput, {
        value: text,
        type: 'textarea',
        readonly: true,
        autosize: { minRows: 6, maxRows: 14 },
      }),
    ]),
    onPositiveClick: async () => {
      const copied = await copyText(text);
      if (copied) {
        getUi().message.success(t('msg.error_copied'));
      } else {
        getUi().message.error(t('msg.copy_failed'));
      }
      return true;
    },
  });
}

export const appMessage = new Proxy({}, {
  get(_target, prop) {
    if (prop === 'error') {
      return (value) => showErrorDialog(value);
    }
    return getUi().message[prop];
  },
});

export function openSettingsPanel() {
  window.dispatchEvent(new CustomEvent('spark:open-settings'));
}

function normalizeDialogArgs(dialogOrOptions, maybeOptions) {
  if (maybeOptions) return maybeOptions;
  return dialogOrOptions;
}

function resolveDialog(dialogOrOptions, maybeOptions) {
  if (maybeOptions && dialogOrOptions) return dialogOrOptions;
  return getDialogApi();
}

export function confirmAction(dialogOrOptions, maybeOptions) {
  const dialog = resolveDialog(dialogOrOptions, maybeOptions);
  const options = normalizeDialogArgs(dialogOrOptions, maybeOptions);
  const {
    title,
    content,
    positiveText,
    negativeText,
    type = 'warning',
  } = options;

  return new Promise((resolve) => {
    let settled = false;
    const finish = (value) => {
      if (settled) return;
      settled = true;
      resolve(value);
    };

    dialog[type]({
      title,
      content,
      positiveText,
      negativeText,
      maskClosable: false,
      closeOnEsc: true,
      onPositiveClick: () => finish(true),
      onNegativeClick: () => finish(false),
      onClose: () => finish(false),
    });
  });
}

export function alertAction(options) {
  const dialog = getDialogApi();
  const {
    title,
    content,
    positiveText = 'OK',
    type = 'error',
  } = options;

  return new Promise((resolve) => {
    let settled = false;
    const finish = () => {
      if (settled) return;
      settled = true;
      resolve();
    };

    dialog[type]({
      title,
      content,
      positiveText,
      maskClosable: false,
      closeOnEsc: true,
      onPositiveClick: finish,
      onClose: finish,
    });
  });
}

export function promptAction(options) {
  const dialog = getDialogApi();
  const {
    title,
    content,
    placeholder = '',
    defaultValue = '',
    positiveText = 'OK',
    negativeText = 'Cancel',
    inputType = 'text',
    validator,
  } = options;

  return new Promise((resolve) => {
    let settled = false;
    let value = defaultValue;
    const inputClass = `spark-dialog-input-${Date.now()}`;

    const finish = (nextValue) => {
      if (settled) return;
      settled = true;
      resolve(nextValue);
    };

    dialog.create({
      title,
      positiveText,
      negativeText,
      maskClosable: false,
      closeOnEsc: true,
      onAfterEnter: () => {
        requestAnimationFrame(() => {
          document.querySelector(`.${inputClass} input, .${inputClass} textarea`)?.focus();
        });
      },
      content: () => h('div', { class: 'space-y-3' }, [
        content ? h('div', { class: 'text-sm text-zinc-300 whitespace-pre-wrap' }, content) : null,
        h(NInput, {
          value,
          type: inputType,
          placeholder,
          class: inputClass,
          autofocus: true,
          onUpdateValue: (nextValue) => {
            value = nextValue;
          },
          onKeydown: (event) => {
            if (event.key === 'Enter' && inputType !== 'textarea') {
              event.preventDefault();
            }
          },
        }),
      ]),
      onPositiveClick: () => {
        if (typeof validator === 'function') {
          const validationMessage = validator(value);
          if (validationMessage) {
            appMessage.error(validationMessage);
            return false;
          }
        }
        finish(value);
        return true;
      },
      onNegativeClick: () => finish(null),
      onClose: () => finish(null),
    });
  });
}
