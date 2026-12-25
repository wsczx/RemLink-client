//go:build linux

package base

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const helperInstallPath = "/usr/local/libexec/remlink-helper"

type helperRequest struct {
	Action string   `json:"action"`
	Name   string   `json:"name,omitempty"`
	Args   []string `json:"args,omitempty"`
	Stdin  string   `json:"stdin,omitempty"`
}

type helperResponse struct {
	Output  string `json:"output,omitempty"`
	Error   string `json:"error,omitempty"`
	TunName string `json:"tun_name,omitempty"`
}

var (
	helperInstallMu sync.Mutex
	helperDialMu    sync.Mutex
)

func helperSocketPath() string {
	home, err := os.UserConfigDir()
	if err != nil {
		home = os.TempDir()
	}
	dir := filepath.Join(home, "remlink")
	_ = os.MkdirAll(dir, 0o700)
	return filepath.Join(dir, "helper.sock")
}

func helperInstalled() bool {
	fi, err := os.Stat(helperInstallPath)
	if err != nil || fi.IsDir() {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Uid == 0 && fi.Mode()&os.ModeSetuid != 0
}

func helperBundlePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	for _, p := range []string{
		filepath.Join(dir, "remlink-helper"),
		filepath.Join(dir, "libexec", "remlink-helper"),
	} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("应用目录中缺少权限助手 remlink-helper")
}

func helperMatchesBundle(src string) bool {
	installed, err := os.ReadFile(helperInstallPath)
	if err != nil {
		return false
	}
	bundled, err := os.ReadFile(src)
	if err != nil {
		return false
	}
	return sha256.Sum256(installed) == sha256.Sum256(bundled)
}

// AdminHelperInstalled 返回 root 助手是否已安装
func AdminHelperInstalled() bool { return helperInstalled() }

// EnsureAdminHelper 首次以管理员权限安装 setuid root 助手，后续连接直接复用
func EnsureAdminHelper() error {
	helperInstallMu.Lock()
	defer helperInstallMu.Unlock()
	src, err := helperBundlePath()
	if err != nil {
		return err
	}
	if helperInstalled() && helperMatchesBundle(src) {
		return nil
	}
	script := fmt.Sprintf(
		`set -e; mkdir -p /usr/local/libexec; pkill -x remlink-helper 2>/dev/null || true; install -m 4755 -o root -g root %s %s`,
		shellQuote(src), helperInstallPath,
	)
	var out []byte
	var runErr error
	if _, err := exec.LookPath("pkexec"); err == nil {
		out, runErr = exec.Command("pkexec", "sh", "-c", script).CombinedOutput()
	}
	if runErr != nil {
		if _, err := exec.LookPath("sudo"); err != nil {
			if out == nil {
				return fmt.Errorf("安装管理员权限助手失败：系统缺少 pkexec 或 sudo")
			}
		} else {
			out, runErr = exec.Command("sudo", "sh", "-c", script).CombinedOutput()
		}
	}
	if runErr != nil {
		return fmt.Errorf("安装管理员权限助手失败（需输入管理员密码）: %w: %s", runErr, strings.TrimSpace(string(out)))
	}
	if !helperInstalled() {
		return errors.New("权限助手安装后未获得 root 权限")
	}
	Info("管理员权限助手已安装")
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func helperDial() (*net.UnixConn, error) {
	helperDialMu.Lock()
	defer helperDialMu.Unlock()
	sock := helperSocketPath()
	conn, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err == nil {
		return conn.(*net.UnixConn), nil
	}
	_ = os.Remove(sock)
	cmd := exec.Command(helperInstallPath, "-socket", sock)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动权限助手失败: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("unix", sock, 200*time.Millisecond)
		if err == nil {
			return conn.(*net.UnixConn), nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, errors.New("权限助手未就绪")
}

func helperCall(req helperRequest, withFD bool) (helperResponse, int, error) {
	if err := EnsureAdminHelper(); err != nil {
		return helperResponse{}, -1, err
	}
	conn, err := helperDial()
	if err != nil {
		return helperResponse{}, -1, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))

	body, err := json.Marshal(req)
	if err != nil {
		return helperResponse{}, -1, err
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	if _, err := conn.Write(append(hdr[:], body...)); err != nil {
		return helperResponse{}, -1, err
	}

	oob := make([]byte, unix.CmsgSpace(4))
	n, oobn, _, _, err := conn.ReadMsgUnix(hdr[:], oob)
	if err != nil {
		return helperResponse{}, -1, err
	}
	if n != 4 {
		return helperResponse{}, -1, errors.New("权限助手响应异常")
	}
	respBody := make([]byte, binary.BigEndian.Uint32(hdr[:]))
	if _, err := io.ReadFull(conn, respBody); err != nil {
		return helperResponse{}, -1, err
	}
	var resp helperResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return helperResponse{}, -1, err
	}
	if resp.Error != "" {
		return resp, -1, errors.New(resp.Error)
	}
	fd := -1
	if withFD && oobn > 0 {
		msgs, err := unix.ParseSocketControlMessage(oob[:oobn])
		if err != nil {
			return resp, -1, err
		}
		for _, m := range msgs {
			rights, err := unix.ParseUnixRights(&m)
			if err != nil {
				continue
			}
			if len(rights) > 0 {
				fd = rights[0]
				break
			}
		}
		if fd < 0 {
			return resp, -1, errors.New("权限助手未返回 tun 文件描述符")
		}
	}
	return resp, fd, nil
}

// HelperExec 通过 root 助手执行白名单系统命令
func HelperExec(name string, args []string, stdin string) (string, error) {
	resp, _, err := helperCall(helperRequest{
		Action: "exec",
		Name:   name,
		Args:   args,
		Stdin:  stdin,
	}, false)
	return resp.Output, err
}

// HelperOpenTUN 通过 root 助手创建 tun 并接收其文件描述符
func HelperOpenTUN(name string) (int, string, error) {
	resp, fd, err := helperCall(helperRequest{Action: "open-tun", Name: name}, true)
	return fd, resp.TunName, err
}

// HelperReadResolvConf 读取原始 /etc/resolv.conf 用于断开后恢复
func HelperReadResolvConf() (string, error) {
	resp, _, err := helperCall(helperRequest{Action: "resolv-read"}, false)
	return resp.Output, err
}

// HelperWriteResolvConf 写入 /etc/resolv.conf
func HelperWriteResolvConf(content string) error {
	_, _, err := helperCall(helperRequest{Action: "resolv-write", Stdin: content}, false)
	return err
}

// HelperEnableIPv6 解除新建 tun 接口的 disable_ipv6
func HelperEnableIPv6(name string) error {
	_, _, err := helperCall(helperRequest{Action: "ipv6-enable", Name: name}, false)
	return err
}
