import { defineStore } from 'pinia';
import { t } from '@/i18n.js';
import { maybeNotifyTakeStatusChange, notifyBackgroundAction } from '@/taskNotifications.js';
import { EventsOff, EventsOn } from '../../wailsjs/runtime/runtime.js';
import { perfEnd, perfStart } from '@/perf.js';

const TAKE_UPDATED_EVENT = 'spark:take-updated';

function takeNeedsPolling(take) {
  const status = String(take?.status || '').toLowerCase();
  const downloadStatus = String(take?.download_status || '').toLowerCase();
  if (status === 'running' || status === 'queued') return true;
  return status === 'succeeded' && (downloadStatus === 'pending' || downloadStatus === 'downloading');
}

function compareByCreatedAt(a, b) {
  const aTime = new Date(a?.created_at || 0).getTime();
  const bTime = new Date(b?.created_at || 0).getTime();
  if (aTime !== bTime) return aTime - bTime;
  return Number(a?.id || 0) - Number(b?.id || 0);
}

function pickActiveTake(shot) {
  const takes = [...(shot?.takes || [])].sort(compareByCreatedAt);
  for (let index = takes.length - 1; index >= 0; index -= 1) {
    if (takes[index]?.is_good) return takes[index];
  }
  return takes[takes.length - 1] || null;
}

function formatProjectName(project) {
  const projectName = String(project?.name || '').trim();
  return projectName || t('notify.project.fallback');
}

function formatAssetLabel(catalog) {
  const assetName = String(catalog?.name || '').trim();
  const assetCode = String(catalog?.asset_code || '').trim();
  return assetName || assetCode || t('catalog.frames');
}

function formatShotLabel(shot) {
  const shotNo = String(shot?.shot_no || '').trim();
  if (shotNo) {
    return shotNo;
  }
  return t('shot.default_title', { id: shot?.id || '-' });
}

