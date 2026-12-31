package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"remlink-client/base"
	"remlink-client/session"
)

var errNotConnected = errors.New("请先连接网关后再使用门户功能")

// 对接服务端门户与 WebVPN 接口，复用认证阶段的门户会话 cookie
type PortalManager struct {
	connected  func() bool
	lastServer func() string
	renew      func() bool // 门户 cookie 失效时重建隧道换取新 cookie
}

// 构造门户管理器
func NewPortalManager() *PortalManager { return &PortalManager{} }

func (p *PortalManager) ready() bool {
	if p.connected != nil && !p.connected() {
		return false
	}
	return session.HostWithPort() != "" && session.Scheme() != ""
}

func (p *PortalManager) base() string {
	return session.BaseURL()
}

// 供登录前接口使用：优先当前连接，其次最近连接过的服务端
func (p *PortalManager) publicBase() (string, error) {
	if p.ready() {
		return p.base(), nil
	}
	if p.lastServer != nil {
		if s := strings.TrimSuffix(p.lastServer(), "/"); s != "" {
			if !strings.Contains(s, "://") {
				s = "https://" + s
			}
			return s, nil
		}
	}
	return "", errNotConnected
}

// 门户数据接口标识专属客户端，服务端据此在用户门户关闭时放行
func setPortalAgent(req *http.Request) {
	req.Header.Set("User-Agent", base.Cfg.AgentName())
}

func (p *PortalManager) get(path string, out any) error {
	if !p.ready() {
		return errNotConnected
	}
	req, err := http.NewRequest(http.MethodGet, p.base()+path, nil)
	if err != nil {
		return err
	}
	setPortalAgent(req)
	resp, err := p.send(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodePortal(path, resp, out)
}

// 门户会话被吊销返回 401 时重建隧道刷新 cookie 后重试一次
func (p *PortalManager) send(req *http.Request) (*http.Response, error) {
	resp, err := session.PortalClient().Do(req)
	if err != nil || resp.StatusCode != http.StatusUnauthorized || p.renew == nil {
		return resp, err
	}
	resp.Body.Close()
	p.renew()
	return session.PortalClient().Do(req)
}

func (p *PortalManager) post(path string, payload any, out any) error {
	if !p.ready() {
		return errNotConnected
	}
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(http.MethodPost, p.base()+path, body)
	if err != nil {
		return err
	}
	setPortalAgent(req)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := p.send(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodePortal(path, resp, out)
}

func decodePortal(path string, resp *http.Response, out any) error {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return errors.New("登录状态已失效，请重新连接")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("门户 %s 返回 HTTP %d", path, resp.StatusCode)
	}
	var env struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return fmt.Errorf("门户 %s 响应解析失败: %w", path, err)
	}
	if env.Code != 0 {
		if env.Msg == "" {
			env.Msg = "请求失败"
		}
		return errors.New(env.Msg)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

// 返回当前账号有权访问的 WebVPN 应用列表
func (p *PortalManager) MyApps() ([]base.WebApp, error) {
	var apps []base.WebApp
	if err := p.get("/webvpn/my-apps", &apps); err != nil {
		return nil, err
	}
	if apps == nil {
		apps = []base.WebApp{}
	}
	return apps, nil
}

// 返回门户品牌、功能开关与认证方式（服务端 /portal/api/login-config，免登录）
func (p *PortalManager) LoginConfig() (map[string]any, error) {
	var cfg map[string]any
	base, err := p.publicBase()
	if err != nil {
		return nil, err
	}
	resp, err := session.PortalPublicClient().Get(base + "/portal/api/login-config")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	err = decodePortal("/portal/api/login-config", resp, &cfg)
	return cfg, err
}

// 返回当前用户资料
func (p *PortalManager) Me() (map[string]any, error) {
	var me map[string]any
	err := p.get("/portal/api/me", &me)
	return me, err
}

// 返回当前用户所属组详情
func (p *PortalManager) MyGroups() ([]map[string]any, error) {
	var groups []map[string]any
	err := p.get("/portal/api/my_groups", &groups)
	return groups, err
}

// 返回 OTP 开启状态
func (p *PortalManager) OTPStatus() (map[string]any, error) {
	var st map[string]any
	err := p.get("/portal/api/otp/status", &st)
	return st, err
}

// 用当前密码确认后重新生成 OTP 密钥
func (p *PortalManager) RegenerateOTP(password string) (map[string]any, error) {
	var out map[string]any
	err := p.post("/portal/api/otp/regenerate", map[string]string{"password": password}, &out)
	return out, err
}

// 返回当前账号的在线设备列表
func (p *PortalManager) Devices() ([]base.PortalDevice, error) {
	var devices []base.PortalDevice
	if err := p.get("/portal/api/devices", &devices); err != nil {
		return nil, err
	}
	if devices == nil {
		devices = []base.PortalDevice{}
	}
	return devices, nil
}

// 将指定会话踢下线
func (p *PortalManager) DeviceOffline(token string) error {
	if strings.TrimSpace(token) == "" {
		return errors.New("设备令牌不能为空")
	}
	return p.post("/portal/api/devices/offline", map[string]string{"token": token}, nil)
}

// 返回当前用户的客户端证书列表
func (p *PortalManager) Certs() ([]base.PortalCert, error) {
	var certs []base.PortalCert
	if err := p.get("/portal/api/certs", &certs); err != nil {
		return nil, err
	}
	if certs == nil {
		certs = []base.PortalCert{}
	}
	return certs, nil
}

// 下载客户端证书（PEM 或 P12 二进制），返回内容与文件名
func (p *PortalManager) DownloadCert(groupName, password string) ([]byte, string, error) {
	if !p.ready() {
		return nil, "", errNotConnected
	}
	b, err := json.Marshal(map[string]string{"groupname": groupName, "password": password})
	if err != nil {
		return nil, "", err
	}
	u := p.base() + "/portal/api/certs/download"
	req, err := http.NewRequest(http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return nil, "", err
	}
	setPortalAgent(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := session.PortalClient().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		var env struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		if json.Unmarshal(data, &env) == nil {
			if env.Code != 0 {
				return nil, "", errors.New(env.Msg)
			}
			return nil, "", fmt.Errorf("证书下载返回 JSON 而非证书文件（HTTP %d）", resp.StatusCode)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("证书下载失败: HTTP %d", resp.StatusCode)
	}
	name := "remlink-client"
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		for _, part := range strings.Split(cd, ";") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "filename=") {
				name = strings.Trim(part[len("filename="):], `"`)
			}
		}
	}
	return data, name, nil
}

