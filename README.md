# SoloProxy

> **单应用代理启动入口工具 · by [zlhy7](https://github.com/zlhy7)**  
> Windows / macOS 双端通用 · 绿色免安装 · 双击即用 · 绝不动系统代理与全局环境变量

---

## 一、需求背景与核心痛点

在公司内网、双 VPN 并存的环境下，直接开启全局系统代理、TUN 模式或配置全局环境变量（`setx` / `HTTP_PROXY`），极易导致公司 VPN 冲突、内网系统/私服打不开、或命令行工具全被劫持。

**SoloProxy** 的目标非常纯粹：**只让你指定的某一个软件单独走本地代理，其余一切保持原样。**

### 核心需求清单
1. **一键创建同图标代理入口**：选择任意软件主启动进程（Windows `.exe` / macOS `.app`），自动生成同名同图标的独立代理启动入口，默认命名为 `原名称（走代理）`，并在桌面创建快捷方式。
2. **内置 4 款常用 AI 工具预置 + 本机自动扫描**：内置 **ChatGPT、Cursor、Antigravity、Orca** 4 套专属配置，打开软件自动扫描本机已安装路径，**无需手动找文件**，一键创建。
3. **统一管理与干净卸载**：统一查看本机所有通过 SoloProxy 创建的代理入口，支持一键测试、直接启动、以及彻底移除入口（自动清理脚本/快捷方式/日志并按需还原配置文件）。
4. **内置代理配置与官方真实地址测通**：在工具内统一管理默认代理地址（Windows 默认 `http://127.0.0.1:10808`，macOS 默认 `http://127.0.0.1:1087`）与内网绕过规则；直接经由代理探测各软件实际调用的**官方真实接口**与出口 IP 地区，确保真正可用。
5. **Windows / macOS 双端免安装**：基于 Go + Wails v2 构建，无 Node/Electron 运行时依赖，单文件/单包双击即用，并内置 GitHub Actions 自动构建发布到 Releases。

---

## 二、隔离原理与界面预览

### 1. 单应用进程级多通道隔离原理

![SoloProxy 隔离原理](docs/images/architecture.svg)

- **界面层（Chromium / Electron）**：注入 `--proxy-server` 与 `--proxy-bypass-list`。
- **子进程 / 侧车层（Node / `codex` / `language_server` / `orca-sidecar`）**：仅在启动器进程内注入 `HTTP_PROXY / HTTPS_PROXY / ALL_PROXY / NO_PROXY`，由派生进程树继承，进程退出即消失。
- **特殊配置层（如 Cursor）**：自动备份并联动写入 `settings.json` 的 `http.proxy` 与 `http.proxySupport=override`，移除入口时支持一键还原。
- **防呆保护**：启动前自动校验代理端口归属进程（防止双 VPN 抢端口）、执行 2 秒 TCP 连通探测、自动关闭旧单实例进程（避免新代理参数静默失效）。

### 2. 主界面：本机自动扫描 & 统一管理

![SoloProxy 主界面](docs/images/ui-dashboard.svg)

### 3. 代理配置 & 4 款官方测试地址体检

![SoloProxy 代理与官方测通界面](docs/images/ui-proxy-test.svg)

---

## 三、预置 4 款工具与官方测试地址说明

| 预置工具 | 扫描与定位方式 | 注入策略 | 实际调用官方测试地址 | 测通判定标准 |
|---|---|---|---|---|
| **ChatGPT** | Win: MSIX (`OpenAI.Codex`) 动态定位<br>Mac: `/Applications/ChatGPT.app` | 双通道（CLI + 进程 ENV，覆盖 `codex` 后端） | `https://chatgpt.com`<br>`https://api.openai.com` | 走代理返回 `200 / 401`（无超时/重置） |
| **Cursor** | Win/Mac 常见安装目录 + 运行进程兜底 | 三通道（CLI + ENV + `settings.json` override） | `https://api2.cursor.sh`<br>`https://api.anthropic.com`<br>`https://api.openai.com` | 返回 `200 / 401 / 404` + 出口非受限地区 |
| **Antigravity** | Win/Mac 常见安装目录 + 运行进程兜底 | 双通道（覆盖 `language_server` / sidecar） | `https://daily-cloudcode-pa.googleapis.com/v1internal:loadCodeAssist`<br>`https://antigravity.google` | 返回 `401 / 200` + 出口 IP 非受限地区 |
| **Orca** | Win/Mac 常见安装目录 + 运行进程兜底 | 双通道 + `ELECTRON_GET_USE_PROXY=1`（覆盖 `orca-sidecar`） | `https://api.anthropic.com`<br>`https://api.openai.com` | 返回 `401 / 200`（TLS 通达） |

> **小知识**：无登录态直接探活官方 API 时，返回 `401 Unauthorized` 说明 **DNS → 本地代理 → TLS 握手 → 官方服务端响应** 全链路已完全打通；真正不通会表现为代理拒连、超时或 TLS 错误。

---

## 四、详细使用步骤

### 第 1 步：下载免安装版本
前往本仓库右侧 **[Releases](https://github.com/zlhy7/soloproxy/releases)** 页面下载对应平台的免安装产物：
- **Windows**：下载 `SoloProxy-zlhy7-win-amd64.exe`，直接双击打开即可（无需安装）。
- **macOS**：下载 `SoloProxy-zlhy7-mac-universal.zip`，解压出 `SoloProxy.app`，双击打开即可（Apple Silicon 与 Intel 通用）。

### 第 2 步：确认本地代理地址并一键测通
1. 先确保你的本地代理客户端（如 v2rayN / V2rayU / Clash / sing-box）已启动。
2. 打开 SoloProxy，查看左下角状态栏是否显示 **「本地代理在线」**。
3. 切换到左侧 **「代理与官方测通」**：
   - 默认代理地址：Windows 为 `http://127.0.0.1:10808`，macOS 为 `http://127.0.0.1:1087`（也可点 **「自动探测端口」** 自动识别）。
   - 如需把公司内网域名加入直连，可在 **「内网绕过规则 (NO_PROXY)」** 中追加（例如 `*.company.com`），点击 **「保存并同步」**。
   - 点击右上角 **「一键测通全部官方地址」**，确认 4 款预置工具的官方接口均为绿色「调通」且出口地区符合预期。

### 第 3 步：一键创建预置软件桌面代理入口（免手动找路径）
1. 切回 **「入口管理与扫描」**，顶部会自动展示本机已检测到的预置软件（ChatGPT、Cursor、Antigravity、Orca）。
2. 点击对应卡片右侧的 **「一键创建」**（或右上角 **「一键创建全部已检测」**）。
3. 完成后桌面立即出现同图标的 **`软件名（走代理）`** 入口：
   - **Windows**：桌面生成 `原名称（走代理）.lnk`（底层调用 `~/.soloproxy/launchers/*.ps1`，UTF-8 带 BOM、无黑框静默启动）。
   - **macOS**：自动生成独立 `.app` 启动器（拷贝原 `.icns` 图标、自动 `codesign` 与 `xattr -cr`）并在桌面创建快捷方式。

### 第 4 步：手动添加电脑上其他任意软件
1. 点击左侧 **「+ 手动添加软件」**。
2. 点击 **「选择程序」** 选择目标软件的 `.exe` / `.app`，或点 **「从运行中进程选」** 直接从当前打开的软件里反查路径。
3. 快捷方式名称会自动填充为 `原名称（走代理）`（可自定义修改）。
4. 按需勾选注入策略与官方测试地址，点 **「测试能否调通」** 验证后，点击 **「创建桌面代理入口」** 即可。

### 第 5 步：统一管理与一键移除
- 在 **「入口管理与扫描」** 下方可以看到本机所有由 SoloProxy 创建的入口：
  - 点 **「启动」** 或直接双击桌面图标即可通过代理启动该软件；
  - 点 **「移除入口」** 将彻底删除对应的桌面快捷方式、启动脚本/代理 `.app` 和日志（若为 Cursor 还会自动还原 `settings.json` 备份），原软件不受任何影响。

---

## 五、GitHub Actions 线上自动构建到 Releases

本仓库已内置 [.github/workflows/release.yml](.github/workflows/release.yml)，无需在本地跨平台交叉编译：

### 方式 A：打 Tag 自动发布 Release（推荐）
```bash
git tag v0.1.0
git push origin v0.1.0
```
推送 tag 后，GitHub Actions 会自动在 `windows-latest` 与 `macos-latest` 上并行构建，并在几分钟后自动生成 GitHub Release，附带：
- `SoloProxy-zlhy7-win-amd64.exe`
- `SoloProxy-zlhy7-mac-universal.zip`

### 方式 B：在 GitHub 网页手动触发构建
进入仓库 **Actions → Build & Release SoloProxy → Run workflow**，构建完成后可在 Artifacts 中直接下载双端产物。

---

## 六、源码编译与本地运行

如果你想自己修改代码，或在本地直接从源码编译出免安装程序，按以下步骤操作即可。

### 1. 环境准备（无需 Node.js）

前端采用纯原生 HTML/CSS/JS，不依赖 npm 或前端构建工具，只需安装 Go 与 Wails CLI：

- **Windows**
  1. 安装 **Go 1.22+**（[官网下载](https://go.dev/dl/) 或 `winget install GoLang.Go`）
  2. 安装 **Wails CLI v2**：
     ```powershell
     go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.2
     ```
  3. 确认环境就绪（Win10/11 已自带 WebView2，无需额外安装 MinGW/C++ 编译器）：
     ```powershell
     go version
     wails doctor
     ```

- **macOS**
  1. 安装 Xcode Command Line Tools：
     ```bash
     xcode-select --install
     ```
  2. 安装 **Go 1.22+** 与 **Wails CLI v2**：
     ```bash
     brew install go
     go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.2
     ```

### 2. 拉取源码并同步依赖

```bash
git clone git@github.com:zlhy7/soloproxy.git
cd soloproxy
go mod tidy
```

### 3. 本地开发调试模式（热重载）

```bash
wails dev
```
执行后会自动编译并弹出 SoloProxy 桌面窗口，修改前端文件可实时刷新。

### 4. 本地编译免安装成品

- **Windows 编译单文件 EXE**：
  ```powershell
  wails build -clean -platform windows/amd64
  ```
  编译完成后，**本地启动路径**为：
  ```text
  build\bin\SoloProxy.exe
  ```
  直接双击该 `.exe` 即可启动（可复制到任意文件夹使用，无需安装）。

- **macOS 编译通用 App（Apple Silicon + Intel）**：
  ```bash
  wails build -clean -platform darwin/universal
  ```
  编译完成后，**本地启动路径**为：
  ```text
  build/bin/SoloProxy.app
  ```
  直接双击启动，或拖入 `/Applications` 即可。

> **跨平台说明**：Windows 本地仅能编译 Windows `.exe`，macOS 本地仅能编译 macOS `.app`。如需同时获得双端免安装包，直接推送 tag 触发上方第五节的 **GitHub Actions** 即可。

---

## License

[MIT](LICENSE) © 2026 **zlhy7**
