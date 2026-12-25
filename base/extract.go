//go:build windows

package base

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

// 把内嵌的 wintun.dll 释放到 exe 同目录
//
// golang.zx2c4.com/wintun 用
//
//	windows.LoadLibraryEx("wintun.dll", 0, LOAD_LIBRARY_SEARCH_APPLICATION_DIR|LOAD_LIBRARY_SEARCH_SYSTEM32)
//
// 加载，只会在 exe 目录与 system32 查找 wintun.dll
//
// 关键：不能每次启动都无条件删除重写。首次连接成功后 wintun.sys 驱动已装入系统、
// wintun.dll 可能被驱动服务或进程占用，此时强删会失败（或被忽略）并留下损坏/缺失的 dll，
// 导致后续 WintunCreateAdapter 报 "The system cannot find the file specified"
// 因此：内容一致则跳过；不一致才原子替换；替换失败则明确报错，不静默继续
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
