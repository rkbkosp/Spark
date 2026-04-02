# Spark 性能优化清单

更新时间：2026-04-02

## 目标与边界

- 正式目标平台：`macOS`、`Windows`
- 非正式目标：`Linux`
- 当前技术栈：`Go + Wails + Vue 3 + Pinia + SQLite`
- 优化目标：
  - 保持跨平台桌面端稳定性
  - 提升大项目下的响应速度
  - 降低轮询、全量刷新、重复 IO 带来的资源浪费
  - 为 Windows 发布和验证建立可重复流程

## 现状判断

- 当前技术栈整体可继续使用，不建议为“跨平台”重写。
- 主要性能风险不在框架选型，而在实现方式：
  - Workspace 当前偏全量加载、全量刷新
  - 任务状态依赖轮询
  - SQLite 仍是默认配置
  - 下载、导出、图片处理链路有重复 IO 和不必要的内存开销
  - Windows 缺少稳定验证路径

## 优先级说明

- `P0`：应尽快处理，不做会持续影响体验或后续架构
- `P1`：高收益优化，适合在 `P0` 后紧接推进
- `P2`：中长期优化，用于继续压榨性能和稳定性

## P0 清单

### 1. 去掉浏览器原生 `alert/confirm/prompt`

- 状态：`已完成`

- 目标：
  - 统一走应用内对话框
  - 避免 WebView 平台差异导致“无响应”或体验不一致
- 涉及文件：
  - `frontend/src/App.vue`
  - `frontend/src/views/ProjectsView.vue`
  - `frontend/src/views/StoryboardView.vue`
  - `frontend/src/storyboard.js`
  - `frontend/src/errors.js`
- 执行项：
  - 新建统一对话框 helper
  - 替换所有删除确认、错误弹窗、输入弹窗
  - 将“需要输入文本”的 `prompt` 改为应用内表单弹窗
- 验收：
  - 全仓不再出现 `window.alert`、`window.confirm`、`window.prompt`
  - macOS/Windows 的确认流程一致

### 2. 将 Workspace 刷新改成增量刷新或事件推送

- 状态：`已完成`

- 目标：
  - 避免每轮状态检查都全量拉整个 workspace
  - 降低前端重渲染和后端查询压力
- 涉及文件：
  - `frontend/src/stores/workspace.js`
  - `app.go`
  - `app_v1_workspace.go`
  - `frontend/wailsjs/runtime/runtime.js`
- 执行项：
  - 将当前 `GetTakeStatus -> 再 fetchWorkspace` 的链路改成增量更新
  - 优先方案：Go 在任务状态变化时 `EventsEmit`
  - 备选方案：前端轮询 `GetTakeStatus` 后仅更新对应 take
  - 拆分接口：
    - `GetV1Workspace`：首次加载
    - `GetTake` / `ListTakes` / `GetShotFrames`：按需局部刷新
- 验收：
  - 运行中任务不再触发全量 workspace 重载
  - 同一项目下，长时间生成任务期间 CPU 和内存占用明显下降

### 3. SQLite 开启 `WAL`、`busy_timeout` 并补关键索引

- 状态：`已完成`

- 目标：
  - 降低读写锁冲突
  - 提升查询与更新性能
- 涉及文件：
  - `models/setup.go`
  - `models/models.go`
- 执行项：
  - 初始化后执行：
    - `PRAGMA journal_mode=WAL;`
    - `PRAGMA busy_timeout=5000;`
    - `PRAGMA synchronous=NORMAL;`
    - `PRAGMA temp_store=MEMORY;`
  - 为常用查询补索引：
    - `takes(status, storyboard_id, created_at)`
    - `storyboards(project_id, shot_order)`
    - `shot_frame_versions(storyboard_id, frame_type, version_no)`
    - `asset_versions(catalog_id, version_no, created_at)`
- 验收：
  - 高频生成、下载、查询并发时不易出现数据库忙或明显卡顿

### 4. 明确跨平台发布策略

- 状态：`已完成`

- 目标：
  - 尽早固定“如何产出 macOS/Windows 安装包”
  - 解决“没有 Windows 真机”的验证问题
- 推荐结论：
  - 接受“各平台原生构建包”
  - 使用 CI 产出 Windows 构建产物
  - 不要求从 macOS 本机完成完整 Windows 交叉编译闭环
- 执行项：
  - 在 GitHub Actions 中增加：
    - `macos-latest` 构建
    - `windows-latest` 构建
  - 形成 smoke test 清单：
    - 启动
    - 创建项目
    - 删除项目
    - 选择文件
    - 生成任务
    - 下载与导出
  - 准备至少一个 Windows 验证环境：
    - 云 Windows VM
    - Parallels/UTM
- 验收：
  - 每次主分支变更都可产出 macOS/Windows 包
  - Windows 支持从“理论可用”变成“可验证可回归”

## P1 清单

### 5. Workspace 默认只加载活跃版本，历史版本按需展开

- 状态：`已完成`

- 问题：
  - 当前 `GetV1Workspace` 会一次加载全部 takes、全部帧版本、全部素材版本
- 涉及文件：
  - `app_v1_workspace.go`
  - `frontend/src/views/StoryboardView.vue`
  - `frontend/src/stores/workspace.js`
- 执行项：
  - 首屏只返回：
    - 当前活跃 take
    - 当前 active start/end frame
    - 当前 active asset version
    - 每类版本总数
  - “Take Versions / 历史帧 / 历史素材”改为用户展开时单独请求
- 验收：
  - 大项目首次打开速度明显提升
  - 首屏 JSON payload 显著缩小

### 6. 项目页统计改成 SQL 聚合，不要全量拉成功任务

- 状态：`已完成`

