# RemLink 客户端

![GitHub release](https://img.shields.io/github/v/release/wsczx/RemLink-client)
![GitHub downloads](https://img.shields.io/github/downloads/wsczx/RemLink-client/total)

RemLink 服务端（[wsczx/RemLink](https://github.com/wsczx/RemLink)）的专属桌面客户端，客户端标识 `remlink-client`，不冒充 Cisco AnyConnect。使用 WebAuth 认证与 TLS/DTLS 隧道接入，并在本地平替服务端门户的主要自助能力。

> 需配合包含「兼容 RemLink-Client 专属客户端」改动的服务端使用（服务端 `dev` / v0.20.3 起）。客户端一律走 WebAuth 认证，不受服务端 WebAuth 开关限制，认证完成后自动获得门户会话。

## 加入交流群

点击链接加入群聊【RemLink 交流群】：[https://qm.qq.com/q/3f7gEjcaVO](https://qm.qq.com/q/3f7gEjcaVO)

> 使用问题、功能建议或合作意向，欢迎加入交流群讨论。

## 简介

客户端基于 Wails 3（Go + Vue 3 / Pinia / Naive UI）构建，一套 Go 核心、一套响应式界面，连接状态由单一状态机管理，平台差异集中在虚拟网卡与系统适配层。

- 控制与数据通道：TLS-TCP 主信道 + DTLS-UDP 辅信道，兼容服务端 CSTP 控制帧（DPD / Keepalive / Disconnect / 0x0A Reconfigure）。
- 认证：CSTP XML 认证以 WebAuth `state` 作为 `<sso-token>` 提交，不发送明文密码；多步骤认证由服务端 WebAuth JSON API 驱动。
- 门户：连接后自动获得门户会话，应用、设备、证书、账户、公告等能力直接在客户端内完成，无需另开浏览器。

## 端口与连接

| 地址 / 端口 | 用途 |
| --- | --- |
| `<网关>:443` (TCP) | CSTP 认证与 TLS-TCP 隧道 |
| `<网关>:443` (UDP) | DTLS-UDP 数据通道 |
| `127.0.0.1:29786` / `[::1]:29786` | 第三方 SSO 本地回调（`GET /api/sso/<token>`） |

> 网关地址在客户端填 `vpn.example.com` 或 `vpn.example.com:443` 均可，省略端口时默认 443。管理后台仍为 `https://<IP>:8800`，与客户端无关。

## 下载

从 [Releases](https://github.com/wsczx/RemLink-client/releases) 下载对应平台的构建产物，发布包命名 `remlink-client-<系统>-<架构>`（Windows 带 `.exe`，macOS 为 `RemLink.app` 通用应用包压缩包，同时支持 Intel 与 Apple Silicon，Linux 为 `.tar.gz`）。Windows 双击 exe 会自动请求管理员权限，无需右键「以管理员身份运行」；macOS 请解压后双击 `RemLink.app` 运行，不要直接执行包内二进制；Linux 解压后执行 `./install.sh`（默认装到 `~/.local`，需系统级安装可用 `PREFIX=/usr sudo ./install.sh`）。macOS 首次连接时会弹出系统管理员密码框，一次性安装 `/Library/Application Support/RemLink/remlink-helper`；Linux 首次连接时会通过 `pkexec`（无则 `sudo`）一次性安装 `/usr/local/libexec/remlink-helper`。两平台应用本体始终以普通用户权限运行。

## 功能特性

<details>
<summary>点击展开完整功能列表</summary>

### 隧道与网络

- TLS-TCP 主信道 + DTLS-UDP 辅信道，默认自动优选 UDP，可在设置中切换「仅 TCP」
- IPv4 / IPv6 双栈地址分配，下发 DNS、MTU、分流包含/排除路由
- Split-DNS（Windows NRPT 规则）、默认搜索域、全局 DNS 接管（Linux / macOS）
- 基于 DNS 应答包的动态域名分流（`dynamic-split-include/exclude-domains`，仅 IPv4 DNS 应答）
- 服务端下发策略可视化（路由、DNS、会话超时、空闲超时、重协商间隔、压缩/允许局域网等标签）
- 接入配置变更（0x0A Reconfigure）自动带原凭证重连并应用新策略，最多重试 3 次
- 会话超时 / `X-CSTP-Rekey-Time` 定时重建隧道，断线 token 复用自动重连（指数退避最多 5 次），90 秒建链看门狗
- 数据压缩仅识别与展示，未做编解码

### 认证体系

- WebAuth 认证全流程：选择用户组、用户名识别组过滤（先输用户名）、账号密码、TOTP 动态码、短信验证码及重发、RADIUS Access-Challenge 挑战、强制改密
- 第三方 SSO（企业微信 / 飞书 / OIDC）通过独立 WebView 窗口 + 本地回调完成，失败或关闭时回退
- P12 / PEM 客户端证书导入，证书组免密完成 TLS 客户端证书认证
- 服务端签发的客户端证书列表查看与 P12 / PEM 下载
- 凭据 AES-GCM 加密保存在本机，支持按服务器清除与「用其他账号登录」
- 服务端证书 SHA-1 指纹首次信任（TOFU），后续指纹变更时拒绝连接并明确告警

### 门户平替

- **应用**：WebVPN 已授权应用列表，点击一键直达（自动携带门户一次性授权完成会话兑换，无需二次登录）
- **设备**：本账号在线会话列表（IP、MAC、传输协议、实时与累计流量、在线时长）与一键下线
- **证书**：区分本地导入的认证证书与服务端签发的证书，支持导入、移除与下载
- **账户**：服务端公告、基本资料、分组权限详情、个人策略、修改密码、OTP 密钥查看与重置、找回密码（邮件链接在浏览器完成）
- **策略**：当前生效策略名与所属组、路由包含/排除、DNS、Split-DNS 域名与会话参数
- **通知**：服务端公告与本地连接事件，按 info / warn / error 着色，支持清空

### 安全与运维

- Windows 开机自启：计划任务优先（最高权限、登录免 UAC），失败回退注册表 Run 项
- Windows Wintun 虚拟网卡驱动自愈与一键修复
- 日志级别（Debug / Info / Warn / Error）、连接日志查看与打开，底层协议日志与客户端日志合并落盘，格式「时间 文件:行号 [级别] 消息」与服务端一致
- 工具箱：本机信息与网卡列表、刷新 DNS、修复网卡（仅 Windows）、网关可达性/延迟/DNS/分流路由诊断、接入点 TCP 握手测速、诊断报告导出
- 深浅主题自适应、无边框主窗、最小化到托盘、系统托盘菜单（显示窗口 / 进入门户 / 断开连接 / 退出）

</details>

## 首次使用

1. 从 Releases 下载并启动客户端；Windows 双击 exe 会请求管理员权限，Linux 解压后先运行 `./install.sh`。
2. 在概览页「网关地址」填入服务端 `<域名或IP>:443`，点击「连接并保存」。
3. 首次连接会记住服务端证书 SHA-1 指纹；若服务端证书更换，需在「设置 → 安全 → 服务端证书指纹」中重置信任。
4. 按服务端配置的认证流程完成 WebAuth（选组 / 账号密码 / OTP / 短信 / 挑战等），SSO 会弹出独立认证窗口。
5. 连接成功后，概览页展示实时速率、累计流量、分配地址、数据通道与当前策略，侧栏各页面提供门户自助能力。

> 测试环境使用自签证书时可直接连接（首次信任指纹）；生产环境建议服务端配置正式证书。

## 界面导览

侧栏共 9 项，分「概览 / 应用 / 设备 / 账户」与「控制台：策略 / 通知 / 证书 / 工具 / 设置」两组，底部常驻「查看日志」。

| 页面 | 主要内容 |
| --- | --- |
| 概览 | 未连接时选服务器 / 新增网关 / 电源键连接；连接中显示进度与取消；待认证时渲染 WebAuth 表单；已连接时显示身份条、实时速率、累计流量、时长、IPv4/IPv6、DNS、数据通道与加密套件、当前策略与组、断开按钮 |
| 应用 | WebVPN 应用卡片与一键直达，未配置 WebVPN 域名时给出提示 |
| 设备 | 在线设备卡片与一键下线，每 30 秒刷新 |
| 账户 | 公告、基本资料、分组权限、个人策略、改密、OTP 查看/重置、找回密码 |
| 策略 | 策略概览与标签、路由包含/排除、DNS、Split-DNS 域名、会话参数 |
| 通知 | 服务端公告与本地连接事件，每 60 秒轮询 |
| 证书 | 本地导入证书管理、服务端签发证书列表与下载 |
| 工具 | 本机信息、刷新 DNS、修复网卡、网络诊断与报告导出、接入点测速、快捷链接 |
| 设置 | 连接偏好、服务端列表、安全与凭据、日志级别、关于与主题 |

## 认证方式

客户端统一使用 WebAuth，认证步骤由服务端下发，界面按步骤渲染：

- `select_group`：多组接入时选择用户组；仅一个组时自动跳过。
- `identify`：服务端开启组过滤时先输用户名，由服务端识别所属组。
- `credentials`：账号密码；服务端已给定用户名时只读展示，避免重复输入。
- `otp` / `sms_phone` / `sms`：TOTP 动态码、手机号与短信验证码，支持「重新发送验证码」。
- `radius`：RADIUS Access-Challenge 挑战码。
- `change_pwd`：服务端要求强制改密时输入新密码与确认。
- SSO：第三方认证由 Go 侧打开独立 WebAuth 窗口，回调 `127.0.0.1:29786` 完成登录。

客户端证书认证与上述流程并行：导入 P12 / PEM 证书后，TLS 握手阶段提供客户端证书，CSTP 认证请求携带 `unique-id-global` 设备标识，由服务端完成设备绑定与证书自动认证。

## 平台支持

| 平台 | 虚拟网卡 | 开机自启 | 说明 |
| --- | --- | --- | --- |
| Windows (amd64 / arm64) | Wintun（内嵌 DLL，运行时释放到 exe 同目录） | 计划任务 / 注册表 Run | 功能最完整；NRPT Split-DNS、网卡修复、`requireAdministrator` 清单均在此实现 |
| Linux (amd64 / arm64) | `/dev/net/tun` + `ip`（一次性 root 助手） | XDG autostart | 构建带 `purego` tag；分发包含 `.desktop` 与 PNG 图标及 `install.sh`；全局 DNS 接管与 Split-DNS |
| macOS (universal: Intel amd64 + Apple Silicon arm64) | utun + `ifconfig` / `route` / `scutil` | LaunchAgent | 以 `RemLink.app` 应用包运行；Split-DNS 与全局 DNS 接管 |

已知限制：
- Linux 首次连接需通过 `pkexec` 或 `sudo` 授权安装一次性 root 助手，运行还依赖 `/dev/net/tun` 与 WebKit2GTK；非 Windows 平台不支持虚拟网卡修复。
- 数据压缩只识别与展示，未做编解码；动态域名分流仅作用于 IPv4 DNS 应答包。
- 找回密码通过邮件链接在浏览器完成；强制改密走 WebAuth 管道。

## 数据与日志

配置、凭据与数据均存放在用户配置目录的 `remlink` 下（Windows 为 `%AppData%\remlink`，Linux 为 `$XDG_CONFIG_HOME/remlink`，macOS 为 `~/Library/Application Support/remlink`）：

| 文件 / 目录 | 用途 |
| --- | --- |
| `config.json` | 服务器列表、最近连接、连接偏好、通知记录（`0600`，原子写） |
| `credentials.dat` | AES-GCM 加密保存的组、用户名、密码 |
| `trusted-certs.json` | 服务端证书指纹信任记录 |
| `client.pem` | 本地导入的客户端证书 |
| `webview/` | WebView2 用户数据目录，与配置、凭据目录统一 |

日志写入 `<UserCacheDir>/remlink-client.log`（Windows 为 `%LocalAppData%\remlink-client.log`），可通过侧栏底部「查看日志」或设置页直接打开；日志格式与服务端一致。落盘统一采用原子写，配置或证书文件损坏时降级忽略，不阻断启动。

## 常见问题

**首次连接提示证书不受信任？**
自签证书为正常现象，首次连接会记住服务端证书指纹；若服务端证书确实更换，到「设置 → 安全 → 服务端证书指纹」重置信任后再连。

**反复连接后虚拟网卡创建失败？**
Windows 可在「工具 → 修复网卡」执行 Wintun 驱动自愈（需先断开连接），或设置页连接偏好切换「仅 TCP」排查 DTLS 问题。

**连不上或认证失败怎么排查？**
设置页将日志级别调为 Debug，复现后通过「查看日志」或「导出报告」获取诊断信息；工具页「运行诊断」可测网关可达性、延迟、DNS 与分流路由。

**为什么不用 AnyConnect / OpenConnect 连接？**
`remlink-client` 是 RemLink 专属客户端，提供门户平替、0x0A 配置自动重连、Split-DNS 与证书指纹信任等能力，需配合支持该标识的服务端使用；AnyConnect / OpenConnect 仍可用于普通接入。

## 支持与打赏

如果您觉得 RemLink 对您有帮助，欢迎打赏支持项目持续开发。请[点击这里](https://github.com/wsczx/RemLink/blob/main/doc/screenshot/shoukuanma.png)查看打赏二维码。

[打赏列表](https://github.com/wsczx/RemLink/blob/main/doc/sponsors.md)

## 开发与构建

### 开发环境

默认构建流程在 Docker 容器内完成，不要求宿主机安装 Go、Node.js 或 wails3。仅本地调试或运行测试时需要宿主机安装 Go 1.26.2+；Linux 下全量 `go test` 还需 GTK4 / WebKitGTK 开发库，或改在构建容器内执行。

```bash
git clone https://github.com/wsczx/RemLink-client.git
cd RemLink-client

make help                 # 查看所有命令与当前版本
make frontend             # 仅构建前端（产物输出到 ui/assets）
make build                # 构建 Windows amd64 发布包（默认）
make build-windows-arm64  # 构建 Windows arm64
make build-linux          # 构建 Linux amd64
make build-linux-arm64    # 构建 Linux arm64
make build-macos          # 构建 macOS 通用包（Intel + Apple Silicon，推荐）
make build-macos-amd64    # 仅构建 macOS Intel（amd64）
make build-macos-arm64    # 仅构建 macOS Apple Silicon（arm64）
make build-android        # 构建 Android arm64 真机测试 APK（debug）
make build-android-release # 构建 Android arm64 发布 APK（release）
make clean                # 清理构建产物
```

所有构建在 Docker 容器内进行，本机只需 `docker`：桌面编译镜像 `remlink-client-builder` 由 `docker/Dockerfile` 首次构建时自动创建；Android 编译镜像 `remlink-android-builder` 由 `docker/Dockerfile.android` 缺失时自动创建（首次约 20 分钟，SDK/NDK 约 6GB）。所有构建产物统一输出到 `artifact-dist/`，中间文件在 `build/`。Windows 构建会生成图标与版本资源并嵌入 exe（`scripts/genicon.go`、`wails3 generate syso`、`scripts/windows.manifest`），产出 `remlink-client-windows-<架构>.exe`；Linux 构建会同时编译 `remlink-helper` 并打包 `.desktop`、PNG 图标、`install.sh` 到 `remlink-client-linux-<架构>.tar.gz`；macOS 产出 `RemLink.app` 或 `RemLink-<架构>.app`。

代码检查与测试：

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -tags production ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -o /tmp/remlink-client.exe .
go test ./base/... ./session/... ./ui/... ./utils/...
```

### 项目结构

```text
app/          Wails 服务层、连接状态机、门户与窗口/托盘管理
base/         配置、加密凭据、证书信任、日志、wintun.dll 释放
session/      CSTP XML 认证、WebAuth JSON API、会话与策略头解析
tunnel/       TLS/DTLS 信道、TUN 读写、各平台虚拟网卡与路由/DNS
platform/     Android JNI 桥：VpnService、SSO 深链、机型/签名/网络信息（桌面为空实现）
runner/       连接 runner、断线重连、诊断与 WebAuth 状态机
android/      Android 工程：Wails 模板与手写的 VpnService、JNI 桥、WebVpn
cmd/          Linux root 助手等独立可执行程序
ui/           嵌入前端构建产物与图标
utils/        公共请求头、IP 与数据包解析
frontend/     Vue 3 管理界面，构建输出到 ui/assets
scripts/      构建、容器编译、签名与发布脚本
docker/       编译镜像 Dockerfile
```

### 跨端约定

桌面与移动共用同一份 Go 核心（session/tunnel/runner/base）与同一份前端业务代码，运行时按视口宽度切换桌面/移动外壳，平台差异集中在构建标签与 `platform/` 桥。增删改功能时核对三点：

- 业务逻辑放进共享包，两端自动生效；不要把平台无关行为写进桌面专属文件
- 新增页面在两处接线：桌面 `frontend/src/App.vue` 导航，移动 `frontend/src/MobileLayout.vue` 的 sub 分支与 `MobileMoreView.vue` 的入口列表
- 涉及 `runtime.GOOS`/构建标签的分支两端各过一眼；Android 分支的运行时行为测试覆盖不到，改动后用容器构建（`make build-android`）加真机/移动视口浏览器验证

### 发布

版本由根目录 `version` 文件单一维护，`CHANGELOG.md` 中对应 `## v<版本>` 段落会自动作为 Release 正文。发版流程与服务端一致：

```bash
make release    # 构建各平台产物、打 tag、创建 GitHub Release 并同步 Gitee 镜像
```

依赖 `docker`、`gh`（已登录或 `GH_TOKEN`）、`jq`；Gitee 同步可选，需配置 `GITEE_TOKEN` 或 `git config gitee.token`，可用 `TARGETS="windows/amd64" make release` 指定平台。详见 `scripts/local-release.sh`。

Android 构建需要固定签名 keystore（`signing/remlink-build.keystore`）与其凭据文件 `signing/keystore.env`（含 `ANDROID_KEYSTORE_PASSWORD`/`ANDROID_KEY_PASSWORD`）；`scripts/gen_keystore.sh` 首次生成时会自动写入凭据文件。

## 相关项目

- 服务端：[wsczx/RemLink](https://github.com/wsczx/RemLink)
- 更新日志：[CHANGELOG.md](CHANGELOG.md)
