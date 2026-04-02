<template>
  <LegacyStoryboardV2Bridge v-if="isV2" :project-id="projectId" />

  <MainLayout v-else :right-collapsed="panelMode !== 'workbench'">
    <template #topbar>
      <div class="flex items-center gap-2">
        <RouterLink to="/" class="text-xs text-zinc-400 hover:text-zinc-200">{{ t('workbench.back_to_projects') }}</RouterLink>
        <span class="text-xs text-zinc-600">|</span>
        <span class="text-xs text-zinc-400">{{ projectTitle }}</span>
        <n-button size="tiny" secondary @click="handleExport">{{ t('workbench.export_fcpxml') }}</n-button>
      </div>
    </template>

    <template #left>
      <div class="h-full min-h-0 flex flex-col gap-3">
        <section class="panel-surface p-2">
          <n-tabs v-model:value="panelMode" type="line" size="small" animated>
            <n-tab-pane name="breakdown" :tab="t('workbench.panel.breakdown')" />
            <n-tab-pane name="assets" :tab="t('workbench.panel.assets')" />
            <n-tab-pane name="workbench" :tab="t('workbench.panel.workbench')" />
          </n-tabs>
        </section>

        <section v-if="panelMode === 'breakdown'" class="panel-surface p-3 min-h-0 flex-1 overflow-auto">
          <h3 class="panel-title mb-2">{{ t('workbench.source_import') }}</h3>
          <div class="space-y-2">
            <div class="rounded border border-zinc-800 bg-zinc-950/50 p-3">
              <div class="flex items-start justify-between gap-3">
                <div class="space-y-1">
                  <div class="text-xs uppercase tracking-[0.18em] text-zinc-500">{{ t('workbench.binding.text.title') }}</div>
                  <div class="text-sm text-zinc-100">{{ textBindingTitle }}</div>
                  <div class="text-xs text-zinc-400">{{ textBindingDetail }}</div>
                </div>
                <n-button size="tiny" secondary @click="openSettings">{{ t('nav.settings') }}</n-button>
              </div>
            </div>
            <n-checkbox v-model:checked="workspace.replaceExistingOnDecompose">{{ t('workbench.field.replace_existing') }}</n-checkbox>
            <n-input
              v-model:value="workspace.decomposeText"
              type="textarea"
              :autosize="{ minRows: 14, maxRows: 22 }"
              :placeholder="t('workbench.field.source_text')"
            />
            <div class="flex gap-2">
              <n-button secondary :disabled="decomposeLoading" @click="handleLoadSourceFile">{{ t('workbench.import_file') }}</n-button>
              <n-button type="primary" :loading="decomposeLoading" @click="handleDecompose">{{ t('workbench.decompose') }}</n-button>
            </div>
            <div v-if="decomposeLoading" class="text-xs text-amber-200">{{ t('workbench.decompose_running') }}</div>
          </div>
        </section>

        <template v-else-if="panelMode === 'assets'">
          <section class="panel-surface p-2">
            <n-tabs v-model:value="assetTab" type="line" size="small">
              <n-tab-pane name="character" :tab="t('catalog.character')" />
              <n-tab-pane name="scene" :tab="t('catalog.scene')" />
              <n-tab-pane name="element" :tab="t('catalog.element')" />
              <n-tab-pane name="style" :tab="t('catalog.style')" />
            </n-tabs>
          </section>
          <section class="panel-surface p-3 min-h-0 flex-1 overflow-auto">
            <div class="space-y-2">
              <div class="text-xs text-zinc-500">{{ assetStageHint }}</div>
              <div class="rounded border border-zinc-800 bg-zinc-950/40 p-3 text-xs text-zinc-400">
                {{ imageBindingDetail }}
              </div>
            </div>
          </section>
        </template>

        <section v-else class="panel-surface p-3 min-h-0 flex flex-1 flex-col overflow-hidden">
          <div class="flex items-center justify-between gap-2 mb-2">
            <h3 class="panel-title">{{ t('workbench.shots') }}</h3>
            <span class="text-[11px] text-zinc-500">{{ workspace.storyboards.length }}</span>
          </div>
          <div v-if="workspace.storyboards.length === 0" class="text-xs text-zinc-500">{{ t('workbench.no_shots') }}</div>
          <VirtualList v-else class="min-h-0 flex-1" :items="workspace.storyboards" :item-height="88" :threshold="40">
            <template #default="{ item: shot }">
              <div class="h-full pb-2">
                <ShotCard
                  :shot="shot"
                  :selected="shot.id === workspace.selectedShotId"
                  virtualized
                  @select="workspace.selectShot"
                />
              </div>
            </template>
          </VirtualList>
        </section>
      </div>
    </template>

    <template #center>
      <div v-if="panelMode === 'breakdown'" class="h-full min-h-0 grid grid-cols-1 2xl:grid-cols-[clamp(240px,26vw,320px)_minmax(0,1fr)] gap-3 overflow-hidden">
        <section class="panel-surface p-3 min-h-0 flex flex-col overflow-hidden">
          <div class="flex items-center justify-between gap-2 mb-2">
            <h3 class="panel-title">{{ t('workbench.shots') }}</h3>
            <n-button size="small" secondary @click="handleCreateShot">{{ t('workbench.create_shot') }}</n-button>
          </div>
          <div v-if="workspace.storyboards.length === 0" class="text-xs text-zinc-500">{{ t('workbench.no_shots') }}</div>
          <VirtualList v-else class="min-h-0 flex-1" :items="workspace.storyboards" :item-height="88" :threshold="40">
            <template #default="{ item: shot }">
              <div class="h-full pb-2">
                <ShotCard
                  :shot="shot"
                  :selected="shot.id === workspace.selectedShotId"
                  virtualized
                  @select="workspace.selectShot"
                />
              </div>
            </template>
          </VirtualList>
        </section>

        <section class="panel-surface p-3 overflow-auto">
          <h3 class="panel-title mb-2">{{ t('workbench.shot_editor') }}</h3>
          <div v-if="!selectedShot" class="text-xs text-zinc-500">{{ t('workbench.no_shots') }}</div>
          <div v-else class="space-y-2">
            <div class="grid grid-cols-1 xl:grid-cols-2 gap-2">
              <n-input v-model:value="shotDraft.shot_no" :placeholder="t('workbench.field.shot_no')" />
              <n-input v-model:value="shotDraft.shot_size" :placeholder="t('workbench.field.shot_size')" />
              <n-input v-model:value="shotDraft.camera_movement" :placeholder="t('workbench.field.camera_movement')" />
              <n-select v-model:value="shotDraft.estimated_duration" :options="durationOptions" />
            </div>
            <n-input v-model:value="shotDraft.frame_content" type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" :placeholder="t('workbench.field.frame_content')" />
            <div class="grid grid-cols-1 xl:grid-cols-2 gap-2">
              <n-checkbox v-model:checked="shotDraft.needs_end_frame">{{ t('workbench.field.needs_end_frame') }}</n-checkbox>
              <n-checkbox v-model:checked="shotDraft.needs_tail_chain">{{ t('workbench.field.needs_tail_chain') }}</n-checkbox>
            </div>
            <PromptRefInput
              v-model="shotDraft.start_frame_prompt"
              :min-rows="2"
              :max-rows="4"
              :asset-index="promptAssetIndex"
              :placeholder="t('workbench.field.start_frame_prompt')"
              @asset-click="handlePromptAssetClick"
            />
            <PromptRefInput
              v-model="shotDraft.end_frame_prompt"
              :min-rows="2"
              :max-rows="4"
              :asset-index="promptAssetIndex"
              :disabled="!shotDraft.needs_end_frame"
              :placeholder="t('workbench.field.end_frame_prompt')"
              @asset-click="handlePromptAssetClick"
            />
            <div class="text-[11px] text-zinc-500">{{ t('workbench.prompt_ref_hint') }}</div>
            <PromptRefInput
              v-model="shotDraft.video_prompt"
              :min-rows="3"
              :max-rows="6"
              :asset-index="promptAssetIndex"
              :placeholder="t('workbench.field.video_prompt')"
              @asset-click="handlePromptAssetClick"
            />
            <n-input v-model:value="shotDraft.sound_design" type="textarea" :autosize="{ minRows: 2, maxRows: 4 }" :placeholder="t('workbench.field.sound_design')" />

            <div v-for="key in refKeys" :key="key" class="panel-surface p-2">
              <div class="text-xs text-zinc-400 mb-2">{{ getRefLabel(key) }}</div>
              <div class="space-y-1">
                <div v-for="(row, index) in shotDraft[key]" :key="`${key}-${index}`" class="grid grid-cols-[1fr_1fr_2fr_auto] gap-1">
                  <n-input v-model:value="row.id" placeholder="id" />
                  <n-input v-model:value="row.name" :placeholder="t('workbench.field.name')" />
                  <n-input v-model:value="row.prompt" :placeholder="t('workbench.field.prompt')" />
                  <n-button quaternary type="error" @click="removeRefRow(key, index)">{{ t('btn.remove') }}</n-button>
                </div>
              </div>
              <n-button size="tiny" class="mt-2" @click="addRefRow(key)">{{ `+ ${t('btn.add')}` }}</n-button>
            </div>

            <div class="flex flex-wrap gap-2 pt-2">
              <n-button type="primary" @click="handleSaveShot">{{ t('btn.save') }}</n-button>
              <n-button secondary @click="handleSplitShot">{{ t('btn.split') }}</n-button>
              <n-button secondary @click="handleMergeShot">{{ t('workbench.merge_next') }}</n-button>
              <n-button type="error" secondary @click="handleDeleteShot">{{ t('btn.delete') }}</n-button>
            </div>
          </div>
        </section>
      </div>

      <div v-else-if="panelMode === 'assets'" class="h-full min-h-0">
        <section class="panel-surface h-full p-3 overflow-auto">
          <div class="flex items-center justify-between gap-2 mb-3">
            <div class="text-xs text-zinc-500">{{ imageBindingDetail }}</div>
            <n-button size="tiny" secondary @click="openSettings">{{ t('nav.settings') }}</n-button>
          </div>
          <div v-if="filteredCatalogs.length === 0" class="text-xs text-zinc-500">{{ t('workbench.asset.empty') }}</div>
          <div v-else class="space-y-3">
            <article
              v-for="catalog in filteredCatalogs"
              :key="catalog.id"
              class="border border-zinc-800 rounded p-2 space-y-2"
              :data-asset-card-id="catalog.id"
              :class="[
                largeAssetListEnabled ? 'render-occluded-card' : '',
                highlightedCatalogId === catalog.id ? 'border-amber-300/80 bg-amber-100/5 ring-2 ring-amber-200/40 shadow-[0_0_0_1px_rgba(253,224,71,0.18)]' : '',
              ]"
            >
              <div class="grid grid-cols-1 xl:grid-cols-[180px_minmax(0,1fr)] gap-3">
                <div class="space-y-2">
                  <div class="text-xs text-zinc-500">{{ catalog.asset_code }}</div>
                  <div
                    class="rounded border border-dashed border-zinc-700 bg-zinc-950/50 p-2 min-h-[160px] flex items-center justify-center"
                    :style="dropTargetStyle"
                    data-drop-kind="asset"
                    :data-catalog-id="catalog.id"
                  >
                    <img
                      v-if="catalog.active?.image_path"
                      :src="toMediaSrc(catalog.active.image_path)"
                      :alt="catalog.name || catalog.asset_code"
                      draggable="true"
                      class="max-h-40 object-contain cursor-grab"
                      @dragstart="handleMediaDragStart($event, catalog.active.absolute_path, catalog.active.image_path, catalog.name || catalog.asset_code || 'asset')"
                    >
                    <div v-else class="text-xs text-zinc-500 text-center">{{ t('workbench.drop_replace_hint') }}</div>
                  </div>
                  <div class="grid grid-cols-3 gap-2">
                    <button
                      v-for="version in getDisplayedAssetVersions(catalog)"
                      :key="version.id"
                      type="button"
                      class="rounded border p-1 text-[11px]"
                      :class="version.is_good ? 'border-emerald-500 bg-zinc-900' : 'border-zinc-700 bg-zinc-950/70'"
                      :style="dropTargetStyle"
                      data-drop-kind="asset"
                      :data-catalog-id="catalog.id"
                      @click="handleToggleAssetGood(version.id)"
                    >
                      <img
                        v-if="version.image_path"
                        :src="toMediaSrc(version.image_path)"
                        :alt="`V${version.version_no}`"
                        draggable="true"
                        class="h-20 w-full object-contain mb-1 cursor-grab"
                        @dragstart.stop="handleMediaDragStart($event, version.absolute_path, version.image_path, `${catalog.name || catalog.asset_code || 'asset'}-v${version.version_no}`)"
                      >
                      <span>V{{ version.version_no }}{{ version.is_good ? '★' : '' }}</span>
                    </button>
                  </div>
                </div>
                <div class="space-y-2">
                  <n-input v-model:value="getAssetDraft(catalog).name" :placeholder="t('workbench.field.name')" />
                  <PromptRefInput
                    v-model="getAssetDraft(catalog).prompt"
                    :min-rows="2"
                    :max-rows="4"
                    :asset-index="promptAssetIndex"
                    :placeholder="t('workbench.field.prompt')"
                    @asset-click="handlePromptAssetClick"
                  />
                  <div v-if="catalog.asset_type === 'character'" class="text-[11px] text-amber-300/90">
                    {{ t('workbench.character_prompt_standard_hint') }}
                  </div>
                  <div class="text-[11px] text-zinc-500">{{ t('workbench.prompt_ref_hint') }}</div>
                  <n-input v-model:value="getAssetDraft(catalog).inputImages" type="textarea" :autosize="{ minRows: 2, maxRows: 4 }" :placeholder="t('workbench.field.input_images_multiline')" />
                  <div class="flex gap-2 flex-wrap">
                    <n-button size="small" @click="handleSaveAsset(catalog.id)">{{ t('btn.save') }}</n-button>
                    <n-button size="small" @click="handleUploadAsset(catalog.id)">{{ t('btn.upload') }}</n-button>
                    <n-button size="small" secondary @click="handleGenerateAsset(catalog.id)">{{ t('btn.generate') }}</n-button>
                    <n-button size="small" secondary @click="handleGenerateAsset(catalog.id)">{{ t('workbench.retry_draw') }}</n-button>
                  </div>
                  <div class="flex items-center justify-between gap-2 text-[11px] text-zinc-500">
                    <span>{{ historySummary(catalog.versions?.length || 0, catalog.version_count || 0) }}</span>
                    <n-button
                      v-if="(catalog.version_count || 0) > 1"
                      size="tiny"
                      tertiary
                      @click="toggleAssetVersions(catalog.id)"
                    >
                      {{ isAssetVersionsExpanded(catalog.id) ? t('workbench.history.collapse') : t('workbench.history.load', { count: catalog.version_count }) }}
                    </n-button>
                  </div>
                </div>
              </div>
            </article>
          </div>
        </section>
      </div>

      <div v-else class="h-full min-h-0 grid grid-rows-[minmax(0,2fr)_minmax(0,1fr)] gap-3">
        <StageMonitor :take="workspace.selectedTake" />
        <TimelineTrack
          :storyboards="workspace.storyboards"
          :selected-shot-id="workspace.selectedShotId"
          @select-shot="workspace.selectShot"
        />
      </div>
    </template>

    <template #right>
      <div v-if="panelMode === 'workbench'" class="h-full min-h-0 flex flex-col gap-3 overflow-auto">
        <section class="panel-surface p-3 space-y-3">
          <div>
            <h2 class="panel-title">{{ t('workbench.shot_workspace') }}</h2>
            <div class="text-xs text-zinc-500">{{ selectedShotLabel || t('workbench.no_selected_shot') }}</div>
          </div>
          <div v-if="!selectedShot" class="text-xs text-zinc-500">{{ t('workbench.no_selected_shot') }}</div>
          <template v-else>
            <article
              v-for="frameType in selectedFrameTypes"
              :key="`${selectedShot.id}-${frameType}`"
              class="rounded border border-zinc-800 bg-zinc-950/40 p-2 space-y-2"
            >
              <div class="text-xs text-zinc-500">{{ frameType === 'start' ? t('workbench.frame.start') : t('workbench.frame.end') }}</div>
              <div
                class="rounded border border-dashed border-zinc-700 bg-zinc-950/50 p-2 min-h-[140px] flex items-center justify-center"
                :style="dropTargetStyle"
                data-drop-kind="frame"
                :data-storyboard-id="selectedShot.id"
                :data-frame-type="frameType"
              >
                <img
                  v-if="(frameType === 'start' ? selectedShot.active_start_frame?.image_path : selectedShot.active_end_frame?.image_path)"
                  :src="toMediaSrc(frameType === 'start' ? selectedShot.active_start_frame?.image_path : selectedShot.active_end_frame?.image_path)"
                  :alt="frameType === 'start' ? t('workbench.frame.start') : t('workbench.frame.end')"
                  draggable="true"
                  class="max-h-36 object-contain cursor-grab"
                  @dragstart="handleMediaDragStart(
                    $event,
                    frameType === 'start' ? selectedShot.active_start_frame?.absolute_path : selectedShot.active_end_frame?.absolute_path,
                    frameType === 'start' ? selectedShot.active_start_frame?.image_path : selectedShot.active_end_frame?.image_path,
                    `${selectedShot.shot_no || selectedShot.id}-${frameType}`,
                  )"
                >
                <div v-else class="text-xs text-zinc-500 text-center">{{ t('workbench.drop_replace_hint') }}</div>
              </div>
              <div class="flex items-center justify-between gap-2 text-[11px] text-zinc-500">
                <span>{{ historySummary(getFrameVersions(selectedShot, frameType).length, getFrameVersionCount(selectedShot, frameType)) }}</span>
                <n-button
                  v-if="getFrameVersionCount(selectedShot, frameType) > 1"
                  size="tiny"
                  tertiary
                  @click="toggleFrameVersions(selectedShot.id, frameType)"
                >
                  {{ isFrameVersionsExpanded(selectedShot.id, frameType) ? t('workbench.history.collapse') : t('workbench.history.load', { count: getFrameVersionCount(selectedShot, frameType) }) }}
                </n-button>
              </div>
              <div class="grid grid-cols-2 gap-2">
                <button
                  v-for="version in getFrameVersions(selectedShot, frameType)"
                  :key="version.id"
                  type="button"
                  class="rounded border p-1 text-[11px]"
                  :class="version.is_good ? 'border-emerald-500 bg-zinc-900' : 'border-zinc-700 bg-zinc-950/70'"
                  :style="dropTargetStyle"
                  data-drop-kind="frame"
                  :data-storyboard-id="selectedShot.id"
                  :data-frame-type="frameType"
                  @click="handleToggleFrameGood(version.id)"
                >
                  <img
                    v-if="version.image_path"
                    :src="toMediaSrc(version.image_path)"
                    :alt="`V${version.version_no}`"
                    draggable="true"
                    class="h-20 w-full object-contain mb-1 cursor-grab"
                    @dragstart.stop="handleMediaDragStart($event, version.absolute_path, version.image_path, `${selectedShot.shot_no || selectedShot.id}-${frameType}-v${version.version_no}`)"
                  >
                  <span>V{{ version.version_no }}{{ version.is_good ? '★' : '' }}</span>
                </button>
              </div>
              <PromptRefInput
                v-model="getFrameDraft(selectedShot.id, frameType, getFramePromptFallback(selectedShot, frameType)).prompt"
                :min-rows="2"
                :max-rows="3"
                :asset-index="promptAssetIndex"
                :placeholder="t('workbench.field.frame_prompt')"
                @asset-click="handlePromptAssetClick"
              />
              <div class="text-[11px] text-zinc-500">{{ t('workbench.prompt_ref_hint') }}</div>
              <n-input
                v-model:value="getFrameDraft(selectedShot.id, frameType, getFramePromptFallback(selectedShot, frameType)).inputImages"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 3 }"
                :placeholder="t('workbench.field.input_images_multiline')"
              />
              <div class="flex gap-2">
                <n-button size="small" @click="handleUploadFrame(selectedShot.id, frameType)">{{ t('btn.upload') }}</n-button>
                <n-button size="small" secondary @click="handleGenerateFrame(selectedShot.id, frameType)">{{ t('btn.generate') }}</n-button>
              </div>
            </article>
          </template>
        </section>

        <section class="panel-surface p-3 space-y-2">
          <h2 class="panel-title">{{ t('workbench.take_inspector') }}</h2>
          <div class="flex items-center justify-between gap-2">
            <div class="text-xs text-zinc-500">{{ videoBindingDetail }}</div>
            <n-button size="tiny" secondary @click="openSettings">{{ t('nav.settings') }}</n-button>
          </div>
          <div v-if="!selectedShot || !workspace.selectedTake" class="text-xs text-zinc-500">{{ t('workbench.no_selected_shot_take') }}</div>
          <template v-else>
            <PromptRefInput
              v-model="takeDraft.prompt"
              :min-rows="5"
              :max-rows="10"
              :asset-index="promptAssetIndex"
              :placeholder="t('workbench.field.video_prompt')"
              @asset-click="handlePromptAssetClick"
            />
            <n-select v-model:value="takeDraft.modelId" :options="modelOptions" />
            <div class="grid grid-cols-1 xl:grid-cols-2 gap-2">
              <n-select v-model:value="takeDraft.duration" :options="durationOptions" />
              <n-select v-model:value="takeDraft.serviceTier" :options="serviceTierOptions" />
            </div>
            <n-input-number v-model:value="takeDraft.executionExpiresAfter" :min="60" :step="60" :disabled="takeDraft.serviceTier !== 'flex'" />
            <div class="grid grid-cols-1 gap-2">
              <n-checkbox v-model:checked="takeDraft.chainFromPrev">{{ t('workbench.chain_prev') }}</n-checkbox>
              <n-checkbox v-model:checked="takeDraft.generateAudio" :disabled="!audioSupported">{{ t('workbench.generate_audio') }}</n-checkbox>
            </div>
            <div class="flex gap-2 flex-wrap">
              <n-button type="primary" @click="handleSaveTake">{{ t('workbench.save_as_new_take') }}</n-button>
              <n-button secondary @click="handleGenerateTake(workspace.selectedTake.id)">{{ t('workbench.generate_current_take') }}</n-button>
            </div>
          </template>
        </section>

        <section class="panel-surface p-3">
          <h2 class="panel-title mb-2">{{ t('workbench.take_versions') }}</h2>
          <div v-if="!selectedShot" class="text-xs text-zinc-500">{{ t('workbench.no_selected_shot') }}</div>
          <div v-else class="space-y-2">
            <div class="flex items-center justify-between gap-2 text-[11px] text-zinc-500">
              <span>{{ historySummary(selectedShot.takes?.length || 0, selectedShot.take_count || 0) }}</span>
              <n-button
                v-if="(selectedShot.take_count || 0) > 1"
                size="tiny"
                tertiary
                @click="toggleTakeVersions(selectedShot.id)"
              >
                {{ isTakeVersionsExpanded(selectedShot.id) ? t('workbench.history.collapse') : t('workbench.history.load', { count: selectedShot.take_count }) }}
              </n-button>
            </div>
            <VirtualList class="max-h-[360px]" :items="getDisplayedTakes(selectedShot)" :item-height="82" :threshold="30">
              <template #default="{ item: take }">
                <div class="h-full pb-2">
                  <button
                    class="w-full h-full text-left border rounded px-2 py-1.5 text-xs render-occluded-card"
                    :class="workspace.selectedTake?.id === take.id ? 'border-zinc-500 bg-zinc-800' : 'border-zinc-800 bg-zinc-900'"
                    @click="workspace.selectTake(selectedShot.id, take.id)"
                  >
                    <div class="flex justify-between items-center">
                      <span>{{ take.is_good ? `❤️ ${t('take.default_title', { id: take.id })}` : t('take.default_title', { id: take.id }) }}</span>
                      <span class="text-zinc-400">{{ translateStatus(take.status) }}</span>
                    </div>
                    <div class="flex gap-1 mt-1">
                      <n-button size="tiny" quaternary @click.stop="handleToggleGoodTake(take.id)">{{ take.is_good ? t('btn.unmark_good') : t('btn.mark_good') }}</n-button>
                      <n-button size="tiny" quaternary @click.stop="handleGenerateTake(take.id)">{{ t('btn.generate') }}</n-button>
                    </div>
                  </button>
                </div>
              </template>
            </VirtualList>
          </div>
        </section>
      </div>
    </template>
  </MainLayout>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue';
