# Spark · 多步任务型音视频创作编排工作台

**面向多镜头 AI 视频创作的开源工作台原型，将剧本拆解、资产管理、分镜生成、候选镜头优选与后期工程导出串联为可人工干预的工作流。**

基于 [火山引擎 Seedance](https://www.volcengine.com/docs/6791/1347773) API 与 LLM 构建桌面客户端，围绕“**剧本拆解 → 资产定妆 → 分镜生成 → Take 优选 → FCPXML 导出**”组织创作任务，而非仅提供单次生成入口。

## 产品定位与边界

- **目标问题**：单次生成难以组织连续多镜叙事，多轮生成后的素材与版本分散，增加后期筛选、整理和剪辑衔接的负担。
- **个人工作范围**：独立产品设计与 AI 辅助原型开发，包括结构化分镜与资产管理、镜头多版本优选、尾帧接力及时间线工程导出。
- **人机分工**：采用分步骤、可干预的创作流程；资产设定、候选镜头优选与最终剪辑仍由创作者判断，不将模型生成能力等同于无需人工干预的端到端成片能力。
- **项目状态**：已完成开源原型，现已停止作为独立通用生成编排工作台继续迭代，保留源码与工作流设计供运行、研究和复用，后续探索转向既有剪辑协作链路中的轻量工具。

## 功能特性

- 📁 **项目管理**：创建和管理多个视频项目，项目创建时固定画幅（如 16:9 / 9:16）。
- 🧭 **三面板工作流（达芬奇式）**：
  - **分镜拆解**：支持 Markdown / TXT / CSV / TSV / XLSX 导入，调用 LLM 自动拆解为结构化分镜 JSON。
  - **资产管理**：角色/场景/元素/风格与分镜首尾帧统一管理，支持版本化、Good 标记、上传与 AI 生成（可重试抽卡）。
  - **制作工作台**：三栏制作视图（分镜与 Take 列表、舞台预览、参数面板）+ 时间线可视化 + 导出。
- 🤖 **分镜解析 Provider 可选**：分镜拆解时可按次指定 API 提供商、API Key、Base URL、模型，不影响全局设置。
- 🔢 **Take 版本管理**：每个分镜支持多版本生成，对比并标记 Good Take。
- 🔗 **镜头接力**：支持“接力上一分镜尾帧”以增强连续性。
- 🚀 **在线/离线推理**：支持 `standard`（在线）与 `flex`（离线）模式，离线模式支持超时秒数配置。
- 🎵 **音效生成**：支持生成音效（仅适用于支持音频的模型）。
- 📦 **本地缓存**：成功视频与尾帧自动下载缓存，优先使用本地文件预览。
- 🎬 **FCPXML 导出**：导出项目成功片段为 ZIP，包含 `project.fcpxml`（兼容 DaVinci Resolve / FCP 工作流）。
- 🌐 **多语言**：中英文界面切换。
- 🖥️ **桌面应用**：基于 Wails，支持 macOS / Windows / Linux。

## 技术栈

- **后端**：Go + GORM + [Wails v2](https://wails.io/)
- **前端**：Vue 3 (Composition API) + Vite + Pinia + Vue Router + TailwindCSS + Naive UI
- **数据库**：SQLite
- **模型调用**：Volcengine Ark Runtime SDK + OpenAI-compatible HTTP 接口（用于分镜拆解）

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)
  - `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- API Key（至少需要火山视觉模型权限）

### 从源码构建

```bash
# 克隆项目
git clone https://github.com/rkbkosp/Spark.git
cd Spark

# 开发模式（热重载）
wails dev

# 构建桌面应用
wails build
```

首次启动后可在右上角 **Settings** 配置全局 `ARK_API_KEY`。

## 1.x 工作流说明

### 1) 分镜拆解

- 输入来源：Markdown / TXT / CSV / TSV / XLSX（首个工作表）。
- 输出结构字段（可手动修改）：
  - 镜号、景别、运镜、画面内容
  - 人物（`id/name/prompt`，其中 `prompt` 固定为“人物正面正脸+背面双视图；年龄；性别；国籍；身份；外形；服装；发型；气质；时代/材质风格；画风”，即使剧情只写背影/无脸也要给正脸）
  - 场景（`id/name/prompt`，不同机位角度可视为不同场景；`prompt` 只能描述静态环境、空间、陈设、材质与固定光线状态，不得包含人物、身体部位、动作或前后变化）
  - 特殊元素（`id/name/prompt`，`prompt` 只描述静态道具/物件本身，不写人物交互和动作）
  - 风格（`id/name/prompt`，`prompt` 只描述风格语言，用于辅助生成场景参考图和首尾帧）
  - 声音设计（可空）
  - 预估时长（5 或 10 秒）
- 编辑操作：保存、拆分、并入下一镜、删除。

### 2) 资产管理

- 资产分类：角色库 / 场景库 / 物品库 / 风格参考 / 分镜首尾帧。
- 每个资产（或首尾帧）支持：
  - 多版本
  - Good 标记（优先级高于“最新版本”）
  - 本地上传
  - AI 生成（单图/多图输入到单图输出）
  - 重试抽卡

### 3) 制作工作台

- 左栏：分镜列表 + Take 切换 + 引用素材缩略图。
- 中栏：主预览、上一镜尾帧/本镜首尾帧、Take 状态与 Good 标记。
- 右栏：参数编辑并保存新 Take（模型、时长、推理模式、音效、接力、离线超时等）。
- 底部：时间线轨道（接力关系显示 `🔗`）+ 常驻导出按钮。

## 分镜拆解 Provider 配置

分镜拆解时支持以下 Provider（按次生效）：

- `ark_default`
  - 使用全局 Settings 中的 API Key。
  - Base URL 与 Key 在拆解面板中只读。
- `ark_custom`
  - 在拆解面板填入独立 Ark API Key / Base URL / 模型。
- `openai_compatible`
  - 分镜拆解时可填写独立 API Key / Base URL / 模型。

说明：这些配置仅用于“分镜拆解”，不会覆盖全局 Settings。

## 视频生成参数说明

### 推理模式（Service Tier）

- `standard`（在线推理）：低时延、适合实时性场景。
- `flex`（离线推理）：成本更低，适合时延不敏感场景。

实现细节：

- 当 `service_tier = standard` 时，请求中不会提交 `service_tier` 字段。
- 当 `service_tier = flex` 时，会提交：
  - `service_tier = "flex"`
  - `execution_expires_after`（离线任务超时秒数）

### 音效生成（Generate Audio）

- 默认关闭。
- 仅当目标模型支持音频时可开启。

### 画幅与时长

- 画幅在项目创建时固定，后续不允许修改。
- 时长当前为 5 秒或 10 秒。

## 项目结构

```text
Spark/
├── main.go                     # Wails 应用入口
├── app.go                      # 核心应用逻辑（项目/分镜/Take/生成/导出）
├── app_v1_workspace.go         # 1.x 三面板工作流接口（分镜拆解/资产管理/工作台）
├── wails.json                  # Wails 配置
├── config/
│   ├── config.go               # 模型配置加载
│   └── models.json             # 模型定义和定价
├── models/
│   ├── models.go               # Project/Storyboard/Take/AssetCatalog/ShotFrameVersion 等
│   └── setup.go                # 数据库初始化与迁移
├── services/
│   ├── volcengine_service.go   # 火山引擎 API 封装
│   ├── download_service.go     # 资源下载缓存
│   └── export_service.go       # ZIP + FCPXML 导出
├── frontend/
│   ├── index.html
│   ├── package.json
│   └── src/
│       ├── main.js             # Vue 应用入口
│       ├── App.vue             # 根组件
│       ├── router/             # 前端路由
│       ├── stores/             # Pinia 状态管理
│       ├── views/              # 页面视图（项目页 / 工作台）
│       ├── layouts/            # 三栏工作台布局
│       ├── components/         # ShotCard/Monitor/Timeline 等组件
│       ├── storyboard.js       # 旧版 1.x 三面板（迁移期保留）
│       ├── storyboard_v2.js    # v2.0 占位页
│       ├── i18n.js
│       └── style.css
├── uploads/                    # 用户上传图片
└── downloads/                  # 视频与帧缓存
```

## 支持的模型（示例）

- `doubao-seedance-1-5-pro-251215`：Seedance 1.5 Pro（支持音频）
- `doubao-seedance-1-0-pro-fast-251015`：Seedance 1.0 Pro Fast

以 `config/models.json` 为准。

## 注意事项

1. 请确认 API Key 具备对应模型权限。
2. `flex` 离线推理建议设置合理超时时间，超时任务会自动终止。
3. 缓存目录：上传资源在 `uploads/`，下载资源在 `downloads/`。

## License

MIT License
