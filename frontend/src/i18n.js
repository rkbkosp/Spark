export const i18nData = {
  en: {
    'app.title': 'Spark (火种)',
    'common.loading': 'Loading...',

    'nav.settings': 'Settings',

    'settings.title': 'Settings',
    'settings.language': 'Language',
    'settings.apikey': 'API Key',
    'settings.apikey.placeholder': 'Enter new API Key',
    'settings.apikey.hint': 'Updating this will restart the client connection.',
    'settings.apikey.required': 'Please enter an API Key first',
    'settings.apikey.updated': 'API Key updated',
    'settings.apikey.update_failed': 'Failed to update API Key',

    'btn.cancel': 'Cancel',
    'btn.save': 'Save',
    'btn.delete': 'Delete',
    'btn.download': 'Download',
    'btn.upload': 'Upload',
    'btn.generate': 'Generate',
    'btn.retry': 'Retry',
    'btn.export': 'Export',
    'btn.import': 'Import',
    'btn.open': 'Open',
    'btn.create': 'Create',
    'btn.add': 'Add',
    'btn.remove': 'Remove',
    'btn.merge': 'Merge',
    'btn.split': 'Split',
    'btn.mark_good': 'Mark Good',
    'btn.unmark_good': 'Unmark Good',

    'footer.text': '&copy; 2026 Spark',

    'status.idle': 'Idle',
    'status.queued': 'Queued',
    'status.running': 'Running',
    'status.succeeded': 'Succeeded',
    'status.completed': 'Completed',
    'status.failed': 'Failed',
    'status.canceled': 'Canceled',

    'projects.title': 'Projects',
    'projects.subtitle': 'Manage your Seedance projects',
    'projects.create.placeholder': 'New Project Name',
    'projects.create.btn': 'Create',
    'projects.open': 'Open',
    'projects.version': 'Model Version',
    'projects.ratio': 'Aspect Ratio',
    'projects.version.v2': 'Seedance 2.0',
    'projects.version.v1': 'Seedance 1.5 & earlier',
    'projects.meta': 'ID {id} · {ratio}',
    'projects.delete_confirm': 'Delete this project?',
    'projects.load_failed': 'Failed to load projects',
    'projects.create_failed': 'Failed to create project',
    'projects.delete_failed': 'Failed to delete project',
    'projects.stats.title': 'Cost Overview',
    'projects.stats.total_videos': 'Total Videos',
    'projects.stats.total_tokens': 'Total Tokens',
    'projects.stats.output_tokens': 'Output Tokens',
    'projects.stats.total_cost': 'Total Cost',
    'projects.stats.estimated': 'Estimated',
    'projects.stats.total_savings': 'Total Savings',
    'projects.stats.vs_platform_price': 'vs Platform Price',

    'sb.back': 'Back to Projects',
    'sb.scene': 'Storyboard',
    'sb.prompt': 'Prompt',
    'sb.first_frame': 'First Frame',
    'sb.last_frame': 'Last Frame',
    'sb.model': 'Model',
    'sb.ratio': 'Ratio',
    'sb.duration': 'Duration',
    'sb.generating': 'Generating...',
    'sb.failed': 'Generation Failed',
    'sb.start_gen': 'Generate Video',
    'sb.new': 'Add New Storyboard',
    'sb.desc_placeholder': 'Describe your scene in detail...',
    'sb.desc_hint': 'Detailed descriptions yield better results.',
    'sb.upload_img': 'Select Image',
    'sb.add_btn': 'Add Storyboard',
    'sb.confirm_delete': 'Delete this storyboard?',
    'sb.retry': 'Retry',
    'sb.edit': 'Edit',
    'sb.edit_title': 'Edit Storyboard',
    'sb.update_btn': 'Update',
    'sb.download_video': 'Download Video',
    'sb.download_lastframe': 'Download Last Frame',
    'sb.use_as_firstframe': 'Use as First Frame',
    'sb.export': 'Export Bundle',
    'sb.mode': 'Mode',
    'sb.audio': 'Audio',

    'workbench.back_to_projects': 'Back to Projects',
    'workbench.export_fcpxml': 'Export FCPXML',
    'workbench.panel.breakdown': 'Storyboard Breakdown',
    'workbench.panel.assets': 'Asset Library',
    'workbench.panel.workbench': 'Production Workbench',
    'workbench.shots': 'Shots',
    'workbench.create_shot': '+ New Shot',
    'workbench.shot_editor': 'Shot Editor',
    'workbench.no_shots': 'No shots yet',
    'workbench.source_import': 'Text / Excel Import',
    'workbench.import_file': 'Import File',
    'workbench.decompose': 'LLM Breakdown',
    'workbench.take_inspector': 'Take Inspector',
    'workbench.take_versions': 'Take Versions',
    'workbench.no_selected_shot': 'No shot selected',
    'workbench.no_selected_shot_take': 'Please select a shot and a take',
    'workbench.save_as_new_take': 'Save as New Take',
    'workbench.generate_current_take': 'Generate Current Take',
    'workbench.merge_next': 'Merge into Next Shot',
    'workbench.retry_draw': 'Retry Draw',
    'workbench.field.shot_no': 'Shot No.',
    'workbench.field.shot_size': 'Shot Size',
    'workbench.field.camera_movement': 'Camera Movement',
    'workbench.field.frame_content': 'Frame Content',
    'workbench.field.sound_design': 'Sound Design',
    'workbench.field.name': 'Name',
    'workbench.field.prompt': 'Prompt',
    'workbench.field.input_images': 'Input Image URLs',
    'workbench.field.input_images_multiline': 'Input Image URLs (one per line)',
    'workbench.field.frame_prompt': 'Frame Prompt',
    'workbench.field.video_prompt': 'Video Prompt',
    'workbench.field.llm_model': 'LLM Model',
    'workbench.field.base_url': 'Base URL',
    'workbench.field.separate_api_key': 'Dedicated API Key',
    'workbench.field.replace_existing': 'Replace existing shots',
    'workbench.field.source_text': 'Paste markdown text here, or import a file first',
    'workbench.frame.start': 'Start Frame',
    'workbench.frame.end': 'End Frame',
    'workbench.chain_prev': 'Chain from previous shot tail frame',
    'workbench.generate_audio': 'Generate synced audio',
    'workbench.asset.empty': 'No assets in this category yet',
    'workbench.project_loading': 'Loading...',

    'workbench.provider.ark_default': 'Global Ark',
    'workbench.provider.ark_custom': 'Custom Ark',
    'workbench.provider.openai_compatible': 'OpenAI Compatible',

    'workbench.service_tier.standard': 'Online Inference (standard)',
    'workbench.service_tier.flex': 'Offline Inference (flex)',

    'catalog.character': 'Characters',
    'catalog.scene': 'Scenes',
    'catalog.element': 'Props',
    'catalog.style': 'Styles',
    'catalog.frames': 'Start / End Frames',

    'ref.characters': 'Characters',
    'ref.scenes': 'Scenes',
    'ref.elements': 'Special Elements',
    'ref.styles': 'Styles',

    'timeline.title': 'Timeline',
    'stage.title': 'Stage Monitor',
    'stage.no_preview': 'No preview available',
    'stage.last_frame_alt': 'Last frame',

    'shot.default_title': 'Shot {id}',
    'shot.empty_description': 'No frame description yet',

    'take.default_title': 'Take #{id}',

    'msg.shot_created': 'Shot created',
    'msg.project_deleted': 'Project deleted',
    'msg.shot_create_failed': 'Failed to create shot',
    'msg.shot_saved': 'Shot saved',
    'msg.save_failed': 'Save failed',
    'msg.shot_deleted': 'Shot deleted',
    'msg.delete_failed': 'Delete failed',
    'msg.shot_merged': 'Merged into next shot',
    'msg.merge_failed': 'Merge failed',
    'msg.shot_split': 'Shot split successfully',
    'msg.split_failed': 'Split failed',
    'msg.import_failed': 'Import failed',
    'msg.decompose_done': 'Breakdown complete',
    'msg.decompose_failed': 'Breakdown failed',
    'msg.asset_saved': 'Asset saved',
    'msg.asset_save_failed': 'Failed to save asset',
    'msg.upload_done': 'Upload complete',
    'msg.upload_failed': 'Upload failed',
    'msg.asset_generate_submitted': 'Asset generation submitted',
    'msg.asset_generate_failed': 'Asset generation failed',
    'msg.good_updated': 'Good status updated',
    'msg.good_update_failed': 'Failed to update Good status',
    'msg.frame_upload_done': 'Frame upload complete',
    'msg.frame_upload_failed': 'Frame upload failed',
    'msg.frame_generate_submitted': 'Frame generation submitted',
    'msg.frame_generate_failed': 'Frame generation failed',
    'msg.frame_good_updated': 'Frame Good status updated',
    'msg.frame_good_failed': 'Failed to update frame Good status',
    'msg.take_saved': 'Saved as a new take',
    'msg.take_save_failed': 'Failed to save take',
    'msg.generate_submitted': 'Generation submitted',
    'msg.generate_failed': 'Generation failed',
    'msg.action_failed': 'Action failed',
    'msg.export_triggered': 'Export started',
    'msg.export_failed': 'Export failed',

    'prompt.split_shot': 'Enter the visual content for the second shot after splitting',
    'confirm.delete_shot': 'Delete this shot?',

    'workspace.load_failed': 'Failed to load workspace',
    'workspace.apikey_missing': '[E_APIKEY_MISSING] API Key is not configured. Please fill it in from Settings first.',
    'workspace.source_required': 'Please enter storyboard text or import a file first',
    'workspace.separate_apikey_required': 'Please enter a dedicated API Key first',

    'error.unknown': 'Unknown error',
    'error.hint.apikey_missing': 'Suggestion: open Settings in the top-right corner and fill in a valid, non-expired API Key.',
    'error.hint.unauthorized': 'Suggestion: the API Key may be invalid or unauthorized. Update it in Settings and try again.',
    'error.hint.rate_limit': 'Suggestion: requests may be rate-limited. Wait 30-60 seconds before retrying, or reduce concurrency.',
    'error.hint.timeout': 'Suggestion: the network may be unstable. Check your proxy/network and retry. For offline flex jobs, consider a higher timeout.',
    'error.hint.network': 'Suggestion: check your network/proxy settings and confirm the server endpoint is reachable.',

    'legacy.v2_load_failed': 'Failed to load the v2 page: {message}',

    'v2.coming_soon': 'Seedance 2.0 - Coming Soon',
    'v2.description': 'The Seedance 2.0 workflow and storyboard interface is under development. This page will be updated with new capabilities once the Volcengine Seedance 2.0 API is released.',
    'v2.expected_features': 'Expected Features:',
    'v2.feature_1': 'New generation model with enhanced quality',
    'v2.feature_2': 'Updated workflow and storyboard interface',
    'v2.feature_3': 'New API parameters and capabilities',
    'v2.feature_4': 'Improved video generation options',
  },
  zh: {
    'app.title': 'Spark (火种)',
    'common.loading': '加载中...',

    'nav.settings': '设置',

    'settings.title': '设置',
    'settings.language': '界面语言',
    'settings.apikey': 'API Key',
    'settings.apikey.placeholder': '输入新的 API Key',
    'settings.apikey.hint': '更新此项将重置客户端连接。',
    'settings.apikey.required': '请先填写 API Key',
    'settings.apikey.updated': 'API Key 已更新',
    'settings.apikey.update_failed': '更新 API Key 失败',

    'btn.cancel': '取消',
    'btn.save': '保存',
    'btn.delete': '删除',
    'btn.download': '下载',
    'btn.upload': '上传',
    'btn.generate': '生成',
    'btn.retry': '重试',
    'btn.export': '导出',
    'btn.import': '导入',
    'btn.open': '打开',
    'btn.create': '创建',
    'btn.add': '新增',
    'btn.remove': '移除',
    'btn.merge': '合并',
    'btn.split': '拆分',
    'btn.mark_good': '标记 Good',
    'btn.unmark_good': '取消 Good',

    'footer.text': '&copy; 2026 Spark',

    'status.idle': '空闲',
    'status.queued': '排队中',
    'status.running': '运行中',
    'status.succeeded': '成功',
    'status.completed': '完成',
    'status.failed': '失败',
    'status.canceled': '已取消',

    'projects.title': '项目列表',
    'projects.subtitle': '管理你的 Seedance 项目',
    'projects.create.placeholder': '新项目名称',
    'projects.create.btn': '创建',
    'projects.open': '打开',
    'projects.version': '模型版本',
    'projects.ratio': '视频比例',
    'projects.version.v2': 'Seedance 2.0',
    'projects.version.v1': 'Seedance 1.5 及之前版本',
    'projects.meta': 'ID {id} · {ratio}',
    'projects.delete_confirm': '确认删除该项目？',
    'projects.load_failed': '加载项目失败',
    'projects.create_failed': '创建项目失败',
    'projects.delete_failed': '删除项目失败',
    'projects.stats.title': '开支统计',
    'projects.stats.total_videos': '总视频数',
    'projects.stats.total_tokens': '总 Token',
    'projects.stats.output_tokens': '输出 Token',
    'projects.stats.total_cost': '总成本',
    'projects.stats.estimated': '估算',
    'projects.stats.total_savings': '总节省',
    'projects.stats.vs_platform_price': '对比平台价格',

    'sb.back': '返回项目列表',
    'sb.scene': '分镜',
    'sb.prompt': '提示词',
    'sb.first_frame': '首帧 (起始)',
    'sb.last_frame': '尾帧 (结束)',
    'sb.model': '模型',
    'sb.ratio': '比例',
    'sb.duration': '时长',
    'sb.generating': '生成中...',
    'sb.failed': '生成失败',
    'sb.start_gen': '开始生成',
    'sb.new': '添加新分镜',
    'sb.desc_placeholder': '详细描述您的分镜内容...',
    'sb.desc_hint': '描述得越详细，效果越好。',
    'sb.upload_img': '选择图片',
    'sb.add_btn': '添加分镜',
    'sb.confirm_delete': '确定删除该分镜吗？',
    'sb.retry': '重试',
    'sb.edit': '编辑',
    'sb.edit_title': '编辑分镜',
    'sb.update_btn': '更新',
    'sb.download_video': '下载视频',
    'sb.download_lastframe': '下载尾帧',
    'sb.use_as_firstframe': '用作首帧',
    'sb.export': '导出素材包',
    'sb.mode': '模式',
    'sb.audio': '音频',

    'workbench.back_to_projects': '返回项目',
    'workbench.export_fcpxml': '导出 FCPXML',
    'workbench.panel.breakdown': '分镜拆解',
    'workbench.panel.assets': '资产管理',
    'workbench.panel.workbench': '制作工作台',
    'workbench.shots': '分镜列表',
    'workbench.create_shot': '+ 新建分镜',
    'workbench.shot_editor': '分镜编辑',
    'workbench.no_shots': '暂无分镜',
    'workbench.source_import': '文本 / Excel 导入',
    'workbench.import_file': '导入文件',
    'workbench.decompose': 'LLM 拆解',
    'workbench.take_inspector': 'Take 检查器',
    'workbench.take_versions': 'Take 版本',
    'workbench.no_selected_shot': '暂无选中分镜',
    'workbench.no_selected_shot_take': '请选择分镜和 Take',
    'workbench.save_as_new_take': '保存为新 Take',
    'workbench.generate_current_take': '生成当前 Take',
    'workbench.merge_next': '并入下一镜',
    'workbench.retry_draw': '重试抽卡',
    'workbench.field.shot_no': '镜号',
    'workbench.field.shot_size': '景别',
    'workbench.field.camera_movement': '运镜',
    'workbench.field.frame_content': '画面内容',
    'workbench.field.sound_design': '声音设计',
    'workbench.field.name': '名称',
    'workbench.field.prompt': '提示词',
    'workbench.field.input_images': '输入图 URL',
    'workbench.field.input_images_multiline': '输入图 URL（多行）',
    'workbench.field.frame_prompt': '帧提示词',
    'workbench.field.video_prompt': '视频提示词',
    'workbench.field.llm_model': 'LLM 模型',
    'workbench.field.base_url': 'Base URL',
    'workbench.field.separate_api_key': '独立 API Key',
    'workbench.field.replace_existing': '覆盖当前分镜',
    'workbench.field.source_text': '粘贴 markdown 文本，或先点击导入文件',
    'workbench.frame.start': '首帧',
    'workbench.frame.end': '尾帧',
    'workbench.chain_prev': '接力上一镜尾帧',
    'workbench.generate_audio': '同步音效',
    'workbench.asset.empty': '该分类暂无资产',
    'workbench.project_loading': '加载中...',

    'workbench.provider.ark_default': '全局 Ark',
    'workbench.provider.ark_custom': '自定义 Ark',
    'workbench.provider.openai_compatible': 'OpenAI Compatible',

    'workbench.service_tier.standard': '在线推理 (standard)',
    'workbench.service_tier.flex': '离线推理 (flex)',

    'catalog.character': '角色库',
    'catalog.scene': '场景库',
    'catalog.element': '物品库',
    'catalog.style': '风格库',
    'catalog.frames': '首尾帧',

    'ref.characters': '人物',
    'ref.scenes': '场景',
    'ref.elements': '特殊元素',
    'ref.styles': '风格',

    'timeline.title': '时间线',
    'stage.title': '预览监视器',
    'stage.no_preview': '暂无可预览素材',
    'stage.last_frame_alt': '尾帧',

    'shot.default_title': '镜头 {id}',
    'shot.empty_description': '未填写画面描述',

    'take.default_title': 'Take #{id}',

    'msg.shot_created': '已新建分镜',
    'msg.project_deleted': '项目已删除',
    'msg.shot_create_failed': '新建分镜失败',
    'msg.shot_saved': '分镜已保存',
    'msg.save_failed': '保存失败',
    'msg.shot_deleted': '已删除分镜',
    'msg.delete_failed': '删除失败',
    'msg.shot_merged': '已并入下一镜',
    'msg.merge_failed': '合并失败',
    'msg.shot_split': '拆分成功',
    'msg.split_failed': '拆分失败',
    'msg.import_failed': '导入失败',
    'msg.decompose_done': '拆解完成',
    'msg.decompose_failed': '拆解失败',
    'msg.asset_saved': '资产已保存',
    'msg.asset_save_failed': '保存资产失败',
    'msg.upload_done': '上传完成',
    'msg.upload_failed': '上传失败',
    'msg.asset_generate_submitted': '资产生成已提交',
    'msg.asset_generate_failed': '资产生成失败',
    'msg.good_updated': '已更新 Good 状态',
    'msg.good_update_failed': '设置 Good 失败',
    'msg.frame_upload_done': '帧上传完成',
    'msg.frame_upload_failed': '帧上传失败',
    'msg.frame_generate_submitted': '帧生成已提交',
    'msg.frame_generate_failed': '帧生成失败',
    'msg.frame_good_updated': '帧 Good 状态已更新',
    'msg.frame_good_failed': '设置帧 Good 失败',
    'msg.take_saved': '已保存为新 Take',
    'msg.take_save_failed': '保存 Take 失败',
    'msg.generate_submitted': '生成任务已提交',
    'msg.generate_failed': '生成失败',
    'msg.action_failed': '操作失败',
    'msg.export_triggered': '导出任务已触发',
    'msg.export_failed': '导出失败',

    'prompt.split_shot': '请输入拆分后第二镜的画面内容',
    'confirm.delete_shot': '确认删除这个分镜？',

    'workspace.load_failed': '加载工作台失败',
    'workspace.apikey_missing': '[E_APIKEY_MISSING] 未配置 API Key，请先在设置中填写。',
    'workspace.source_required': '请先输入分镜文案或导入文件',
    'workspace.separate_apikey_required': '请先填写独立 API Key',

    'error.unknown': '未知错误',
    'error.hint.apikey_missing': '建议：打开右上角【设置】填写 API Key；确认 Key 有效且未过期。',
    'error.hint.unauthorized': '建议：API Key 可能无效或无权限；请在【设置】更新正确的 Key。',
    'error.hint.rate_limit': '建议：请求过于频繁或被限流；稍等 30-60 秒后重试，或降低并发操作。',
    'error.hint.timeout': '建议：网络可能不稳定；请检查代理或网络后重试。离线 flex 任务可适当提高超时。',
    'error.hint.network': '建议：检查网络或代理配置，确认可以访问服务端地址。',

    'legacy.v2_load_failed': '加载 v2 页面失败：{message}',

    'v2.coming_soon': 'Seedance 2.0 - 即将推出',
    'v2.description': 'Seedance 2.0 的工作流和故事板界面正在开发中。等火山引擎 Seedance 2.0 API 发布后，此页面将更新新功能。',
    'v2.expected_features': '预期功能：',
    'v2.feature_1': '新一代高质量生成模型',
    'v2.feature_2': '全新的工作流和故事板界面',
    'v2.feature_3': '新的 API 参数和能力',
    'v2.feature_4': '改进的视频生成选项',
  },
};

