# Temino

Temino 是一个使用 Tauri 构建的跨平台 WebUI 进程管理器。它集中保存本地 WebUI 应用的启动配置，提供启动、停止、端口冲突处理、实时终端输出、日志搜索和按次日志保存。

## 界面性能

- 进程状态与控制台输出分开传输，应用列表不会再携带所有 App 的历史输出。
- 切换 App 时只按需读取当前 App 最多 10,000 条内存日志，并使用 React Transition 保持界面响应。
- 实时控制台输出以约 32ms 为间隔批量刷新，不再每输出一行就触发一次 React 状态更新。
- 终端继续使用虚拟列表；未搜索时只处理可见行，不预先复制和清洗全部日志文本。
- 使用回车符 `\r` 刷新的进度条会覆盖 stdout 或 stderr 对应的最后一行，不再等进度结束后一次性展开全部状态。

这些优化只影响 UI 中的控制台渲染，不改变 `~/.temino/logs/` 的本地日志保存行为。

## 技术栈

- Tauri 2、Rust 2024、Tokio、Serde
- React 19、TypeScript 6、Vite 8
- Material UI 9、Emotion、SWR、TanStack Virtual
- pnpm、Cargo

## 数据兼容

应用配置继续保存在：

```text
~/.temino/apps.json
```

旧版字段会继续读取和写回。旧 `files` 字段仅用于兼容，不再出现在 UI 中。运行时 PID 元数据保存在 `~/.temino/runtime.json`，每次运行的日志保存在 `~/.temino/logs/{appId}/`。

## 启动配置

Temino 支持两种模式：

- **Shell**：Windows 使用 Command Prompt 或 PowerShell，macOS/Linux 使用 sh、bash 或 zsh。
- **Command**：直接执行可执行程序和参数列表，不经过 Shell。

Shell 模式会执行任意本地代码，只应保存可信脚本。

## 进程生命周期

- Windows 使用 Job Object 管理完整进程树。
- macOS/Linux 使用独立进程组，先发送 `SIGTERM`，超时后发送 `SIGKILL`。
- 关闭主窗口只隐藏到托盘，托管进程继续运行。
- 从托盘选择“停止全部并退出”时才会清理全部托管进程。
- 启动时检测配置端口；发现未知监听进程时标记为“外部运行”，不会自动接管或终止。

## 开机自启

标题栏提供“开机自启”开关。开启后，Temino 会在用户登录系统时通过 Tauri Autostart 启动，并使用 `--hidden` 参数直接隐藏到托盘；托管应用不会因此自动启动。

## 开发命令

项目清单已经完整，但本次重构没有安装依赖或生成锁文件。准备好 Node.js、pnpm 和 Rust/Tauri 环境后可执行：

```bash
pnpm install
pnpm dev
```

前端检查和测试：

```bash
pnpm typecheck
pnpm test
```

Rust 检查和测试：

```bash
cd src-tauri
cargo fmt --check
cargo test
```

## 目录

```text
src/                 React 前端
src-tauri/src/       Rust 后端、进程管理和平台适配
src-tauri/capabilities/ Tauri 权限声明
assets/              应用图标
```
