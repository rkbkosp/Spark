# Spark Cross-Platform Smoke Test

更新时间：2026-04-02

## 产物来源

- `main` 分支每次变更会通过 GitHub Actions `Cross Platform Build` 产出：
  - `Spark-macos-arm64.zip`
  - `Spark-windows-amd64.zip`
- 打 tag 时继续通过现有 `Build and Release` 工作流产出正式发布包。

## 建议验证环境

- macOS：
  - 本机 Apple Silicon 设备
- Windows：
  - 优先使用云 Windows VM
  - 备选使用 Parallels Desktop 或 UTM

## Smoke Test 清单

每次主分支变更至少跑完下面的最小闭环：

1. 启动应用，确认主界面可打开，没有白屏或崩溃。
2. 创建项目，分别验证模型版本和画幅可保存。
3. 删除项目，确认确认框、删除动作和列表刷新正常。
4. 进入项目页，导入本地分镜文件，确认系统文件选择器正常。
5. 保存一个 Take 并提交生成任务，确认状态能从 `Queued/Running` 进入后续流程。
6. 下载缓存和舞台预览可正常显示本地或远程资源。
7. 导出项目，确认生成 ZIP 和 `project.fcpxml`。

## 记录建议

- 为每次 Windows 验证记录：
  - 构建号或 commit SHA
  - 验证环境
  - 是否通过上述 7 项
  - 失败截图或日志

## 当前发布策略结论

- 接受“各平台原生构建包”策略。
- 不要求从 macOS 本机完成完整 Windows 交叉编译闭环。
- Windows 可用性依赖 CI 产物加独立验证环境完成回归。