import { RouterLink, useRoute } from 'vue-router';
import {
  NButton,
  NCheckbox,
  NInput,
  NInputNumber,
  NSelect,
  NTabPane,
  NTabs,
} from 'naive-ui';
import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime.js';
import MainLayout from '@/layouts/MainLayout.vue';
import ShotCard from '@/components/Board/ShotCard.vue';
import PromptRefInput from '@/components/Common/PromptRefInput.vue';
import VirtualList from '@/components/Common/VirtualList.vue';
import StageMonitor from '@/components/Player/StageMonitor.vue';
import TimelineTrack from '@/components/Timeline/TimelineTrack.vue';
import LegacyStoryboardV2Bridge from '@/components/LegacyStoryboardV2Bridge.vue';
import { appMessage, confirmAction, promptAction } from '@/confirm.js';
import { perfEnd, perfStart } from '@/perf.js';
import { useAppSettingsStore } from '@/stores/appSettings';
import { useWorkspaceStore } from '@/stores/workspace';
import { t, translateStatus } from '@/i18n.js';

const route = useRoute();
const appSettings = useAppSettingsStore();
const workspace = useWorkspaceStore();

const panelMode = ref('workbench');
const assetTab = ref('character');
const isV2 = ref(false);

const shotDraft = reactive({
  shot_no: '',
  shot_size: '',
  camera_movement: '',
  frame_content: '',
  start_frame_prompt: '',
  end_frame_prompt: '',
  video_prompt: '',
  needs_end_frame: true,
  needs_tail_chain: false,
  sound_design: '',
  estimated_duration: 5,
  characters: [],
  scenes: [],
  elements: [],
  styles: [],
});

