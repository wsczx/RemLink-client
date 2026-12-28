//go:build windows

package base

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// 把内嵌的 wintun.dll 释放到 exe 同目录
func extractWintunDLL() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dst := filepath.Join(filepath.Dir(exe), "wintun.dll")

	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, wintunDLL) {
		return nil
	}

	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, wintunDLL, 0644); err != nil {
		return fmt.Errorf("写入 wintun.dll 临时文件失败: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		// 目标被占用时，若其内容已与内嵌版本一致则视为成功
		if cur, rerr := os.ReadFile(dst); rerr == nil && bytes.Equal(cur, wintunDLL) {
			return nil
		}
		return fmt.Errorf("替换 wintun.dll 失败（可能被占用）: %w", err)
	}
	return nil
}

func InitWintunDLL() {
	if err := extractWintunDLL(); err != nil {
		println("warning: 释放 wintun.dll 失败:", err.Error())
	}
}
