//go:build !android

package platform

import "runtime"

func DeviceInfo() (string, string) {
	return runtime.GOOS, runtime.GOARCH
}

func DeviceModel() string { return "" }
