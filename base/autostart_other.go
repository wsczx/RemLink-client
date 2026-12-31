//go:build !windows && !linux && !darwin && !android && !ios

package base

import "errors"

func GetAutostart() (bool, error) { return false, nil }

func SetAutostart(bool) error { return errors.New("当前平台不支持开机自启") }

func AutostartMode() string { return "" }
