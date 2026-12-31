//go:build !android || !cgo

package platform

import (
	"errors"
	"io"
)

func SetSSOHandler(fn func(string)) {}

func OpenVPN(configJSON string) (int, error) {
	return -1, errors.New("VpnService 仅支持 Android")
}

func OpenSSO(url string) {}

func CloseVPN() {}

func OpenWebVpn(url, fingerprint string) error { return nil }

func SaveCertFile(data []byte, name string) (string, error) {
	return "", errors.New("仅支持 Android")
}

func ReportStartupError(v ...any) {}

func StartupError() string { return "" }

func LogcatWriter() io.Writer { return io.Discard }

func OsVersion() string    { return "" }
func AppSignature() string { return "" }
func AppPackage() string   { return "" }

func NetInfo() string { return "" }
