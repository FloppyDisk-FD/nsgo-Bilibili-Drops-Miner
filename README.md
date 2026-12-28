# Bilibili Drops Miner (NSGo)

使用 [NSGo](https://github.com/nsgo-dev/nsgo) (`v0.7.0`) 纯 Go 重写的跨平台 B 站直播掉宝 / 观看时长挂机工具，基于 [mi0e/BiliBiliDropsMiner](https://github.com/mi0e/BiliBiliDropsMiner) 的协议与功能设计。

## 特性

- **各平台原生 UI 组件**：
  - **iOS**：系统 `UITabBar` + `UINavigationBar`（大标题、滚动模糊、SF Symbols）+ `UISwitch` + 底部 Sheet + 触觉反馈
  - **Android**：Material `NavigationBar` + `TopAppBar` + Material 3 `Switch` + Material You 动态取色 + 触觉反馈
  - **macOS**：侧栏半透明材质、原生菜单栏（`mod+1/2/3` 切页、启停、刷新）、状态栏托盘、`NSSwitch`、系统弹窗与文件选择器
  - **Windows / Linux**：侧栏材质、原生菜单栏、系统托盘、响应式布局（≥1000pt 侧栏 / ≥600pt 导航栏 / 窄屏底部栏）
- **完整协议与功能**：
  - WBI 签名与 `x25Kn` 心跳协议（多房间 × 多会话并发，全局 1 秒错峰建连）
  - 扫码登录（`rsc.io/qr` 纯本地渲染二维码）
  - 内置 `core.WebView` + `cx.WebCookies` + `Ref.Evaluate` 自动获取 Cookie、房间号与模式 2 任务 ID（无需外部 Selenium/浏览器驱动）
  - 纯 HTTP 静态解析模式 1 任务 ID（兼容 `EvaTabs`、`EvaPositionBox`、`EraTasklistPc` 与旧版 `__initialState`）
  - 任务进度与子里程碑展示、自动/手动领取奖励、实时观看时长（`GuardActive`）轮询
  - 通知推送：Gotify (`gotify://` / `gotifys://`)、Server 酱 (`schan://`)、企业微信群机器人 (`wecombot://`) 与应用 (`wxwork://`)
  - 敏感凭据自动脱敏，Cookie 存入系统安全凭据库（`cx.Secrets()`），其余配置支持 JSON 导入/导出（与原版 `config.example.json` 兼容）
- **配套 CLI**：`cmd/drops-cli` 与 GUI 共用同一套核心逻辑

## 开发与运行

环境要求：Go `1.27.5`+

```bash
# 热重载运行原生 GUI
go tool nsgo dev

# 生成多语言目录并执行静态检查
go tool nsgo i18n
go tool nsgo check
go tool nsgo check ./cmd/...

# 运行全部单元测试与无头跨平台 UI 测试
go tool nsgo test ./...

# 运行命令行版
go run ./cmd/drops-cli --cookie "SESSDATA=...; bili_jct=..." --rooms "23612045"

# 打包发布包（输出到 dist/releases/）
go tool nsgo build -target windows_x64
```

## GitHub Actions 构建与发布

- **CI**（`.github/workflows/ci.yml`）：在 `push`（`main`）与 `pull_request` 时自动执行多平台静态检查（`windows_x64`、`macos_arm64`、`linux_x64`、`android_arm64`）与全部测试。
- **Build & Release**（`.github/workflows/release.yml`）：
  - 推送 `v*` 标签时自动构建 `macos_universal`、`windows_x64`、`linux_x64`、`android_arm64` 应用包与独立 `drops-cli` 可执行文件，并生成 SHA-256 校验和与 GitHub Release。
  - 也可在 Actions 页面通过 `workflow_dispatch` 手动触发构建或发布（可选 `version`、`publish`、`prerelease`）。

> 注：本项目仅供个人学习研究使用，请遵守 MIT License 及相关平台服务条款。

## License

[MIT](LICENSE)