const takeDraft = reactive({
  prompt: '',
  modelId: '',
  duration: 5,
  serviceTier: 'standard',
  executionExpiresAfter: 86400,
  chainFromPrev: false,
  generateAudio: false,
});

const durationOptions = [
  { label: '5s', value: 5 },
  { label: '10s', value: 10 },
];

const serviceTierOptions = [
  { label: t('workbench.service_tier.standard'), value: 'standard' },
  { label: t('workbench.service_tier.flex'), value: 'flex' },
];

const refKeys = ['characters', 'scenes', 'elements', 'styles'];

const assetDraftById = reactive({});
const frameDraftByKey = reactive({});
const expandedTakeVersions = reactive({});
const expandedAssetVersions = reactive({});
const expandedFrameVersions = reactive({});
const dropTargetStyle = Object.freeze({ '--wails-drop-target': 'drop' });
const highlightedCatalogId = ref(null);
const decomposeLoading = ref(false);
let highlightedCatalogTimer = null;

const projectId = computed(() => Number(route.params.id || 0));
const selectedShot = computed(() => workspace.selectedShot);
const audioSupported = computed(() => {
  const shotTake = workspace.selectedTake;
  const supported = workspace.audioSupportedModels || [];
  return !!shotTake && supported.includes(shotTake.model_id);
});