- 问题：
  - 当前项目页统计会把所有 `Succeeded` 的 takes 拉回内存后聚合
- 涉及文件：
  - `app.go`
- 执行项：
  - 使用 SQL `COUNT/SUM/GROUP BY`
  - 将统计查询和项目列表查询拆开或缓存
- 验收：
  - 项目数、任务数增大后，项目列表页仍能快速打开

### 7. 统一下载/导出 HTTP 客户端

- 状态：`已完成`

- 问题：
  - 当前多个位置直接 `http.Get`
  - 缺少统一超时、连接池、复用策略
- 涉及文件：
  - `services/download_service.go`
  - `services/export_service.go`
  - `services/volcengine_service.go`
- 执行项：
  - 维护共享 `http.Client`
  - 设置合理 `Timeout`
  - 配置连接复用与并发上限
  - 统一错误重试策略
- 验收：
  - 连续下载/导出时网络稳定性更好
  - 避免大量短连接带来的额外开销

### 8. 优化首尾帧图片处理，减少 base64 编码成本

- 状态：`已完成`

- 问题：
  - 当前生成前会把图片读入内存再转 base64 data URL
- 涉及文件：
  - `app.go`
- 执行项：
  - 若服务端允许，优先走文件 URL 或上传后引用
  - 若必须 base64：
    - 统一压缩尺寸
    - 统一输出格式
    - 限制过大图片
    - 只在提交前编码一次
- 验收：
  - 大图输入时内存峰值下降
  - 提交任务前的等待时间缩短

### 9. 前端数据结构改为“数组 + 索引”并减少重复查找

- 状态：`已完成`

- 问题：
  - 当前多个 getter 都在数组中线性扫描对象
- 涉及文件：
  - `frontend/src/stores/workspace.js`
- 执行项：
  - 为 `storyboards`、`takes`、`catalogs` 建立 `byId` 索引
  - 降低 `selectedShot`、`selectedTake` 之类的重复扫描
  - 明确区分“排序数组”和“索引 map”
- 验收：
  - 长列表下切换 shot/take 更稳定
  - 反复切换时前端响应更快

### 10. 长列表做虚拟化

- 状态：`已完成`

- 场景：
  - 分镜列表
  - Take 列表
  - 资产库
  - 时间线
- 涉及文件：
  - `frontend/src/views/StoryboardView.vue`
  - `frontend/src/components/Board/ShotCard.vue`
  - `frontend/src/components/Timeline/TimelineTrack.vue`
- 执行项：
  - 超过阈值后启用虚拟滚动
  - 图片缩略图延迟加载
- 验收：
  - 数百条分镜或素材时滚动仍流畅

## P2 清单

### 11. 本地文件服务加缓存头并减少重复 `stat`

- 状态：`已完成`

- 涉及文件：
  - `main.go`
- 执行项：
  - 为稳定文件路径设置 `Cache-Control`
  - 避免每次请求先 `Stat` 再 `ServeFile`
  - 对下载目录内容考虑 ETag/Last-Modified

### 12. 合并重复数据库写入

- 状态：`已完成`

- 问题：
  - 某些状态更新路径存在多次 `Save`
- 涉及文件：
  - `app.go`
  - `app_v1_workspace.go`
  - `services/download_service.go`
- 执行项：
  - 合并成一次 `Updates`
  - 仅在字段变化时写库
  - 避免状态查询接口带来额外写放大

### 13. 启动阶段后台下载扫描降级

- 状态：`已完成`

- 问题：
  - 当前启动后会扫描所有成功任务并检查本地缓存
- 涉及文件：
  - `services/download_service.go`
- 执行项：
  - 只扫描最近 N 条
  - 或只扫描 `pending/failed` 记录
  - 将全库重扫改为显式后台维护任务

### 14. 项目导出链路做本地优先和并发控制

- 状态：`已完成`

- 问题：
  - 导出时仍可能重复走远程下载
- 涉及文件：
  - `services/export_service.go`
- 执行项：
  - 有本地缓存时完全走本地文件
  - 多视频导出时控制并发数
  - 对重复 URL 增加去重缓存

### 15. 增加性能观测能力

- 状态：`已完成`

- 涉及范围：
  - Go 后端
  - 前端渲染
  - SQLite
- 执行项：
  - 记录关键耗时：
    - 打开项目耗时
    - Workspace 首次加载耗时
    - 导入/拆解耗时
    - 导出耗时
  - 在开发模式加入简单 profiling 开关
  - 为慢查询和失败下载打点

## 关键指标

建议在优化前后对比以下指标：

- 冷启动时间
- 打开大项目时间
- 运行中任务每分钟的全量请求次数
- Workspace payload 大小
- 切换 shot / take 的平均响应时间
- 生成任务提交前的图片处理耗时
- 导出项目总耗时
- 内存峰值
- SQLite busy / lock 冲突次数

## 推荐推进顺序

### 第一阶段

- 去掉浏览器原生弹窗
- Workspace 增量刷新 / 事件推送
- SQLite `WAL` + `busy_timeout` + 索引
- 明确 Windows 发布策略与 CI 构建

### 第二阶段

- Workspace 按需加载历史版本
- 项目页统计 SQL 聚合
- 统一 HTTP 客户端
- 图片预处理与 base64 优化

### 第三阶段

- 前端索引化与虚拟列表
- 文件服务缓存优化
- 重复写库合并
- 启动下载扫描降级
- 性能观测完善

## 完成标准

- 项目规模增长后，首屏和切换操作没有明显退化
- 任务运行期间不会因全量刷新导致 UI 抖动
- Windows 可以通过 CI 构建并完成基础 smoke test
- 本地数据库与下载缓存的 IO 行为可预测、可监控、可调优
