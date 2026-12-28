package base

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/elastic/go-sysinfo"
)

const deviceDomain = "remlink-client/device-id/v1"

var deviceSeedMu sync.Mutex

// 随机种子与本机标识共同派生设备 ID，拷贝种子到别的机器不会沿用原 ID
func DeviceID() string {
	seed, err := deviceSeed()
	if err != nil {
		Warn("设备 ID 种子不可用: ", err)
		return machineID()
	}
	return deriveDeviceID(seed, machineID())
}

func deviceSeed() (string, error) {
	deviceSeedMu.Lock()
	defer deviceSeedMu.Unlock()
	p, err := deviceSeedPath()
	if err != nil {
		return "", err
	}
	if data, err := os.ReadFile(p); err == nil {
		if seed := strings.TrimSpace(string(data)); validSeed(seed) {
			return seed, nil
		}
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	seed := uuidText(buf)
	if err := writeFileAtomic(p, []byte(seed+"\n"), 0o600); err != nil {
		return "", err
	}
	return seed, nil
}

func deviceSeedPath() (string, error) {
	p, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(p), "device-id"), nil
}

func validSeed(s string) bool {
	if len(s) != 36 {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	return err == nil
}

func deriveDeviceID(seed, machine string) string {
	sum := sha256.Sum256([]byte(deviceDomain + "\x00" + seed + "\x00" + runtime.GOOS + "/" + runtime.GOARCH + "\x00" + machine))
	return uuidText(sum[:])
}

func uuidText(b []byte) string {
	v := append([]byte{}, b[:16]...)
	v[6] = (v[6] & 0x0f) | 0x40
	v[8] = (v[8] & 0x3f) | 0x80
	h := hex.EncodeToString(v)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func machineID() string {
	if host, err := sysinfo.Host(); err == nil {
		info := host.Info()
		if info.UniqueID != "" {
			return info.UniqueID
		}
		if info.Hostname != "" {
			return info.Hostname
		}
	}
	if name, err := os.Hostname(); err == nil && name != "" {
		return name
	}
	return runtime.GOOS + "/" + runtime.GOARCH
}