const projectTitle = computed(() => {
  if (!workspace.project) return t('workbench.project_loading');
  return `${workspace.project.name} · #${workspace.project.id} · ${workspace.project.aspect_ratio || '16:9'}`;
});

const filteredCatalogs = computed(() => (workspace.assetCatalogs || []).filter((item) => item.asset_type === assetTab.value));
const assetStageHint = computed(() => (
  assetTab.value === 'scene'
    ? t('workbench.asset.scene_hint')
    : assetTab.value === 'element'
      ? t('workbench.asset.element_hint')
      : assetTab.value === 'style'
        ? t('workbench.asset.style_hint')
        : t('workbench.asset.stage_hint')
));
const promptAssetIndex = computed(() => {
  const index = {};
  (workspace.assetCatalogs || []).forEach((catalog) => {
    [catalog.asset_code, catalog.name, catalog.id].forEach((candidate) => {
      const key = normalizePromptRefKey(candidate);
      if (key && !index[key]) {
        index[key] = catalog;
      }
    });
  });
  return index;
});
const modelOptions = computed(() => (workspace.models || []).map((m) => ({ label: m.name, value: m.id })));
const textBindingTitle = computed(() => {
  const textSettings = appSettings.settings.text;
  if (textSettings.mode === 'custom') {
    return textSettings.custom_interface === 'claude'
      ? t('workbench.binding.text.custom_claude')
      : t('workbench.binding.text.custom_openai');
  }
  return t('workbench.binding.text.volcengine');
});
const textBindingDetail = computed(() => {
  const textSettings = appSettings.settings.text;
  const model = textSettings.model || t('workbench.binding.model_default');
  if (textSettings.mode === 'custom') {
    const baseURL = textSettings.custom_base_url || t('workbench.binding.base_url_missing');
    return t('workbench.binding.text.detail_custom', { model, base_url: baseURL });
  }

  let keySource = t('workbench.binding.key_source.image');
  if (textSettings.volc_key_source === 'video') keySource = t('workbench.binding.key_source.video');
  if (textSettings.volc_key_source === 'manual') keySource = t('workbench.binding.key_source.manual');
  return t('workbench.binding.text.detail_volc', { model, key_source: keySource });
});
const imageBindingDetail = computed(() => (
  appSettings.settings.image.api_key
    ? t('workbench.binding.image.configured')
    : t('workbench.binding.image.missing')
));
const videoBindingDetail = computed(() => (
  appSettings.settings.video.api_key
    ? t('workbench.binding.video.configured')
    : t('workbench.binding.video.missing')
));
const largeAssetListEnabled = computed(() => filteredCatalogs.value.length > 30);
const selectedShotLabel = computed(() => {
  if (!selectedShot.value) return '';
  return selectedShot.value.shot_no || t('shot.default_title', { id: selectedShot.value.id });
});
const selectedFrameTypes = computed(() => (
  selectedShot.value?.needs_end_frame !== false ? ['start', 'end'] : ['start']
));