export const useWorkspaceStore = defineStore('workspace', {
  state: () => ({
    projectId: null,
    project: null,
    models: [],
    audioSupportedModels: [],
    storyboards: [],
    storyboardById: {},
    assetCatalogs: [],
    catalogById: {},
    takeById: {},
    selectedShotId: null,
    selectedTakeByShot: {},
    loading: false,
    error: '',
    pollTimer: null,
    takeEventsBound: false,
    projectVersion: 'v1.x',
    decomposeText: '',
    imageModelDefault: '',
    replaceExistingOnDecompose: true,
  }),

  getters: {
    selectedShot(state) {
      return state.storyboardById[state.selectedShotId] || null;
    },
    selectedTake(state) {
      const shot = state.storyboardById[state.selectedShotId];
      if (!shot) return null;
      const selectedTakeId = state.selectedTakeByShot[shot.id];
      if (selectedTakeId) {
        const specific = state.takeById[selectedTakeId];
        if (specific && Number(specific.storyboard_id) === Number(shot.id)) return specific;
      }
      return shot.active_take || shot.takes?.[shot.takes.length - 1] || null;
    },
    runningTakeIds(state) {
      const ids = [];
      (state.storyboards || []).forEach((shot) => {
        (shot.takes || []).forEach((take) => {
          if (takeNeedsPolling(take)) ids.push(take.id);
        });
      });
      return ids;
    },
  },

  actions: {
    selectShot(shotId) {
      this.selectedShotId = shotId;
    },

    selectTake(shotId, takeId) {
      this.selectedTakeByShot = {
        ...this.selectedTakeByShot,
        [shotId]: takeId,
      };
    },

    rebuildIndexes() {
      const storyboardById = {};
      const catalogById = {};
      const takeById = {};

      (this.storyboards || []).forEach((shot) => {
        storyboardById[shot.id] = shot;
        (shot.takes || []).forEach((take) => {
          takeById[take.id] = take;
        });
      });

      (this.assetCatalogs || []).forEach((catalog) => {
        catalogById[catalog.id] = catalog;
      });

      this.storyboardById = storyboardById;
      this.catalogById = catalogById;
      this.takeById = takeById;
    },

    ensureTakeEvents() {
      if (this.takeEventsBound) return;
      EventsOn(TAKE_UPDATED_EVENT, (payload) => {
        if (!payload || Number(payload.storyboard_id || 0) === 0) return;
        this.applyTakeResponse(payload);
      });
      this.takeEventsBound = true;
    },

    applyTakePatch(takeId, patch) {
      const targetTakeId = Number(takeId);
      if (!targetTakeId) return;

      const existingTake = this.takeById[targetTakeId];
      if (!existingTake) return;

      const shot = this.storyboardById[existingTake.storyboard_id];
      if (!shot) return;

      const takes = shot.takes || [];
      const index = takes.findIndex((take) => Number(take.id) === targetTakeId);
      if (index === -1) return;

      const updatedTake = { ...takes[index], ...patch };
      shot.takes.splice(index, 1, updatedTake);
      shot.active_take = pickActiveTake(shot);
      this.rebuildIndexes();
      void maybeNotifyTakeStatusChange(existingTake, updatedTake, {
        projectName: this.project?.name || '',
      });
    },

    applyTakeResponse(take) {
      const storyboardId = Number(take?.storyboard_id || 0);
      if (!storyboardId) return;

      const shot = this.storyboardById[storyboardId];
      if (!shot) return;

      if (!Array.isArray(shot.takes)) {
        shot.takes = [];
      }

      const nextTake = { ...take };
      const existingIndex = shot.takes.findIndex((item) => Number(item.id) === Number(nextTake.id));
      if (existingIndex >= 0) {
        const previousTake = shot.takes[existingIndex];
        const mergedTake = {
          ...previousTake,
          ...nextTake,
        };
        shot.takes.splice(existingIndex, 1, mergedTake);
        void maybeNotifyTakeStatusChange(previousTake, mergedTake, {
          projectName: this.project?.name || '',
        });
      } else {
        shot.takes.push(nextTake);
        shot.takes.sort(compareByCreatedAt);
      }

      shot.active_take = pickActiveTake(shot);
      this.rebuildIndexes();

      if (!this.selectedTakeByShot[storyboardId] && shot.active_take?.id) {
        this.selectTake(storyboardId, shot.active_take.id);
      }
    },

    async refreshTake(takeId) {
      const take = await window.go.main.App.GetTake(Number(takeId));
      this.applyTakeResponse(take);
      return take;
    },

    async loadTakeVersions(storyboardId) {
      const shot = this.storyboardById[Number(storyboardId)];
      if (!shot) return [];
      const takes = await window.go.main.App.ListTakes(Number(storyboardId));
      shot.takes = takes || [];
      shot.take_count = Math.max(Number(shot.take_count || 0), shot.takes.length);
      shot.active_take = pickActiveTake(shot);
      this.rebuildIndexes();
      return shot.takes;
    },

    async loadShotFrameVersions(storyboardId, frameType) {
      const shot = this.storyboardById[Number(storyboardId)];
      if (!shot) return [];
      const frames = await window.go.main.App.ListShotFrames(Number(storyboardId), frameType);
      if (frameType === 'start') {
        shot.start_frames = frames || [];
        shot.start_frame_count = Math.max(Number(shot.start_frame_count || 0), shot.start_frames.length);
        shot.active_start_frame = shot.start_frames.find((item) => item.is_good) || shot.start_frames[shot.start_frames.length - 1] || null;
      } else {
        shot.end_frames = frames || [];
        shot.end_frame_count = Math.max(Number(shot.end_frame_count || 0), shot.end_frames.length);
        shot.active_end_frame = shot.end_frames.find((item) => item.is_good) || shot.end_frames[shot.end_frames.length - 1] || null;
      }
      this.rebuildIndexes();
      return frames || [];
    },

    async loadAssetVersions(catalogId) {
      const catalog = this.catalogById[Number(catalogId)];
      if (!catalog) return [];
      const versions = await window.go.main.App.ListAssetVersions(Number(catalogId));
      catalog.versions = versions || [];
      catalog.version_count = Math.max(Number(catalog.version_count || 0), catalog.versions.length);
      catalog.active = catalog.versions.find((item) => item.is_good) || catalog.versions[catalog.versions.length - 1] || null;
      this.rebuildIndexes();
      return catalog.versions;
    },

    async fetchWorkspace(projectId, options = {}) {
      const preserveSelection = options.preserveSelection ?? true;
      const perfToken = perfStart();
      this.loading = true;
      this.error = '';
      if (projectId) this.projectId = Number(projectId);

      try {
        const ws = await window.go.main.App.GetV1Workspace(this.projectId);
        this.project = ws.project || null;
        this.projectVersion = ws.project?.model_version || 'v1.x';
        this.models = ws.models || [];
        this.audioSupportedModels = ws.audio_supported_models || [];
        this.storyboards = ws.storyboards || [];
        this.assetCatalogs = ws.asset_catalogs || [];
        this.imageModelDefault = ws.image_model_default || '';
        this.rebuildIndexes();

        const shotIds = this.storyboards.map((shot) => shot.id);
        if (!preserveSelection || !shotIds.includes(this.selectedShotId)) {
          this.selectedShotId = shotIds[0] || null;
        }

        const nextMap = {};
        this.storyboards.forEach((shot) => {
          const prev = this.selectedTakeByShot[shot.id];
          const exists = (shot.takes || []).some((take) => take.id === prev);
          const fallback = shot.active_take?.id || shot.takes?.[shot.takes.length - 1]?.id || null;
          if (exists) nextMap[shot.id] = prev;
          else if (fallback) nextMap[shot.id] = fallback;
        });
        this.selectedTakeByShot = nextMap;
        this.ensureTakeEvents();
        perfEnd('workspace.fetch', perfToken, {
          projectId: this.projectId,
          shots: this.storyboards.length,
          payloadBytes: JSON.stringify(ws).length,
        });
      } catch (err) {
        this.error = String(err?.message || err || t('workspace.load_failed'));
      } finally {
        this.loading = false;
      }
    },

    async fetchProjectMeta(projectId) {
      const data = await window.go.main.App.GetProject(Number(projectId));
      this.projectVersion = data?.project?.model_version || 'v1.x';
      return data;
    },

    async refreshWorkspace(preserveSelection = true) {
      await this.fetchWorkspace(this.projectId, { preserveSelection });
    },

    async selectStoryboardSourceFile() {
      const result = await window.go.main.App.SelectStoryboardSourceFile();
      if (result?.content) this.decomposeText = result.content;
      return result;
    },

    async decomposeStoryboard(settingsOverride = null) {
      const sourceText = (this.decomposeText || '').trim();
      if (!sourceText) throw new Error(t('workspace.source_required'));
      const perfToken = perfStart();
      const projectName = formatProjectName(this.project);

      try {
        await window.go.main.App.DecomposeStoryboardWithLLM({
          project_id: this.projectId,
          source_text: sourceText,
          replace_existing: !!this.replaceExistingOnDecompose,
          settings: settingsOverride || undefined,
        });
        await this.refreshWorkspace(false);
        perfEnd('storyboard.decompose', perfToken, {
          projectId: this.projectId,
        });
        void notifyBackgroundAction({
          id: `spark-decompose-success-${this.projectId}-${Date.now()}`,
          subtitle: projectName,
          body: t('notify.decompose.ready', { project: projectName }),
          data: {
            projectId: Number(this.projectId || 0),
            type: 'decompose',
          },
        });
      } catch (err) {
        void notifyBackgroundAction({
          id: `spark-decompose-failed-${this.projectId}-${Date.now()}`,
          subtitle: projectName,
          body: t('notify.decompose.failed', { project: projectName }),
          data: {
            projectId: Number(this.projectId || 0),
            type: 'decompose',
          },
        });
        throw err;
      }
    },

    async createShot(afterStoryboardId = 0) {
      const newShotId = await window.go.main.App.CreateV1Shot({
        project_id: this.projectId,
        after_storyboard_id: afterStoryboardId,
      });
      await this.refreshWorkspace(true);
      this.selectedShotId = Number(newShotId);
      return newShotId;
    },

    async saveShotMetadata(payload) {
      await window.go.main.App.UpdateShotMetadata(payload);
      await this.refreshWorkspace(true);
    },

    async deleteShot(storyboardId) {
      await window.go.main.App.DeleteV1Shot(Number(storyboardId));
      await this.refreshWorkspace(true);
    },

    async mergeShot(storyboardId) {
      await window.go.main.App.MergeShotWithNext(Number(storyboardId));
      await this.refreshWorkspace(true);
    },

    async splitShot(storyboardId, secondContent) {
      await window.go.main.App.SplitShot({
        storyboard_id: Number(storyboardId),
        first_content: '',
        second_content: secondContent,
      });
      await this.refreshWorkspace(true);
    },

    async updateAssetCatalog(catalogId, name, prompt) {
      await window.go.main.App.UpdateAssetCatalog({
        catalog_id: Number(catalogId),
        name: name || '',
        prompt: prompt || '',
      });
      await this.refreshWorkspace(true);
    },

    async uploadAssetImage(catalogId) {
      await window.go.main.App.UploadAssetImage(Number(catalogId));
      await this.refreshWorkspace(true);
    },

    async importAssetImageFromPath(catalogId, sourcePath, makeActive = true) {
      await window.go.main.App.ImportAssetImageFromPath({
        catalog_id: Number(catalogId),
        source_path: sourcePath || '',
        make_active: !!makeActive,
      });
      await this.refreshWorkspace(true);
    },

    async generateAssetImage(catalogId, prompt, inputImages = []) {
      const catalog = this.catalogById[Number(catalogId)];
      const assetLabel = formatAssetLabel(catalog);
      const projectName = formatProjectName(this.project);

      try {
        await window.go.main.App.GenerateAssetImage({
          catalog_id: Number(catalogId),
          model_id: this.imageModelDefault,
          prompt: prompt || '',
          input_images: inputImages,
        });
        await this.refreshWorkspace(true);
        void notifyBackgroundAction({
          id: `spark-asset-image-success-${catalogId}-${Date.now()}`,
          subtitle: projectName,
          body: t('notify.image.asset.ready', { asset: assetLabel }),
          data: {
            projectId: Number(this.projectId || 0),
            catalogId: Number(catalogId || 0),
            type: 'asset-image',
          },
        });
      } catch (err) {
        void notifyBackgroundAction({
          id: `spark-asset-image-failed-${catalogId}-${Date.now()}`,
          subtitle: projectName,
          body: t('notify.image.asset.failed', { asset: assetLabel }),
          data: {
            projectId: Number(this.projectId || 0),
            catalogId: Number(catalogId || 0),
            type: 'asset-image',
          },
        });
        throw err;
      }
    },

    async toggleAssetVersionGood(versionId) {
      await window.go.main.App.ToggleAssetVersionGood(Number(versionId));
      await this.refreshWorkspace(true);
    },

    async uploadShotFrame(storyboardId, frameType) {
      await window.go.main.App.UploadShotFrame({
        storyboard_id: Number(storyboardId),
        frame_type: frameType,
      });
      await this.refreshWorkspace(true);
    },

    async importShotFrameFromPath(storyboardId, frameType, sourcePath, makeActive = true) {
      await window.go.main.App.ImportShotFrameFromPath({
        storyboard_id: Number(storyboardId),
        frame_type: frameType,
        source_path: sourcePath || '',
        make_active: !!makeActive,
      });
      await this.refreshWorkspace(true);
    },

    async generateShotFrame(storyboardId, frameType, prompt, inputImages = []) {
      const shot = this.storyboardById[Number(storyboardId)];
      const shotLabel = formatShotLabel(shot);
      const projectName = formatProjectName(this.project);
      const frameLabelKey = frameType === 'end'
        ? {
            ready: 'notify.image.frame.end.ready',
            failed: 'notify.image.frame.end.failed',
          }
        : {
            ready: 'notify.image.frame.start.ready',
            failed: 'notify.image.frame.start.failed',
          };

      try {
        await window.go.main.App.GenerateShotFrame({
          storyboard_id: Number(storyboardId),
          frame_type: frameType,
          model_id: this.imageModelDefault,
          prompt: prompt || '',
          input_images: inputImages,
        });
        await this.refreshWorkspace(true);
        void notifyBackgroundAction({
          id: `spark-shot-frame-success-${storyboardId}-${frameType}-${Date.now()}`,
          subtitle: projectName,
          body: t(frameLabelKey.ready, { shot: shotLabel }),
          data: {
            projectId: Number(this.projectId || 0),
            storyboardId: Number(storyboardId || 0),
            frameType,
            type: 'shot-frame',
          },
        });
      } catch (err) {
        void notifyBackgroundAction({
          id: `spark-shot-frame-failed-${storyboardId}-${frameType}-${Date.now()}`,
          subtitle: projectName,
          body: t(frameLabelKey.failed, { shot: shotLabel }),
          data: {
            projectId: Number(this.projectId || 0),
            storyboardId: Number(storyboardId || 0),
            frameType,
            type: 'shot-frame',
          },
        });
        throw err;
      }
    },

    async toggleShotFrameGood(versionId) {
      await window.go.main.App.ToggleShotFrameGood(Number(versionId));
      await this.refreshWorkspace(true);
    },

    async saveTakeAsNew({
      storyboardId,
      prompt,
      modelId,
      duration,
      generateAudio,
      serviceTier,
      executionExpiresAfter,
      chainFromPrev,
      firstFramePath,
      lastFramePath,
    }) {
      await window.go.main.App.UpdateStoryboard({
        storyboard_id: Number(storyboardId),
        prompt: prompt || '',
        model_id: modelId || '',
        ratio: this.project?.aspect_ratio || '16:9',
        duration: Number(duration || 5),
        generate_audio: !!generateAudio,
        service_tier: serviceTier || 'standard',
        execution_expires_after: Number(executionExpiresAfter || 0),
        first_frame_path: firstFramePath || '',
        last_frame_path: lastFramePath || '',
        delete_first_frame: false,
        delete_last_frame: false,
        chain_from_prev: !!chainFromPrev,
      });

      await this.refreshWorkspace(true);
      const target = this.storyboards.find((item) => item.id === Number(storyboardId));
      const latestTake = target?.takes?.[target.takes.length - 1];
      if (latestTake) this.selectTake(Number(storyboardId), latestTake.id);
    },

    async generateTake(takeId) {
      await window.go.main.App.GenerateTakeVideo(Number(takeId));
      await this.refreshTake(takeId);
    },

    async toggleGoodTake(takeId) {
      await window.go.main.App.ToggleGoodTake(Number(takeId));
      await this.refreshWorkspace(true);
    },

    async exportProject() {
      const perfToken = perfStart();
      await window.go.main.App.ExportProject(Number(this.projectId));
      perfEnd('project.export', perfToken, {
        projectId: this.projectId,
      });
    },

    updateTakeStatus(takeId, status) {
      this.applyTakePatch(takeId, { status });
    },

    startPolling() {
      this.stopPolling();
      this.ensureTakeEvents();
      this.pollTimer = setInterval(async () => {
        if (!this.projectId) return;
        if (this.runningTakeIds.length === 0) return;

        await Promise.all(this.runningTakeIds.map(async (takeId) => {
          try {
            const result = await window.go.main.App.GetTakeStatus(takeId);
            this.applyTakePatch(takeId, {
              status: result?.status,
              video_url: result?.video_url,
              last_frame_url: result?.last_frame_url,
              download_status: result?.download_status,
            });
          } catch (err) {
            console.warn('[poll] GetTakeStatus failed', takeId, err);
          }
        }));
      }, 3500);
    },

    stopPolling() {
      if (this.pollTimer) {
        clearInterval(this.pollTimer);
        this.pollTimer = null;
      }
      if (this.takeEventsBound) {
        EventsOff(TAKE_UPDATED_EVENT);
        this.takeEventsBound = false;
      }
    },
  },
});
