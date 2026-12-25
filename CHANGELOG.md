
# 更新日志

> 本文件累积记录各版本更新。发版时构建脚本会按版本号自动提取对应段落作为 Release 正文，**请勿删除历史版本条目**。

## v0.1.1

### 新增

- 新增：RemLink 专属桌面客户端，标识 `remlink-client`，一律使用 WebAuth 认证并自动获得门户会话
- 新增：连接管理，支持服务器列表、最近连接、自动连接、断线重连、接入配置变更自动重配置与会话超时定时重协商
- 新增：TLS 主信道 + DTLS 辅信道，IPv4/IPv6 双栈、Split-DNS 与动态域名分流
- 新增：门户能力平替，涵盖内网应用（WebVPN 一键直达）、设备查看与下线、证书列表与 P12/PEM 下载、账户资料/分组权限/改密/OTP、公告与通知
- 新增：P12/PEM 客户端证书认证，服务端证书指纹首次信任与变更拒绝
- 新增：凭据 AES-GCM 加密保存、按服务器清除与「用其他账号登录」
- 新增：Kill Switch 断网保护（Windows WFP、Linux iptables、macOS pf anchor）、Linux/macOS/Windows 三平台开机自启（XDG / LaunchAgent / 计划任务优先+Run 回退）与 Wintun 驱动自愈
- 新增：设置页（连接偏好、服务端、安全、日志、关于）、日志级别与网关/DNS 诊断工具
- 新增：macOS 一次性管理员助手（setuid root + Unix socket 白名单命令），首次连接弹管理员密码安装，应用本体保持普通权限即可创建 utun、配置路由/DNS 与 pf 断网保护
- 新增：Linux 一次性 root 助手（pkexec/sudo 安装 setuid root + Unix socket 白名单命令），首次连接授权安装，应用本体保持普通用户权限即可创建 tun、配置路由/DNS 与 iptables 断网保护；分发包含 `.desktop`、PNG 图标与 `install.sh`

### 修复

- 修复：服务端修改用户配置触发重连后门户接口报「登录状态已失效」，CSTP 协商响应重新签发门户会话并写回；当前策略名与组名改由连接头直出
- 修复：客户端证书认证失败，补齐 `unique-id-global` 设备标识；OTP/短信验证码提交失败；组过滤「先输用户名」时凭据步骤重复要求输入用户名
- 修复：连接与断开时进程闪退（未导入客户端证书时空指针 panic、关闭断网保护互相递归导致栈溢出、窗口操作跨线程）
- 修复：配置文件损坏后无法启动，证书信任库/客户端证书读取失败或 JSON 损坏时降级忽略，落盘统一改为原子写
- 修复：WebAuth 第三方认证回调失败仅给出笼统提示；关闭「记住账号密码」清除失败仍提示成功；断开 VPN 后内网应用残留；连接成功后门户数据为空
- 修复：Windows 反复连接后创建虚拟网卡失败、关闭窗口最小化到托盘开关无效、建立隧道时 `netsh`/`powershell` 闪出控制台窗口
- 修复：macOS 运行裸二进制报「notifications require a valid bundle identifier」无法启动且无图标；改为发布带 `CFBundleIdentifier` 与 `.icns` 图标的 `RemLink.app` 应用包
- 修复：macOS 无边框窗口无法拖动；标题栏改用 Wails v3 的 `--wails-draggable: drag` 机制
- 修复：macOS 点击 WebVPN 应用卡片跳登录页；打开应用时不再先加载无会话的门户页，直接带 `webvpn_grant` 打开目标地址
- 修复：macOS 下 DTLS 握手超时回落 TCP；按服务端地址族固定使用 `udp4`/`udp6`，避免双栈 IPv4-mapped IPv6 套接字

### 优化

- 优化：统一视觉与深浅主题，首页改为圆形电源键 + 卡片式服务器选择，各页卡片化布局与信息分组
- 优化：双击 exe 自动请求管理员权限，WebView2 用户数据目录与配置/凭据目录统一
- 优化：底层协议日志与客户端日志合并落盘，格式与服务端一致
- 优化：macOS 一次编译产出 Intel + Apple Silicon 通用 `RemLink.app`，构建目标统一为 `build-macos` / `build-macos-amd64` / `build-macos-arm64`
- 优化：所有平台构建产物统一输出到 `artifact-dist/`，中间编译文件收敛到 `build/`，不再散落在仓库根目录
- 优化：工具页移除「客户端连接指引」，专属客户端不再展示 AnyConnect/OpenConnect 下载步骤