function getRefLabel(key) {
  return t(`ref.${key}`);
}

function cloneRefRows(rows) {
  if (!rows || rows.length === 0) return [{ id: '', name: '', prompt: '' }];
  return rows.map((row) => ({
    id: row.id || '',
    name: row.name || '',
    prompt: row.prompt || '',
  }));
}

function parseMultilineList(value) {
  return String(value || '')
    .split(/[\n,]/)
    .map((item) => item.trim())
    .filter(Boolean);
}

function normalizePromptRefKey(value) {
  return String(value || '').trim().toLowerCase();
}

function toMediaSrc(path) {
  const raw = String(path || '').trim();
  if (!raw) return '';
  if (/^https?:\/\//i.test(raw) || raw.startsWith('data:') || raw.startsWith('file://')) {
    return raw;
  }
  return raw.startsWith('/') ? raw : `/${raw}`;
}

function toFileUri(absolutePath) {
  const raw = String(absolutePath || '').trim();
  if (!raw) return '';
  const normalized = raw.replace(/\\/g, '/');
  const prefixed = normalized.startsWith('/') ? normalized : `/${normalized}`;
  return `file://${encodeURI(prefixed)}`;
}

function isSupportedImagePath(path) {
  return /\.(png|jpe?g|gif|webp)$/i.test(String(path || '').trim());
}