function formatTemplate(template, params = {}) {
  return String(template).replace(/\{(\w+)\}/g, (_, key) => {
    if (Object.prototype.hasOwnProperty.call(params, key)) {
      return String(params[key]);
    }
    return `{${key}}`;
  });
}

function getMessages(lang = getLanguage()) {
  return i18nData[lang] || i18nData.en;
}

export function getLanguage() {
  let lang = localStorage.getItem('seedance_lang');
  if (!lang) {
    const browserLang = navigator.language || navigator.userLanguage;
    if (browserLang.toLowerCase().startsWith('zh')) {
      lang = 'zh';
    } else {
      lang = 'en';
    }
  }
  return lang;
}

export function getLocaleTag() {
  return getLanguage() === 'zh' ? 'zh-CN' : 'en-US';
}

export function setLanguage(lang) {
  localStorage.setItem('seedance_lang', lang);
}

export function t(key, params = {}) {
  const messages = getMessages();
  const fallback = i18nData.en;
  const value = messages[key] ?? fallback[key] ?? key;
  return typeof value === 'string' ? formatTemplate(value, params) : value;
}

export function translateStatus(status) {
  const normalized = String(status || '').trim().toLowerCase();
  if (!normalized) return t('status.idle');

  const messages = getMessages();
  const fallback = i18nData.en;
  const key = `status.${normalized}`;
  const value = messages[key] ?? fallback[key];
  return value ? formatTemplate(value) : String(status);
}

export function applyLanguage() {
  const data = getMessages();

  document.querySelectorAll('[data-i18n]').forEach((el) => {
    const key = el.getAttribute('data-i18n');
    if (data[key]) {
      if (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA') {
        el.placeholder = data[key];
      } else {
        el.innerHTML = data[key];
      }
    }
  });

  const sel = document.getElementById('lang-selector');
  if (sel) sel.value = getLanguage();
}
