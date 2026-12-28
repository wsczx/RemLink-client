package base

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestDeviceIDStableAndSeedBound(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	id := DeviceID()
	if !uuidPattern.MatchString(id) {
		t.Fatalf("设备 ID 格式不正确: %s", id)
	}
	if got := DeviceID(); got != id {
		t.Fatalf("同一台机器的设备 ID 不稳定: %s -> %s", id, got)
	}
	p, err := deviceSeedPath()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("种子文件权限应为 0600，实际 %v", fi.Mode().Perm())
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	seed := strings.TrimSpace(string(data))
	if !validSeed(seed) || deriveDeviceID(seed, machineID()) != id {
		t.Fatal("设备 ID 并非由持久种子与本机标识共同派生")
	}
	if deriveDeviceID(seed, "another-machine") == id {
		t.Fatal("种子被拷到别的机器时不应沿用原设备 ID")
	}
	if deriveDeviceID("00000000-0000-4000-8000-000000000000", machineID()) == id {
		t.Fatal("随机种子未参与设备 ID 计算")
	}
}

func TestDeviceIDNewSeedOnDifferentInstall(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	first := DeviceID()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if got := DeviceID(); got == first {
		t.Fatal("不同安装实例应生成不同设备 ID")
	}
}

func TestDeviceIDRepairsBrokenSeed(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p, err := deviceSeedPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	id := DeviceID()
	if !uuidPattern.MatchString(id) {
		t.Fatalf("损坏种子未重新生成: %s", id)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !validSeed(strings.TrimSpace(string(data))) {
		t.Fatal("修复后的种子格式不正确")
	}
}