function getFramePromptFallback(shot, frameType) {
  if (!shot) return '';
  if (frameType === 'start') return shot.start_frame_prompt || shot.frame_content || '';
  return shot.end_frame_prompt || shot.frame_content || '';
}

function setHighlightedCatalog(catalogId) {
  const nextId = Number(catalogId || 0) || null;
  highlightedCatalogId.value = nextId;
  if (highlightedCatalogTimer) {
    window.clearTimeout(highlightedCatalogTimer);
    highlightedCatalogTimer = null;
  }
  if (!nextId) return;
  highlightedCatalogTimer = window.setTimeout(() => {
    if (highlightedCatalogId.value === nextId) {
      highlightedCatalogId.value = null;
    }
    highlightedCatalogTimer = null;
  }, 2200);
}

async function handlePromptAssetClick(asset) {
  const catalogId = Number(asset?.id || 0);
  if (!catalogId) return;
  panelMode.value = 'assets';
  if (asset?.asset_type) {
    assetTab.value = asset.asset_type;
  }
  setHighlightedCatalog(catalogId);
  await nextTick();
  await nextTick();
  const target = document.querySelector(`[data-asset-card-id="${catalogId}"]`);
  if (target) {
    target.scrollIntoView({
      behavior: 'smooth',
      block: 'center',
      inline: 'nearest',
    });
  }
}

function handleMediaDragStart(event, absolutePath, relativePath, label = 'image') {
  const transfer = event?.dataTransfer;
  if (!transfer) return;
  const src = toMediaSrc(relativePath);
  const fileUri = toFileUri(absolutePath);
  transfer.effectAllowed = 'copy';
  if (src) {
    const resolved = new URL(src, window.location.href).href;
    transfer.setData('text/uri-list', fileUri || resolved);
    transfer.setData('text/plain', fileUri || resolved);
    transfer.setData('DownloadURL', `image/png:${label}:${resolved}`);
  } else if (fileUri) {
    transfer.setData('text/uri-list', fileUri);
    transfer.setData('text/plain', fileUri);
  }
}

async function handleResolvedFileDrop(x, y, paths) {
  const firstImage = (paths || []).find((item) => isSupportedImagePath(item));
  if (!firstImage) {
    appMessage.error(t('msg.drop_image_required'));
    return;
  }
  const target = document.elementFromPoint(x, y)?.closest('[data-drop-kind]');
  if (!target) return;

  try {
    if (target.dataset.dropKind === 'asset') {
      await workspace.importAssetImageFromPath(Number(target.dataset.catalogId || 0), firstImage, true);
      appMessage.success(t('msg.drop_asset_replaced'));
      return;
    }
    if (target.dataset.dropKind === 'frame') {
      await workspace.importShotFrameFromPath(
        Number(target.dataset.storyboardId || 0),
        String(target.dataset.frameType || 'start'),
        firstImage,
        true,
      );
      appMessage.success(t('msg.drop_frame_replaced'));
    }
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.upload_failed')));
  }
}

function getFrameVersions(shot, frameType) {
  const versions = frameType === 'start' ? (shot.start_frames || []) : (shot.end_frames || []);
  if (isFrameVersionsExpanded(shot.id, frameType)) return versions;
  if (frameType === 'start') return shot.active_start_frame ? [shot.active_start_frame] : versions.slice(-1);
  return shot.active_end_frame ? [shot.active_end_frame] : versions.slice(-1);
}

function getFrameVersionCount(shot, frameType) {
  if (frameType === 'start') return Number(shot.start_frame_count || 0);
  return Number(shot.end_frame_count || 0);
}

function getDisplayedAssetVersions(catalog) {
  const versions = catalog.versions || [];
  if (isAssetVersionsExpanded(catalog.id)) return versions;
  return catalog.active ? [catalog.active] : versions.slice(-1);
}

function getDisplayedTakes(shot) {
  const takes = shot?.takes || [];
  if (isTakeVersionsExpanded(shot?.id)) return takes;
  return shot?.active_take ? [shot.active_take] : takes.slice(-1);
}

function historySummary(loaded, total) {
  return t('workbench.history.loaded', {
    loaded: Number(loaded || 0),
    total: Number(total || 0),
  });
}

function takeExpandKey(storyboardId) {
  return String(storyboardId);
}

function assetExpandKey(catalogId) {
  return String(catalogId);
}

function frameExpandKey(storyboardId, frameType) {
  return `${storyboardId}:${frameType}`;
}

function isTakeVersionsExpanded(storyboardId) {
  return !!expandedTakeVersions[takeExpandKey(storyboardId)];
}

function isAssetVersionsExpanded(catalogId) {
  return !!expandedAssetVersions[assetExpandKey(catalogId)];
}

function isFrameVersionsExpanded(storyboardId, frameType) {
  return !!expandedFrameVersions[frameExpandKey(storyboardId, frameType)];
}

async function toggleTakeVersions(storyboardId) {
  const key = takeExpandKey(storyboardId);
  if (!expandedTakeVersions[key]) {
    await workspace.loadTakeVersions(storyboardId);
    expandedTakeVersions[key] = true;
    return;
  }
  expandedTakeVersions[key] = false;
}

