//go:build windows

package tunnel

import (
	"errors"
	"os/exec"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wintun"
	"remlink-client/base"
)

var (
	modSetupAPI = windows.NewLazySystemDLL("setupapi.dll")

	procSetupDiGetClassDevsEx   = modSetupAPI.NewProc("SetupDiGetClassDevsExW")
	procSetupDiEnumDeviceInfo   = modSetupAPI.NewProc("SetupDiEnumDeviceInfo")
	procSetupDiGetDeviceRegProp = modSetupAPI.NewProc("SetupDiGetDeviceRegistryPropertyW")
	procSetupDiRemoveDevice     = modSetupAPI.NewProc("SetupDiRemoveDevice")
	procSetupDiDestroyDeviceInf = modSetupAPI.NewProc("SetupDiDestroyDeviceInfoList")
)

const (
	digcfPresent    = 0x00000001
	digcfAllClasses = 0x00000004
	spdrpHardwareID = 0x0000000F
	spdrpDeviceDesc = 0x0000000B
)

// SP_DEVINFO_DATA 对应 Windows setupapi 的 SP_DEVINFO_DATA 结构
type spDevInfoData struct {
	CbSize    uint32
	ClassGuid windows.GUID
	DevInst   uint32
	Reserved  uintptr
}

// 删除硬件 ID 含 "Wintun" 的残留虚拟网卡设备
// 仅在驱动自愈分支调用，用于解除「残留适配器占用驱动 → Uninstall 失败」的死锁
func removeStaleWintunAdapters() {
	const netClassGUID = "{4D36E972-E325-11CE-BFC1-08002BE10318}"
	guid, err := windows.GUIDFromString(netClassGUID)
	if err != nil {
		return
	}
	hdev, _, _ := procSetupDiGetClassDevsEx.Call(
		uintptr(unsafe.Pointer(&guid)), 0, 0, digcfPresent|digcfAllClasses, 0, 0, 0)
	if hdev == 0 || hdev == ^uintptr(0) {
		return
	}
	defer procSetupDiDestroyDeviceInf.Call(hdev)

	buf := make([]byte, 4096)
	for i := uint32(0); i < 256; i++ {
		var devInfo spDevInfoData
		devInfo.CbSize = uint32(unsafe.Sizeof(devInfo))
		ret, _, _ := procSetupDiEnumDeviceInfo.Call(hdev, uintptr(i), uintptr(unsafe.Pointer(&devInfo)))
		if ret == 0 {
			break
		}
		// 读硬件 ID（REG_MULTI_SZ）判断是否 Wintun 设备
		var required uint32
		procSetupDiGetDeviceRegProp.Call(hdev, uintptr(unsafe.Pointer(&devInfo)),
			spdrpHardwareID, 0, 0, 0, uintptr(unsafe.Pointer(&required)))
		if required == 0 || required > uint32(len(buf)) {
			continue
		}
		ret, _, _ = procSetupDiGetDeviceRegProp.Call(hdev, uintptr(unsafe.Pointer(&devInfo)),
			spdrpHardwareID, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(required), 0)
		if ret == 0 {
			continue
		}
		// REG_MULTI_SZ 为 UTF-16LE，需按 uint16 解码后再匹配
		u16 := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[0])), required/2)
		ids := strings.ToLower(windows.UTF16ToString(u16))
		if strings.Contains(ids, "wintun") {
			procSetupDiRemoveDevice.Call(hdev, uintptr(unsafe.Pointer(&devInfo)))
		}
	}
}

// 彻底清理残留的 Wintun 适配器与 OEM INF 驱动包
//
// 关键：wintun.Uninstall() 只删驱动服务，删不掉 Windows 驱动仓库（DriverStore）
// 里残留的 oemXX.inf（Original Name = wintun.inf）。一旦 oem inf 残留而
// wintun.sys 缺失，WintunCreateAdapter 认为驱动已装、不再重装 sys，
// 启动服务时报 "The system cannot find the file specified"
// 必须用 pnputil /delete-driver 删除 oem inf，Wintun 才能重新完整安装驱动
func healWintunDriver() {
	removeStaleWintunAdapters()
	_ = wintun.Uninstall()

	out, err := exec.Command("pnputil", "/enum-drivers").Output()
	if err != nil {
		base.Warn("pnputil /enum-drivers 失败:", err)
		return
	}
	// 以空行分段，每段找 Published Name 与 Original Name
	var published, original string
	flush := func() {
		if published != "" && strings.EqualFold(strings.TrimSpace(original), "wintun.inf") {
			base.Info("清理残留 Wintun 驱动包:", published)
			_ = exec.Command("pnputil", "/delete-driver", published, "/uninstall", "/force").Run()
		}
		published, original = "", ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		if v, ok := cutAfter(line, "Published Name"); ok {
			published = strings.TrimSpace(v)
		} else if v, ok := cutAfter(line, "Original Name"); ok {
			original = strings.TrimSpace(v)
		}
	}
	flush()
	// 残留 sys 文件，删除后 Wintun 重装会重新释放
	_ = exec.Command("cmd", "/c", "del /f /q %SystemRoot%\\System32\\drivers\\wintun.sys").Run()
}

func HealWintun() {
	healWintunDriver()
}

// 仅驱动文件缺失/残留才允许系统级自愈，避免权限不足等失败误删驱动
func wintunDriverStale(err error) bool {
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "cannot find the file") || strings.Contains(msg, "找不到指定的文件")
}

func cutAfter(s, key string) (string, bool) {
	i := strings.Index(s, key)
	if i < 0 {
		return "", false
	}
	rest := s[i+len(key):]
	if colon := strings.Index(rest, ":"); colon >= 0 {
		return rest[colon+1:], true
	}
	return "", false
}
