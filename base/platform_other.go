//go:build !windows

package base

import "errors"

func GetAutostart() (bool, error) { return false, nil }

func SetAutostart(bool) error { return errors.New("仅 Windows 支持开机自启") }

func AutostartMode() string { return "" }

func InitWintunDLL() {}