async function toggleAssetVersions(catalogId) {
  const key = assetExpandKey(catalogId);
  if (!expandedAssetVersions[key]) {
    await workspace.loadAssetVersions(catalogId);
    expandedAssetVersions[key] = true;
    return;
  }
  expandedAssetVersions[key] = false;
}

async function toggleFrameVersions(storyboardId, frameType) {
  const key = frameExpandKey(storyboardId, frameType);
  if (!expandedFrameVersions[key]) {
    await workspace.loadShotFrameVersions(storyboardId, frameType);
    expandedFrameVersions[key] = true;
    return;
  }
  expandedFrameVersions[key] = false;
}

function initShotDraft(shot) {
  if (!shot) return;
  shotDraft.shot_no = shot.shot_no || '';
  shotDraft.shot_size = shot.shot_size || '';
  shotDraft.camera_movement = shot.camera_movement || '';
  shotDraft.frame_content = shot.frame_content || '';
  shotDraft.start_frame_prompt = shot.start_frame_prompt || shot.frame_content || '';
  shotDraft.end_frame_prompt = shot.end_frame_prompt || shot.frame_content || '';
  shotDraft.video_prompt = shot.video_prompt || '';
  shotDraft.needs_end_frame = shot.needs_end_frame !== false;
  shotDraft.needs_tail_chain = !!shot.needs_tail_chain;
  shotDraft.sound_design = shot.sound_design || '';
  shotDraft.estimated_duration = Number(shot.estimated_duration || 5);
  shotDraft.characters = cloneRefRows(shot.characters);
  shotDraft.scenes = cloneRefRows(shot.scenes);
  shotDraft.elements = cloneRefRows(shot.elements);
  shotDraft.styles = cloneRefRows(shot.styles);
}

function initTakeDraft(take) {
  if (!take) return;
  takeDraft.prompt = take.prompt || '';
  takeDraft.modelId = take.model_id || '';
  takeDraft.duration = Number(take.duration || 5);
  takeDraft.serviceTier = take.service_tier || 'standard';
  takeDraft.executionExpiresAfter = Number(take.expires_after || 86400) || 86400;
  takeDraft.chainFromPrev = !!take.chain_from_prev;
  takeDraft.generateAudio = !!take.generate_audio;
}

function ensureAssetDraft(catalog) {
  if (!assetDraftById[catalog.id]) {
    assetDraftById[catalog.id] = {
      name: catalog.name || '',
      prompt: catalog.prompt || '',
      inputImages: '',
    };
  }
}

function getAssetDraft(catalog) {
  ensureAssetDraft(catalog);
  return assetDraftById[catalog.id];
}

function ensureFrameDraft(shotId, frameType, fallbackPrompt = '') {
  const key = `${shotId}-${frameType}`;
  if (!frameDraftByKey[key]) {
    frameDraftByKey[key] = {
      prompt: fallbackPrompt || '',
      inputImages: '',
    };
  }
}

function getFrameDraft(shotId, frameType, fallbackPrompt = '') {
  ensureFrameDraft(shotId, frameType, fallbackPrompt);
  return frameDraftByKey[`${shotId}-${frameType}`];
}

function addRefRow(key) {
  shotDraft[key].push({ id: '', name: '', prompt: '' });
}

function removeRefRow(key, index) {
  shotDraft[key].splice(index, 1);
  if (shotDraft[key].length === 0) {
    shotDraft[key].push({ id: '', name: '', prompt: '' });
  }
}

