package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWebViewCacheClearOnStart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, err := webviewCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if got := webviewUserDataPath(); got != dir {
		t.Fatalf("WebView 数据目录不一致: %s", got)
	}
	cached := filepath.Join(dir, "cache.bin")
	if err := os.WriteFile(cached, []byte("cached"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MarkWebViewCacheClear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cached); err != nil {
		t.Fatal("标记阶段不应立即删除缓存")
	}
	marker, err := webviewCacheMarker()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("清除标记未写入")
	}

	clearWebViewCacheOnStart()

	if _, err := os.Stat(cached); !os.IsNotExist(err) {
		t.Fatal("启动时应清除 WebView 缓存")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("清理后应删除标记")
	}
	clearWebViewCacheOnStart()
	if got := webviewUserDataPath(); got != dir {
		t.Fatalf("清理后数据目录应可重建: %s", got)
	}
}
