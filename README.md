# Temino

Temino 是一个用 Go + [MyGo](https://github.com/egoist/mygo) 原生 UI 写的跨平台 WebUI 进程管理器：把那些必须开个终端才能跑起来的本地 WebUI（ComfyUI、AstrBot、node 服务……）集中配置，一键启停，实时看日志，处理端口占用。

这是对旧版 Tauri + React 实现的完整重写：去掉 Rust、React、WebView 和前端构建链，只保留一个几 MB 的 Go 单文件程序，界面由 MyGo 在 GPU 上直接绘制。

## 下载

Windows x64 安装包见 [Releases](https://github.com/Lotus0614/Temino/releases/latest)。

> 安装包未签名，首次运行时 Windows SmartScreen 可能提示“未知发布者”。

旧 Tauri 实现保留在 [`legacy-tauri`](https://github.com/Lotus0614/Temino/tree/legacy-tauri) 分支。

## 功能

- **应用管理**：新建 / 编辑 / 删除，Shell 脚本与结构化命令两种启动方式
- **Lobe UI 界面**：使用 Lobe MyGo 组件库，跟随系统亮/暗色，侧栏可拖拽宽度、可折叠
- **进程控制**：启动、停止；Windows 用 Job Object 管理整棵进程树，关闭 Temino 或崩溃时子进程会被系统一起回收
- **实时日志**：stdout / stderr 分流，`\r` 进度条覆盖上一行，默认保留最近 1 万行
- **日志搜索**：按关键词过滤并显示匹配数量
- **日志落盘**：按运行生成 `logs/{appId}/{时间}.log`，可在界面开关
- **端口处理**：启动时探测端口占用，标记“外部运行”；支持 Kill Port 结束占用进程
- **关联文件**：为应用登记相关文件，详情页一键打开
- **桌面集成**：托盘菜单（显示 / 停止全部 / 停止全部并退出）、关闭窗口隐藏到托盘、开机自启（静默启动）、单实例、窗口位置记忆
- **三平台代码结构**：Windows 已实测；macOS / Linux 的实现同样编译通过，等后续验证

## 数据位置

安装后的 Temino 默认把数据放在**安装目录下的 `data`**（安装器会在安装目录创建 `portable` 标记）：

```text
<安装目录>\data\
  config.json         # 配置（version 2）
  runtime.json        # 本会话启动的进程记录
  logs\{appId}\*.log  # 每次运行的输出
  window-state.json   # 窗口位置和大小（MyGo 维护）
```

- 例如装到 `%LOCALAPPDATA%\Programs\Temino`，数据就是 `%LOCALAPPDATA%\Programs\Temino\data`
- 开发运行（`go tool mygo dev`）或没有 `portable` 标记时，回退到系统配置目录：
  - Windows：`%AppData%\Temino`
  - macOS：`~/Library/Application Support/Temino`
  - Linux：`$XDG_CONFIG_HOME/Temino` 或 `~/.config/Temino`
- 可用 `--data-dir <目录>` 或环境变量 `TEMINO_DATA_DIR` 强制指定
- 首次切换到新目录时，会把 `%AppData%\Temino` 里的配置和日志复制过去，旧文件保留作备份
- 卸载时数据先移到安装目录旁边的 `TeminoData`（`<安装目录>\..\TeminoData`），再删除安装目录；重新装到同一父目录会自动继续使用它

`config.json` 示例：

```json
{
  "version": 2,
  "apps": [
    {
      "id": "0f6f...",
      "name": "ComfyUI",
      "launch": {
        "mode": "shell",
        "shell": "auto",
        "script": "run_nvidia_gpu.bat"
      },
      "workingDir": "F:\\sd\\ComfyUI_windows_portable",
      "env": {},
      "web": { "host": "localhost", "port": 8188 },
      "files": [],
      "logging": true,
      "createdAt": "2026-11-28T12:00:00Z",
      "updatedAt": "2026-11-28T12:00:00Z"
    }
  ]
}
```

写入是原子的（临时文件 + rename），解析失败会把文件改名为 `config.corrupt-<时间>.json` 再重建，不会因为一个坏文件打不开。

首次启动若检测到旧版 `~/.temino/apps.json`，会询问是否一次性导入；旧文件只读，不会被修改。

## 开发

需要 Go 1.27.4+（`go.mod` 的 `tool` 指令会在需要时自动下载工具链）。

```bash
go tool mygo dev        # 带热重载开发
go test ./...           # 单元测试 + 视图测试 + 进程集成测试
go vet ./...
go tool mygo vet .      # MyGo 的构建期检查
go tool mygo build      # 打包（安装包、图标等）
```

直接构建单文件（Windows 需要 `-H=windowsgui`，否则会带一个控制台窗口）：

```bash
go build -ldflags "-H=windowsgui" -o build/temino.exe .
./build/temino.exe --hidden   # 静默启动到托盘
```

macOS / Linux 不需要这个链接参数。`go tool mygo dev` 为了显示开发日志会保留控制台，属于正常现象；发布用的 `go tool mygo build` 本身就会加上 GUI 子系统。

## 安装包

```bash
go tool mygo build       # 生成 build/windows-amd64/Temino.exe 和安装包
go tool mygo build -skip-installer   # 只要 exe
```

产物：

```
build/windows-amd64/
  Temino.exe                       # 单文件程序
  temino-setup-0.1.0-amd64.exe     # NSIS 安装包（约 4 MB）
```

安装行为（由 MyGo 的 NSIS 安装器提供）：

- 安装到当前用户：`%LOCALAPPDATA%\Programs\Temino`，不需要管理员权限
- **开始菜单快捷方式**，可直接在开始菜单搜索到
- **桌面快捷方式**（`installer/installer.nsh` 里的 hook 保证静默安装也会创建）
- 设置 → 应用 中显示 `Temino 0.1.0`，带卸载程序
- 卸载：设置里卸载，或 `Uninstall.exe /S`；会删除桌面/开始菜单快捷方式，保留 `%AppData%\Temino` 用户数据

首次构建时 MyGo 会自动下载 NSIS 3.13 到 `%LOCALAPPDATA%\mygo`。要签名安装包，在 `mygo.json` 里配置 `windows.certificate` 或 `windows.signCommand`。

## 代码结构

```
main.go                     # 单实例锁、窗口、托盘、自启、退出清理
internal/models/            # v2 配置模型、校验、URL 处理
internal/store/             # config.json / runtime.json、原子写、旧版导入
internal/proc/              # 进程管理
  manager.go                #   启停、状态机、日志环形缓冲、端口探测
  decode.go                 #   \r / \n 输出解码
  logs.go                   #   每应用最近 1 万行
  shell_windows.go          #   cmd / PowerShell 命令行
  shell_other.go            #   sh / bash / zsh
  tree_windows.go           #   Job Object + taskkill
  tree_other.go             #   进程组 + SIGTERM/SIGKILL
  path_windows.go           #   注册表 PATH 合并（npm / pnpm / bun）
  path_other.go
  port_windows.go           #   netstat 解析
  port_other.go             #   lsof / fuser
internal/app/               # 原生界面（Lobe MyGo 组件）
  view.go                   #   根布局、标题栏、侧栏、内容卡片
  detail.go                 #   详情、状态标签、信息卡、警告
  terminal.go               #   日志列表、搜索、工具栏
  dialogs.go                #   新建/编辑、删除确认、旧版导入
  logfmt.go                 #   ANSI 清理、时间/级别解析、过滤
  theme.go                  #   Lobe 设计令牌与状态颜色
resources/                  # 托盘与窗口图标
```

### 增加平台支持

平台差异只放在 `internal/proc` 的 `*_windows.go` / `*_other.go` 里，通过 build tag 选择：

- 进程树：`tree_windows.go`（Job Object）↔ `tree_other.go`（进程组）
- 命令行：`shell_windows.go` ↔ `shell_other.go`
- PATH：`path_windows.go` ↔ `path_other.go`
- 端口：`port_windows.go`（netstat）↔ `port_other.go`（lsof / fuser）
- 存活检测：`alive_windows.go` ↔ `alive_other.go`

新增平台时只需补对应实现，业务层（`manager.go`）不用改。

## 已知限制

- 原生 UI 不是终端模拟器：ANSI 颜色会被剥离（与旧版行为一致），日志以行列表展示，不支持下划线/光标移动等交互式终端特性。
- 侧栏选中行使用 MyGo 的系统色板，外观与旧版 MUI 不完全一致。
- 当前主要在 Windows 上验证；macOS / Linux 能交叉编译，但托盘、字体、进程组行为还需要真机确认。

## License

MIT