async function handleCreateShot() {
  try {
    await workspace.createShot(0);
    appMessage.success(t('msg.shot_created'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.shot_create_failed')));
  }
}

async function handleSaveShot() {
  if (!selectedShot.value) return;
  try {
    await workspace.saveShotMetadata({
      storyboard_id: selectedShot.value.id,
      shot_no: shotDraft.shot_no,
      shot_size: shotDraft.shot_size,
      camera_movement: shotDraft.camera_movement,
      frame_content: shotDraft.frame_content,
      start_frame_prompt: shotDraft.start_frame_prompt,
      end_frame_prompt: shotDraft.end_frame_prompt,
      video_prompt: shotDraft.video_prompt,
      needs_end_frame: !!shotDraft.needs_end_frame,
      needs_tail_chain: !!shotDraft.needs_tail_chain,
      sound_design: shotDraft.sound_design,
      estimated_duration: Number(shotDraft.estimated_duration || 5),
      duration_fine: 0,
      characters: shotDraft.characters.filter((r) => r.id || r.name || r.prompt),
      scenes: shotDraft.scenes.filter((r) => r.id || r.name || r.prompt),
      elements: shotDraft.elements.filter((r) => r.id || r.name || r.prompt),
      styles: shotDraft.styles.filter((r) => r.id || r.name || r.prompt),
    });
    appMessage.success(t('msg.shot_saved'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.save_failed')));
  }
}

async function handleDeleteShot() {
  if (!selectedShot.value) return;
  const confirmed = await confirmAction({
    title: t('btn.delete'),
    content: t('confirm.delete_shot'),
    positiveText: t('btn.delete'),
    negativeText: t('btn.cancel'),
  });
  if (!confirmed) return;
  try {
    await workspace.deleteShot(selectedShot.value.id);
    appMessage.success(t('msg.shot_deleted'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.delete_failed')));
  }
}

async function handleMergeShot() {
  if (!selectedShot.value) return;
  try {
    await workspace.mergeShot(selectedShot.value.id);
    appMessage.success(t('msg.shot_merged'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.merge_failed')));
  }
}

async function handleSplitShot() {
  if (!selectedShot.value) return;
  const second = await promptAction({
    title: t('btn.split'),
    content: t('prompt.split_shot'),
    placeholder: t('prompt.split_shot'),
    positiveText: t('btn.split'),
    negativeText: t('btn.cancel'),
  });
  if (second === null) return;
  try {
    await workspace.splitShot(selectedShot.value.id, second);
    appMessage.success(t('msg.shot_split'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.split_failed')));
  }
}

async function handleLoadSourceFile() {
  try {
    await workspace.selectStoryboardSourceFile();
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.import_failed')));
  }
}

async function handleDecompose() {
  if (decomposeLoading.value) return;
  decomposeLoading.value = true;
  try {
    if (!appSettings.loaded) {
      await appSettings.loadSettings();
    }
    const settingsSnapshot = JSON.parse(JSON.stringify(appSettings.settings || {}));
    await workspace.decomposeStoryboard(settingsSnapshot);
    panelMode.value = 'assets';
    assetTab.value = 'character';
    appMessage.success(t('msg.decompose_done'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.decompose_failed')));
  } finally {
    decomposeLoading.value = false;
  }
}

async function handleSaveAsset(catalogId) {
  const draft = assetDraftById[catalogId];
  try {
    await workspace.updateAssetCatalog(catalogId, draft?.name || '', draft?.prompt || '');
    appMessage.success(t('msg.asset_saved'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.asset_save_failed')));
  }
}

async function handleUploadAsset(catalogId) {
  try {
    await workspace.uploadAssetImage(catalogId);
    appMessage.success(t('msg.upload_done'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.upload_failed')));
  }
}

async function handleGenerateAsset(catalogId) {
  const draft = assetDraftById[catalogId];
  try {
    await workspace.generateAssetImage(catalogId, draft?.prompt || '', parseMultilineList(draft?.inputImages || ''));
    appMessage.success(t('msg.asset_generate_submitted'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.asset_generate_failed')));
  }
}

async function handleToggleAssetGood(versionId) {
  try {
    await workspace.toggleAssetVersionGood(versionId);
    appMessage.success(t('msg.good_updated'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.good_update_failed')));
  }
}

async function handleUploadFrame(shotId, frameType) {
  try {
    await workspace.uploadShotFrame(shotId, frameType);
    appMessage.success(t('msg.frame_upload_done'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.frame_upload_failed')));
  }
}

async function handleGenerateFrame(shotId, frameType) {
  const key = `${shotId}-${frameType}`;
  const draft = frameDraftByKey[key] || { prompt: '', inputImages: '' };
  try {
    await workspace.generateShotFrame(shotId, frameType, draft.prompt, parseMultilineList(draft.inputImages));
    appMessage.success(t('msg.frame_generate_submitted'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.frame_generate_failed')));
  }
}

async function handleToggleFrameGood(versionId) {
  try {
    await workspace.toggleShotFrameGood(versionId);
    appMessage.success(t('msg.frame_good_updated'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.frame_good_failed')));
  }
}

async function handleSaveTake() {
  if (!selectedShot.value) return;
  try {
    await workspace.saveTakeAsNew({
      storyboardId: selectedShot.value.id,
      prompt: takeDraft.prompt,
      modelId: takeDraft.modelId,
      duration: takeDraft.duration,
      generateAudio: takeDraft.generateAudio,
      serviceTier: takeDraft.serviceTier,
      executionExpiresAfter: takeDraft.serviceTier === 'flex' ? Math.max(60, Number(takeDraft.executionExpiresAfter || 86400)) : 0,
      chainFromPrev: takeDraft.chainFromPrev,
      firstFramePath: takeDraft.chainFromPrev ? '' : (selectedShot.value.active_start_frame?.image_path || ''),
      lastFramePath: selectedShot.value.needs_end_frame !== false ? (selectedShot.value.active_end_frame?.image_path || '') : '',
    });
    appMessage.success(t('msg.take_saved'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.take_save_failed')));
  }
}

async function handleGenerateTake(takeId) {
  try {
    await workspace.generateTake(takeId);
    appMessage.success(t('msg.generate_submitted'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.generate_failed')));
  }
}

async function handleToggleGoodTake(takeId) {
  try {
    await workspace.toggleGoodTake(takeId);
    appMessage.success(t('msg.good_updated'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.action_failed')));
  }
}

async function handleExport() {
  try {
    await workspace.exportProject();
    appMessage.success(t('msg.export_triggered'));
  } catch (err) {
    appMessage.error(String(err?.message || err || t('msg.export_failed')));
  }
}

function openSettings() {
  window.dispatchEvent(new CustomEvent('spark:open-settings'));
}

watch(selectedShot, (shot) => {
  if (!shot) return;
  initShotDraft(shot);
}, { immediate: true });

watch(() => workspace.selectedTake, (take) => {
  if (!take) return;
  initTakeDraft(take);
}, { immediate: true });

watch(
  filteredCatalogs,
  (rows) => {
    rows.forEach((catalog) => ensureAssetDraft(catalog));
  },
  { immediate: true },
);

watch(
  () => workspace.storyboards,
  (shots) => {
    (shots || []).forEach((shot) => {
      ensureFrameDraft(shot.id, 'start', getFramePromptFallback(shot, 'start'));
      ensureFrameDraft(shot.id, 'end', getFramePromptFallback(shot, 'end'));
    });
  },
  { immediate: true },
);

watch(
  () => route.params.id,
  async (id) => {
    if (!id) return;
    const perfToken = perfStart();
    const detail = await workspace.fetchProjectMeta(Number(id));
    isV2.value = (detail?.project?.model_version || 'v1.x') === 'v2.0';
    workspace.stopPolling();
    if (isV2.value) return;
    await workspace.fetchWorkspace(Number(id), { preserveSelection: false });
    panelMode.value = workspace.storyboards.length === 0 ? 'breakdown' : 'workbench';
    workspace.startPolling();
    perfEnd('project.open.view', perfToken, {
      projectId: Number(id),
      shots: workspace.storyboards.length,
    });
  },
  { immediate: true },
);

onMounted(() => {
  appSettings.loadSettings().catch((err) => {
    console.error('[settings] load failed', err);
  });
  try {
    OnFileDrop((x, y, paths) => {
      void handleResolvedFileDrop(x, y, paths);
    }, true);
  } catch (err) {
    console.error('[drop] bind failed', err);
  }
  if (!isV2.value) workspace.startPolling();
});

onUnmounted(() => {
  workspace.stopPolling();
  if (highlightedCatalogTimer) {
    window.clearTimeout(highlightedCatalogTimer);
    highlightedCatalogTimer = null;
  }
  try {
    OnFileDropOff();
  } catch (err) {
    console.error('[drop] unbind failed', err);
  }
});
</script>
