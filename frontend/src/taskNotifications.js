import { t } from '@/i18n.js';

let listenersBound = false;
let appFocused = true;
let notificationsReadyPromise = null;
let notificationsAvailablePromise = null;

const handledTerminalStates = new Map();

function normalize(value) {
  return String(value || '').trim().toLowerCase();
}

function getRuntimeNotificationMethod(name) {
  if (typeof window === 'undefined') {
    return null;
  }
  const candidate = window.runtime?.[name];
  return typeof candidate === 'function' ? candidate.bind(window.runtime) : null;
}

function canUseBrowserNotifications() {
  return typeof Notification !== 'undefined';
}

function refreshFocusState() {
  if (typeof document === 'undefined') {
    appFocused = true;
    return;
  }
  appFocused = !document.hidden && document.hasFocus();
}

function handleFocusChange() {
  refreshFocusState();
}

function bindFocusListeners() {
  if (listenersBound || typeof window === 'undefined' || typeof document === 'undefined') {
    return;
  }

  refreshFocusState();
  window.addEventListener('focus', handleFocusChange);
  window.addEventListener('blur', handleFocusChange);
  document.addEventListener('visibilitychange', handleFocusChange);
  listenersBound = true;
}

function getTerminalState(take) {
  const status = normalize(take?.status);
  const downloadStatus = normalize(take?.download_status);

  if (!status || status === 'idle' || status === 'queued' || status === 'running') {
    return '';
  }

  if (status === 'failed' || status === 'canceled') {
    return status;
  }

  if (status === 'succeeded' || status === 'completed') {
    if (downloadStatus === 'failed') {
      return 'download_failed';
    }
    if (!downloadStatus || downloadStatus === 'completed') {
      return 'ready';
    }
  }

  return '';
}

function getTerminalSignature(take) {
  const terminalState = getTerminalState(take);
  if (!terminalState) return '';
  return [
    terminalState,
    normalize(take?.status),
    normalize(take?.download_status),
    String(take?.task_id || ''),
  ].join(':');
}

function formatShotLabel(take) {
  return t('shot.default_title', { id: take?.storyboard_id || '-' });
}

function formatTakeLabel(take) {
  return t('take.default_title', { id: take?.id || '-' });
}

function buildNotificationBody(take) {
  const shot = formatShotLabel(take);
  const takeLabel = formatTakeLabel(take);
  const terminalState = getTerminalState(take);

  if (terminalState === 'ready') {
    return t('notify.take.ready', { shot, take: takeLabel });
  }
  if (terminalState === 'download_failed') {
    return t('notify.take.download_failed', { shot, take: takeLabel });
  }
  if (terminalState === 'canceled') {
    return t('notify.take.canceled', { shot, take: takeLabel });
  }
  return t('notify.take.failed', { shot, take: takeLabel });
}

async function notificationsAvailable() {
  if (!notificationsAvailablePromise) {
    notificationsAvailablePromise = (async () => {
      const runtimeIsAvailable = getRuntimeNotificationMethod('IsNotificationAvailable');
      if (runtimeIsAvailable) {
        try {
          return !!(await runtimeIsAvailable());
        } catch {
          return false;
        }
      }
      return canUseBrowserNotifications();
    })();
  }
  return notificationsAvailablePromise;
}

async function ensureNotificationsReady() {
  bindFocusListeners();
  if (notificationsReadyPromise) {
    return notificationsReadyPromise;
  }

  notificationsReadyPromise = (async () => {
    const available = await notificationsAvailable();
    if (!available) {
      return false;
    }

    const initializeNotifications = getRuntimeNotificationMethod('InitializeNotifications');
    if (!initializeNotifications) {
      return true;
    }

    try {
      await initializeNotifications();
      return true;
    } catch (err) {
      console.warn('[notify] initialize failed', err);
      return false;
    }
  })();

  return notificationsReadyPromise;
}

