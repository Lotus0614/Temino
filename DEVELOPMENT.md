# Temino 开发环境与构建指南

本文档记录 Temino 的环境要求、手动自检、开发启动、测试和打包流程。

## 环境要求

### 通用环境

- Node.js：建议 `20.19+`
- pnpm：项目指定 `pnpm@10.28.2`
- Rust：至少 `1.85`
- Cargo：随 Rust 工具链安装

项目版本约束可查看：

- `package.json`
- `src-tauri/Cargo.toml`

### macOS

需要安装 Xcode Command Line Tools：

```bash
xcode-select --install
```

检查是否已经安装：

```bash
xcode-select -p
clang --version
```

项目当前配置的最低 macOS 版本为 macOS 12。

### Windows

需要：

- Microsoft Visual Studio C++ Build Tools
- Windows 10/11 SDK
- Microsoft Edge WebView2 Runtime
- Rust MSVC 工具链

建议安装 Visual Studio Build Tools 时选择“使用 C++ 的桌面开发”。

### Linux

需要安装编译工具、WebKitGTK 4.1、AppIndicator、OpenSSL 等开发依赖。具体包名根据 Linux 发行版确定。

## 手动环境自检

分别执行：

```bash
node -v
pnpm -v
rustup -V
rustc -V
cargo -V
```

期望结果：

- Node.js 至少为 `v20.19`
- pnpm 为 `10.x`
- Rust 至少为 `1.85`
- Cargo 能正常输出版本

macOS 额外检查：

```bash
xcode-select -p
clang --version
```

检查 Tauri 的完整环境信息：

```bash
pnpm exec tauri info
```

该命令可检查 Node.js、包管理器、Rust target、WebView 和系统编译环境。

## 安装 pnpm

项目使用 Corepack 管理 pnpm：

```bash
corepack enable
corepack prepare pnpm@10.28.2 --activate
```

重新打开终端后检查：

```bash
pnpm -v
```

注意：项目的 Tauri 配置会直接调用 `pnpm web:dev` 和 `pnpm web:build`，因此必须确保 `pnpm` 命令本身存在于终端的 `PATH` 中。

## 安装 Rust

建议通过 rustup 安装 Rust。安装完成后重新打开终端，然后执行：

```bash
rustup default stable
rustc -V
cargo -V
```

如果 Rust 版本低于 `1.85`，执行：

```bash
rustup update stable
```

## 安装项目依赖

进入项目目录：

```bash
cd ~/projects/mine/temino
```

安装前端和 Tauri CLI 依赖：

```bash
pnpm install
```

第一次执行 Cargo 或 Tauri 命令时，Cargo 会根据 `src-tauri/Cargo.toml` 自动下载 Rust 依赖。

## 开发启动

启动完整桌面应用：

```bash
pnpm dev
```

执行流程：

1. 执行 `tauri dev`。
2. Tauri 调用 `pnpm web:dev`。
3. Vite 在 `http://localhost:1420` 启动前端。
4. Cargo 编译 Rust 后端。
5. Tauri 启动桌面窗口。
6. React 前端通过 Tauri IPC 调用 Rust 进程管理功能。

第一次启动需要下载和编译 Rust 依赖，耗时通常比后续增量编译更长。

### 只启动前端

```bash
pnpm web:dev
```

这种方式只适合检查页面布局。普通浏览器中没有完整的 Tauri IPC、托盘、开机自启和本地进程管理能力。

## 开发自检

### 前端类型检查

```bash
pnpm typecheck
```

### 前端测试

```bash
pnpm test
```

### 前端生产构建检查

```bash
pnpm web:build
```

### Rust 格式检查

```bash
cd src-tauri
cargo fmt --check
```

如果提示缺少 rustfmt：

```bash
rustup component add rustfmt
```

### Rust 编译检查

```bash
cargo check
```

### Rust 测试

```bash
cargo test
```

### 推荐检查顺序

在项目根目录执行：

```bash
pnpm typecheck
pnpm test
pnpm web:build
cd src-tauri
cargo fmt --check
cargo test
```

## 打包

回到项目根目录执行：

```bash
pnpm build
```

打包流程：

1. Tauri 调用 `pnpm web:build`。
2. TypeScript 执行类型检查。
3. Vite 生成前端 `dist/`。
4. Cargo 使用 release 模式编译 Rust 后端。
5. Tauri 组装前端、Rust 后端、图标和应用配置。
6. Tauri 生成当前操作系统支持的安装包。

## 构建产物

### macOS

应用和安装包通常位于：

```text
src-tauri/target/release/bundle/macos/
src-tauri/target/release/bundle/dmg/
```

Rust release 可执行文件通常位于：

```text
src-tauri/target/release/temino
```

### Windows

```text
src-tauri/target/release/bundle/nsis/
src-tauri/target/release/bundle/msi/
```

### Linux

```text
src-tauri/target/release/bundle/deb/
src-tauri/target/release/bundle/rpm/
src-tauri/target/release/bundle/appimage/
```

实际生成的格式取决于操作系统、已安装的系统工具和 Tauri 支持情况。

## 跨平台构建

`src-tauri/tauri.conf.json` 中的 `"targets": "all"` 表示生成当前操作系统支持的全部安装包格式，不表示在 macOS 上直接生成 Windows 和 Linux 安装包。

推荐分别构建：

- macOS 机器构建 macOS 安装包
- Windows 机器构建 Windows 安装包
- Linux 机器构建 Linux 安装包

也可以使用 GitHub Actions 配置 macOS、Windows 和 Linux 构建矩阵。

## 开机自启测试

建议安装打包后的应用再测试开机自启。

开发模式下开启自启可能注册 debug 或开发路径，不适合作为最终验证。打包版本开启自启后，Temino 会使用 `--hidden` 参数启动并直接隐藏到系统托盘，不会自动启动应用列表中的托管进程。

## 当前开发机检查记录

2026 年 8 月 5 日检查结果：

- 系统：Intel macOS
- Node.js：`v20.19.6`，满足要求
- Corepack：已安装
- pnpm：当前非登录 Shell 中不可用
- rustup：未安装
- rustc：未安装
- cargo：未安装
- Xcode Command Line Tools：已安装
- Apple Clang：已安装
- `node_modules`：未安装
- `pnpm-lock.yaml`：尚未生成
- `src-tauri/Cargo.lock`：尚未生成

当前机器需要先启用 pnpm 并安装 Rust 工具链，才能启动或打包项目。
