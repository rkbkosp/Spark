const PERF_KEY = 'spark:perf';

export function isPerfEnabled() {
  return import.meta.env.DEV && window.localStorage?.getItem(PERF_KEY) === '1';
}

export function perfStart() {
  return performance.now();
}

export function perfEnd(label, startedAt, extra = {}) {
  if (!isPerfEnabled()) return;
  const durationMs = Number((performance.now() - startedAt).toFixed(2));
  console.debug('[perf]', label, { durationMs, ...extra });
}
