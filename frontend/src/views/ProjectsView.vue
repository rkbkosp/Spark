<template>
  <div class="h-screen bg-zinc-950 text-zinc-100 p-6 overflow-auto">
    <div class="max-w-7xl mx-auto space-y-5">
      <div class="flex items-end justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold">{{ t('projects.title') }}</h1>
          <p class="text-sm text-zinc-400">{{ t('projects.subtitle') }}</p>
        </div>

        <div class="flex flex-wrap gap-3 items-end justify-end">
          <n-input v-model:value="draft.name" :placeholder="t('projects.create.placeholder')" class="w-56" />
          <div class="rounded border border-zinc-800 bg-zinc-900/70 px-3 py-2">
            <div class="mb-2 text-[11px] uppercase tracking-[0.18em] text-zinc-500">{{ t('projects.version') }}</div>
            <n-radio-group v-model:value="draft.version" name="project-version">
              <n-space size="large" wrap>
                <n-radio value="v2.0">{{ t('projects.version.v2') }}</n-radio>
                <n-radio value="v1.x">{{ t('projects.version.v1') }}</n-radio>
              </n-space>
            </n-radio-group>
          </div>
          <div class="rounded border border-zinc-800 bg-zinc-900/70 px-3 py-2">
            <div class="mb-2 text-[11px] uppercase tracking-[0.18em] text-zinc-500">{{ t('projects.ratio') }}</div>
            <n-select v-model:value="draft.ratio" :options="ratioOptions" class="w-28" />
          </div>
          <n-button type="primary" @click="createProject">{{ t('projects.create.btn') }}</n-button>
        </div>
      </div>

      <div v-if="error" class="panel-surface p-3 text-red-300 text-sm">{{ error }}</div>

      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-3">
        <article v-for="project in projects" :key="project.id" class="panel-surface p-4">
          <div class="flex justify-between items-start gap-3">
            <div>
              <h2 class="font-medium text-zinc-100">{{ project.name }}</h2>
              <p class="text-xs text-zinc-400">{{ t('projects.meta', { id: project.id, ratio: project.aspect_ratio || '16:9' }) }}</p>
            </div>
            <n-button text type="error" @click="removeProject(project.id)">{{ t('btn.delete') }}</n-button>
          </div>

          <div class="mt-4 flex justify-between items-center">
            <span class="text-xs text-zinc-500">{{ formatVersion(project.model_version) }}</span>
            <RouterLink :to="`/projects/${project.id}`" class="text-sm text-zinc-200 hover:text-zinc-50">
              {{ `${t('projects.open')} →` }}
            </RouterLink>
          </div>
        </article>
      </div>

      <section class="panel-surface p-4">
        <h2 class="text-sm font-medium text-zinc-200 mb-3">{{ t('projects.stats.title') }}</h2>
        <div class="grid grid-cols-2 xl:grid-cols-4 gap-3">
          <div class="rounded border border-zinc-800 bg-zinc-950/60 p-3">
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.total_videos') }}</p>
            <p class="text-xl font-semibold text-zinc-100">{{ formatCount(stats.total_videos) }}</p>
          </div>
          <div class="rounded border border-zinc-800 bg-zinc-950/60 p-3">
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.total_tokens') }}</p>
            <p class="text-xl font-semibold text-zinc-100">{{ formatCount(stats.total_token_usage) }}</p>
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.output_tokens') }}</p>
          </div>
          <div class="rounded border border-zinc-800 bg-zinc-950/60 p-3">
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.total_cost') }}</p>
            <p class="text-xl font-semibold text-amber-300">{{ formatCurrency(stats.total_cost) }}</p>
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.estimated') }}</p>
          </div>
          <div class="rounded border border-zinc-800 bg-zinc-950/60 p-3">
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.total_savings') }}</p>
            <p class="text-xl font-semibold text-emerald-300">{{ formatCurrency(stats.total_savings) }}</p>
            <p class="text-[11px] text-zinc-500">{{ t('projects.stats.vs_platform_price') }}</p>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { RouterLink } from 'vue-router';
import { onMounted, reactive, ref } from 'vue';
import { NButton, NInput, NRadio, NRadioGroup, NSelect, NSpace, useDialog, useMessage } from 'naive-ui';
import { confirmAction } from '@/confirm.js';
import { getLocaleTag, t } from '@/i18n.js';

const projects = ref([]);
const stats = ref({});
const error = ref('');
const dialog = useDialog();
const message = useMessage();

const draft = reactive({
  name: '',
  version: 'v2.0',
  ratio: '16:9',
});

const ratioOptions = [
  { label: '16:9', value: '16:9' },
  { label: '9:16', value: '9:16' },
  { label: '1:1', value: '1:1' },
  { label: '21:9', value: '21:9' },
];

const localeTag = getLocaleTag();

const countFormatter = new Intl.NumberFormat(localeTag, {
  maximumFractionDigits: 0,
});

const currencyFormatter = new Intl.NumberFormat(localeTag, {
  style: 'currency',
  currency: 'CNY',
  minimumFractionDigits: 4,
  maximumFractionDigits: 4,
});

function formatCount(value) {
  return countFormatter.format(Number(value || 0));
}

function formatCurrency(value) {
  return currencyFormatter.format(Number(value || 0));
}

function formatVersion(value) {
  return value === 'v2.0' ? t('projects.version.v2') : t('projects.version.v1');
}

async function loadProjects() {
  error.value = '';
  try {
    const data = await window.go.main.App.GetProjects();
    projects.value = data.projects || [];
    stats.value = data.stats || {};
  } catch (err) {
    error.value = String(err?.message || err || t('projects.load_failed'));
  }
}

async function createProject() {
  const name = draft.name.trim();
  if (!name) return;

  error.value = '';
  try {
    await window.go.main.App.CreateProject({
      name,
      model_version: draft.version,
      aspect_ratio: draft.ratio,
    });
    draft.name = '';
    await loadProjects();
  } catch (err) {
    error.value = String(err?.message || err || t('projects.create_failed'));
  }
}

async function removeProject(id) {
  const confirmed = await confirmAction(dialog, {
    title: t('btn.delete'),
    content: t('projects.delete_confirm'),
    positiveText: t('btn.delete'),
    negativeText: t('btn.cancel'),
  });
  if (!confirmed) return;

  error.value = '';
  try {
    await window.go.main.App.DeleteProject(id);
    await loadProjects();
    message.success(t('msg.project_deleted'));
  } catch (err) {
    error.value = String(err?.message || err || t('projects.delete_failed'));
  }
}

onMounted(loadProjects);
</script>
