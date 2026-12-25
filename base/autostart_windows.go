//go:build windows

package base

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	autostartKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartName = "RemLink"
)

// AutostartMode 返回当前自启方式：task 计划任务、run 注册表、"" 未启用
func AutostartMode() string {
	if taskExists(autostartName) {
		return "task"
	}
	if runValueExists() {
		return "run"
	}
	return ""
}

func GetAutostart() (bool, error) {
	return AutostartMode() != "", nil
}

func SetAutostart(on bool) error {
	if !on {
		return disableAutostart()
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := taskCreate(autostartName, exe); err != nil {
		Warn("创建开机自启计划任务失败，回退注册表 Run 项: ", err)
		if err := runSet(exe); err != nil {
			return err
		}
		Info("开机自启已启用（注册表 Run 项，登录需确认 UAC）")
		return nil
	}
	_ = runDelete()
	Info("开机自启已启用（计划任务，登录免 UAC）")
	return nil
}

func disableAutostart() error {
	taskErr := taskDelete(autostartName)
	runErr := runDelete()
	if taskErr != nil {
		Warn("删除开机自启计划任务失败: ", taskErr)
	}
	if runErr != nil {
		Warn("删除开机自启 Run 项失败: ", runErr)
	}
	if taskErr != nil && runErr != nil {
		return errors.Join(taskErr, runErr)
	}
	return nil
}

func schtasks(args ...string) ([]byte, error) {
	cmd := exec.Command("schtasks", args...)
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd.CombinedOutput()
}

func taskExists(name string) bool {
	out, err := schtasks("/query", "/tn", name, "/fo", "csv", "/nh")
	return err == nil && strings.Contains(string(out), name)
}

func taskCreate(name, exe string) error {
	out, err := schtasks("/create", "/tn", name, "/tr", `"`+exe+`"`, "/sc", "onlogon", "/rl", "highest", "/f")
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return errors.New(msg)
	}
	return nil
}

func taskDelete(name string) error {
	out, err := schtasks("/delete", "/tn", name, "/f")
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if !taskNotFound(msg) {
			if msg == "" {
				return err
			}
			return errors.New(msg)
		}
	}
	if taskExists(name) {
		return errors.New("计划任务删除后仍存在: " + name)
	}
	return nil
}

func taskNotFound(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "does not exist") ||
		strings.Contains(lower, "cannot find the file") ||
		strings.Contains(lower, "cannot find the path") ||
		strings.Contains(msg, "不存在") ||
		strings.Contains(msg, "找不到")
}

func runValueExists() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(autostartName)
	return err == nil
}

func runSet(exe string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(autostartName, `"`+exe+`"`)
}

func runDelete() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, autostartKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer k.Close()
	err = k.DeleteValue(autostartName)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}