async function ensureNotificationPermission() {
  const ready = await ensureNotificationsReady();
  if (!ready) {
    return false;
  }

  const checkNotificationAuthorization = getRuntimeNotificationMethod('CheckNotificationAuthorization');
  const requestNotificationAuthorization = getRuntimeNotificationMethod('RequestNotificationAuthorization');

  try {
    if (checkNotificationAuthorization) {
      const authorized = await checkNotificationAuthorization();
      if (authorized) {
        return true;
      }
      if (requestNotificationAuthorization) {
        return !!(await requestNotificationAuthorization());
      }
    } else if (canUseBrowserNotifications()) {
      if (Notification.permission === 'granted') {
        return true;
      }
      if (Notification.permission === 'denied') {
        return false;
      }
      return (await Notification.requestPermission()) === 'granted';
    }
  } catch {
    return false;
  }

  return true;
}

export function setupTaskNotifications() {
  bindFocusListeners();
  void ensureNotificationsReady();
}

async function sendBackgroundNotification(options = {}) {
  bindFocusListeners();
  if (appFocused) {
    return false;
  }

  const body = String(options.body || '').trim();
  if (!body) {
    return false;
  }

  const permitted = await ensureNotificationPermission();
  if (!permitted) {
    return false;
  }

  const sendNotification = getRuntimeNotificationMethod('SendNotification');

  try {
    if (sendNotification) {
      await sendNotification({
        id: options.id || `spark-notify-${Date.now()}`,
        title: options.title || t('notify.title'),
        subtitle: options.subtitle || undefined,
        body,
        data: options.data || {},
      });
    } else if (canUseBrowserNotifications()) {
      const title = options.subtitle
        ? `${options.title || t('notify.title')} · ${options.subtitle}`
        : (options.title || t('notify.title'));
      new Notification(title, {
        body,
        tag: options.id || `spark-notify-${Date.now()}`,
        data: options.data || {},
      });
    } else {
      return false;
    }
    return true;
  } catch (err) {
    console.warn('[notify] send failed', err);
    return false;
  }
}

export async function cleanupTaskNotifications() {
  if (listenersBound && typeof window !== 'undefined' && typeof document !== 'undefined') {
    window.removeEventListener('focus', handleFocusChange);
    window.removeEventListener('blur', handleFocusChange);
    document.removeEventListener('visibilitychange', handleFocusChange);
  }

  listenersBound = false;
  handledTerminalStates.clear();
  refreshFocusState();

  if (notificationsReadyPromise) {
    const cleanupNotifications = getRuntimeNotificationMethod('CleanupNotifications');
    try {
      if (cleanupNotifications) {
        await cleanupNotifications();
      }
    } catch (err) {
      console.warn('[notify] cleanup failed', err);
    }
  }

  notificationsReadyPromise = null;
  notificationsAvailablePromise = null;
}

export async function maybeNotifyTakeStatusChange(previousTake, nextTake, context = {}) {
  bindFocusListeners();

  const takeId = Number(nextTake?.id || previousTake?.id || 0);
  if (!takeId) {
    return;
  }

  const nextSignature = getTerminalSignature(nextTake);
  if (!nextSignature) {
    handledTerminalStates.delete(takeId);
    return;
  }

  if (handledTerminalStates.get(takeId) === nextSignature) {
    return;
  }

  const previousSignature = getTerminalSignature(previousTake);
  if (previousSignature === nextSignature) {
    return;
  }

  handledTerminalStates.set(takeId, nextSignature);
  await sendBackgroundNotification({
    id: `spark-take-${takeId}-${Date.now()}`,
    subtitle: context.projectName || undefined,
    body: buildNotificationBody(nextTake),
    data: {
      takeId,
      storyboardId: Number(nextTake?.storyboard_id || 0),
    },
  });
}

export async function notifyBackgroundAction(options = {}) {
  return sendBackgroundNotification(options);
}
