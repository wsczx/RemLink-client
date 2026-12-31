package ui

import (
	"bytes"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIconValidPNG(t *testing.T) {
	b := Icon()
	if _, err := png.Decode(bytes.NewReader(b)); err != nil {
		t.Fatalf("icon not valid PNG: %v", err)
	}
	t.Logf("icon bytes=%d", len(b))
}

func TestSmallIconValidPNG(t *testing.T) {
	for _, size := range []int{16, 32, 48} {
		if _, err := png.Decode(bytes.NewReader(IconAt(size))); err != nil {
			t.Fatalf("icon%d not valid PNG: %v", size, err)
		}
	}
}

func TestTrayIconICO(t *testing.T) {
	b := TrayIcon()
	if len(b) < 22 || b[0] != 0 || b[1] != 0 || b[2] != 1 || b[3] != 0 {
		t.Fatalf("tray icon 不是 ICO: bytes=%d", len(b))
	}
	count := int(b[4]) | int(b[5])<<8
	if count != 5 {
		t.Fatalf("tray icon 条目数=%d, 期望 5", count)
	}
	for i, size := range []byte{16, 20, 24, 32, 48} {
		if dim := b[6+i*16]; dim != size {
			t.Fatalf("条目 %d 宽=%d, 期望 %d", i, dim, size)
		}
	}
}

func TestHandlerServesIndex(t *testing.T) {
	for _, path := range []string{"/", "/index.html"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, w.Code)
		}
		if !strings.Contains(w.Body.String(), `<div id="app">`) {
			t.Fatalf("%s unexpected body", path)
		}
	}
}

func TestHandlerServesLogo(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/logo.svg", nil)
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("logo status=%d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct == "" {
		t.Fatalf("missing content-type")
	}
	t.Logf("logo content-type=%q body=%d bytes", w.Header().Get("Content-Type"), w.Body.Len())
}