// 修改本地账号密码
func (p *PortalManager) ChangePassword(oldPassword, newPassword string) error {
	return p.post("/portal/api/change_password", map[string]string{
		"old_password": oldPassword,
		"new_password": newPassword,
	}, nil)
}

// 用密码验证后查看当前 OTP 密钥与二维码
func (p *PortalManager) RevealOTP(password string) (map[string]any, error) {
	var out map[string]any
	err := p.post("/portal/api/otp/reveal", map[string]string{"password": password}, &out)
	return out, err
}

// 清理门户会话（断开时调用），断开操作不能等门户客户端的 30s 超时
func (p *PortalManager) Logout() error {
	if !p.ready() {
		return errNotConnected
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base()+"/portal/api/logout", nil)
	if err != nil {
		return err
	}
	setPortalAgent(req)
	resp, err := session.PortalClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodePortal("/portal/api/logout", resp, nil)
}

// 登录前接口（忘记密码/重置密码/强制改密）使用无会话 cookie 的独立客户端
func (p *PortalManager) publicPost(path string, payload any, out any) error {
	base, err := p.publicBase()
	if err != nil {
		return err
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := session.PortalPublicClient().Post(base+path, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decodePortal(path, resp, out)
}

// 申请重置密码邮件
func (p *PortalManager) ForgotPassword(username, email string) (string, error) {
	var out map[string]any
	err := p.publicPost("/portal/api/forgot_password", map[string]string{
		"username": username, "email": email,
	}, &out)
	if err != nil {
		return "", err
	}
	msg, _ := out["message"].(string)
	return msg, nil
}

// 校验重置令牌有效性
func (p *PortalManager) VerifyResetPassword(token string) (map[string]any, error) {
	base, err := p.publicBase()
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("%s/portal/api/reset_password/verify?token=%s",
		base, url.QueryEscape(token))
	resp, err := session.PortalPublicClient().Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	err = decodePortal("/portal/api/reset_password/verify", resp, &out)
	return out, err
}

// 用重置令牌设置新密码
func (p *PortalManager) ResetPassword(token, newPassword string) error {
	return p.publicPost("/portal/api/reset_password", map[string]string{
		"token": token, "new_password": newPassword,
	}, nil)
}

// 用强制改密令牌设置新密码
func (p *PortalManager) ForceChangePassword(token, newPassword, confirm string) error {
	return p.publicPost("/portal/api/force_change_password", map[string]string{
		"token": token, "new_password": newPassword, "new_password_confirm": confirm,
	}, nil)
}
