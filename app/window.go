package app

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"remlink-client/base"
	"remlink-client/session"
	"remlink-client/ui"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// 管理主窗口、门户窗口、登录窗口与系统托盘
type WindowManager struct {
	mu             sync.Mutex
	wailsApp       *application.App
	main           *application.WebviewWindow
	portalWin      *application.WebviewWindow
	webauthWin     *application.WebviewWindow
	tray           *application.SystemTray
	portalURL      string
	lastBase       string
	notifier       *notifications.NotificationService
	onWebAuthClose func()
	started        atomic.Bool
}

func newWindowManager() *WindowManager { return &WindowManager{} }

func webviewCacheDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "remlink", "webview"), nil
}

func webviewCacheMarker() (string, error) {
	p, err := base.Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(p), "clear-webview"), nil
}

func webviewUserDataPath() string {
	p, err := webviewCacheDir()
	if err != nil {
		return ""
	}
	if err := os.MkdirAll(p, 0o700); err != nil {
		return ""
	}
	return p
}

func WebViewCacheSize() int64 {
	if runtime.GOOS != "windows" {
		return 0
	}
	dir, err := webviewCacheDir()
	if err != nil {
		return 0
	}
	var size int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err == nil {
			size += info.Size()
		}
		return nil
	})
	return size
}

// 运行中 Chromium 锁住数据目录，标记到下次启动时清理
func MarkWebViewCacheClear() error {
	p, err := webviewCacheMarker()
	if err != nil {
		return err
	}
	return os.WriteFile(p, nil, 0o600)
}

func clearWebViewCacheOnStart() {
	p, err := webviewCacheMarker()
	if err != nil {
		return
	}
	if _, err := os.Stat(p); err != nil {
		return
	}
	dir, err := webviewCacheDir()
	if err != nil {
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		base.Warn("清除 WebView 缓存失败: ", err)
		return
	}
	if err := os.Remove(p); err != nil {
		base.Warn("清除 WebView 缓存标记失败: ", err)
		return
	}
	base.Info("已清除 WebView 缓存")
}

// 弹出系统保存对话框并直接写证书，避免 WebView 下载弹窗与不确定的下载目录
func (w *WindowManager) saveCertFile(data []byte, name string) (string, error) {
	if w.wailsApp == nil {
		return "", errors.New("窗口尚未就绪")
	}
	path, err := w.wailsApp.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:                "保存客户端证书",
		Filename:             name,
		ButtonText:           "保存",
		CanCreateDirectories: true,
	}).PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// 把所有窗口操作收敛到主线程执行并兜住 panic
// 避免后台 goroutine 跨线程调用 WebView2 触发进程崩溃
func (w *WindowManager) ui(fn func()) {
	if !w.started.Load() {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			base.Error("窗口调度 panic:", r)
		}
	}()
	application.InvokeSync(func() {
		defer func() {
			if r := recover(); r != nil {
				base.Error("窗口操作 panic:", r)
			}
		}()
		fn()
	})
}

// 装配 Wails 应用、主窗口与托盘并进入事件循环
func (w *WindowManager) start(svc *ClientService) error {
	notifier := svc.svc.Notifier

	wailsApp := application.New(application.Options{
		Name:        "RemLink",
		Description: "RemLink 安全远程接入客户端",
		Icon:        ui.Icon(),
		PanicHandler: func(d *application.PanicDetails) {
			base.Error("Wails panic:", d.Error, "\n", d.StackTrace)
		},
		ErrorHandler: func(err error) {
			base.Error("Wails error:", err)
		},
		Assets: application.AssetOptions{
			Middleware: func(next http.Handler) http.Handler {
				uiHandler := ui.Handler()
				return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
					if strings.HasPrefix(r.URL.Path, "/wails/") {
						next.ServeHTTP(rw, r)
						return
					}
					uiHandler.ServeHTTP(rw, r)
				})
			},
		},
		Services: []application.Service{
			application.NewService(svc),
			application.NewService(notifier),
		},
		Windows: application.WindowsOptions{WebviewUserDataPath: webviewUserDataPath()},
		Mac:     application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
	})

	w.mu.Lock()
	w.wailsApp = wailsApp
	w.notifier = notifier
	w.mu.Unlock()

	main := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                      "RemLink",
		BackgroundColour:           application.NewRGB(27, 33, 56),
		URL:                        "/",
		Frameless:                  true,
		Width:                      860,
		Height:                     600,
		MinWidth:                   860,
		MinHeight:                  600,
		DisableResize:              true,
		DefaultContextMenuDisabled: true,
	})
	main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !svc.svc.Config.Get().Tray() {
			_ = svc.Disconnect()
			w.quit()
			return
		}
		main.Hide()
		e.Cancel()
	})

	tray := wailsApp.SystemTray.New()
	tray.SetIcon(ui.Icon())
	tray.SetTooltip("RemLink：未连接")
	tray.SetMenu(application.NewMenuFromItems(
		application.NewMenuItem("显示窗口").OnClick(func(*application.Context) {
			main.SetURL("/")
			main.Show()
			main.Focus()
		}),
		application.NewMenuItem("进入门户").OnClick(func(*application.Context) {
			_ = svc.OpenPortal()
		}),
		application.NewMenuItem("断开连接").OnClick(func(*application.Context) {
			_ = svc.Disconnect()
		}),
		application.NewMenuItem("退出").OnClick(func(*application.Context) {
			_ = svc.Disconnect()
			wailsApp.Quit()
		}),
	))
	tray.OnClick(func() {
		main.SetURL("/")
		main.Show()
		main.Focus()
	})
	tray.Run()

	w.mu.Lock()
	w.main = main
	w.tray = tray
	w.mu.Unlock()

	w.started.Store(true)
	svc.autoConnect()

	err := wailsApp.Run()
	w.started.Store(false)
	if err != nil {
		return errors.New("运行应用失败: " + err.Error())
	}
	return nil
}

func (w *WindowManager) minimize() {
	w.ui(func() {
		w.mu.Lock()
		main := w.main
		w.mu.Unlock()
		if main != nil {
			main.Minimise()
		}
	})
}

func (w *WindowManager) hide() {
	w.ui(func() {
		w.mu.Lock()
		main := w.main
		w.mu.Unlock()
		if main != nil {
			main.Hide()
		}
	})
}

func (w *WindowManager) closeWindow(svc *ClientService) {
	if svc.svc.Config.Get().Tray() {
		w.hide()
		return
	}
	w.quit()
}

func (w *WindowManager) quit() {
	w.mu.Lock()
	app := w.wailsApp
	w.mu.Unlock()
	if app != nil {
		app.Quit()
	}
}

func (w *WindowManager) portalWindow() (*application.WebviewWindow, error) {
	w.mu.Lock()
	app := w.wailsApp
	win := w.portalWin
	w.mu.Unlock()
	if app == nil {
		return nil, errors.New("应用尚未就绪")
	}
	if win != nil {
		return win, nil
	}
	var created *application.WebviewWindow
	w.ui(func() {
		created = app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title:                      "RemLink 门户",
			BackgroundColour:           application.NewRGB(27, 33, 56),
			Width:                      1000,
			Height:                     720,
			MinWidth:                   820,
			MinHeight:                  600,
			DefaultContextMenuDisabled: true,
		})
		w.mu.Lock()
		w.portalWin = created
		w.mu.Unlock()
		created.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			w.mu.Lock()
			if w.portalWin == created {
				w.portalWin = nil
			}
			w.mu.Unlock()
		})
	})
	if created == nil {
		return nil, errors.New("应用尚未就绪")
	}
	return created, nil
}

func (w *WindowManager) openPortal() error {
	w.mu.Lock()
	u := w.portalURL
	lastBase := w.lastBase
	w.mu.Unlock()
	if u == "" {
		u = lastBase + "/ui/#/portal"
	}
	win, err := w.portalWindow()
	if err != nil {
		return err
	}
	w.ui(func() {
		win.Show()
		win.Focus()
		win.SetURL(u)
	})
	return nil
}

func (w *WindowManager) openApp(raw string) error {
	if raw == "" {
		return errors.New("应用地址为空")
	}
	grant := session.WebVPNGrantFor(raw)
	base.Info("打开 WebVPN 应用 ", raw, " grant=", grant != "")
	if grant != "" {
		if u, err := url.Parse(raw); err == nil {
			q := u.Query()
			q.Set("webvpn_grant", grant)
			u.RawQuery = q.Encode()
			raw = u.String()
		}
	}
	win, err := w.portalWindow()
	if err != nil {
		return err
	}
	w.ui(func() {
		win.Show()
		win.Focus()
		win.SetURL(raw)
	})
	return nil
}

func (w *WindowManager) openWebAuth(u string) {
	w.ui(func() {
		w.mu.Lock()
		app := w.wailsApp
		existing := w.webauthWin
		w.mu.Unlock()
		if app == nil {
			app = application.Get()
			if app != nil {
				w.mu.Lock()
				w.wailsApp = app
				w.mu.Unlock()
			}
		}
		if app == nil {
			return
		}
		if existing != nil {
			existing.SetURL(u)
			existing.Show()
			existing.Focus()
			return
		}
		win := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title:                      "RemLink 登录",
			BackgroundColour:           application.NewRGB(27, 33, 56),
			Width:                      1000,
			Height:                     720,
			MinWidth:                   820,
			MinHeight:                  600,
			DefaultContextMenuDisabled: true,
		})
		w.mu.Lock()
		w.webauthWin = win
		w.mu.Unlock()
		win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			w.mu.Lock()
			owned := w.webauthWin == win
			if owned {
				w.webauthWin = nil
			}
			w.portalWin = nil
			cb := w.onWebAuthClose
			w.mu.Unlock()
			if owned && cb != nil {
				base.SafeGo(cb)
			}
		})
		win.Show()
		win.SetURL(u)
		win.Focus()
	})
}

func (w *WindowManager) promoteToPortal() {
	w.ui(func() {
		w.mu.Lock()
		win := w.webauthWin
		u := w.portalURL
		lastBase := w.lastBase
		w.mu.Unlock()
		if win == nil {
			return
		}
		if u == "" {
			u = lastBase + "/ui/#/portal"
		}
		w.mu.Lock()
		if w.webauthWin == win {
			w.portalWin = win
			w.webauthWin = nil
		}
		w.mu.Unlock()
		win.SetTitle("RemLink 门户")
		win.SetURL(u)
		win.Focus()
	})
}

func (w *WindowManager) closeWebAuth() {
	w.ui(func() {
		w.mu.Lock()
		win := w.webauthWin
		w.webauthWin = nil
		w.mu.Unlock()
		if win != nil {
			win.Close()
		}
	})
}

func (w *WindowManager) setPortalURL(u string) {
	w.mu.Lock()
	w.portalURL = u
	w.mu.Unlock()
}

func (w *WindowManager) setLastBase(base string) {
	w.mu.Lock()
	w.lastBase = base
	w.mu.Unlock()
}

func (w *WindowManager) notify(e base.Event) {
	if e.Kind != "notice" || e.Notice == nil || (e.Notice.Level != "warn" && e.Notice.Level != "error") {
		return
	}
	w.mu.Lock()
	notifier := w.notifier
	w.mu.Unlock()
	if notifier == nil {
		return
	}
	_ = notifier.SendNotification(notifications.NotificationOptions{
		ID:    "remlink-" + fmt.Sprint(time.Now().UnixNano()),
		Title: "RemLink 警告",
		Body:  e.Notice.Text,
	})
}

func (w *WindowManager) handleEvent(e base.Event) {
	w.ui(func() {
		w.mu.Lock()
		main := w.main
		tray := w.tray
		lastBase := w.lastBase
		w.mu.Unlock()

		if e.Kind == "sso-login" && e.URL != "" {
			w.openWebAuth(e.URL)
			return
		}
		if e.Kind == "status" && main != nil {
			switch e.Status {
			case base.StatusConnected:
				w.promoteToPortal()
			case base.StatusError, base.StatusDisconnected:
				w.closeWebAuth()
			}
		}
		if tray != nil {
			if text := trayTooltip(e, lastBase); text != "" {
				tray.SetTooltip(text)
			}
		}
	})
}

// 返回空串表示不更新托盘提示
func trayTooltip(e base.Event, server string) string {
	switch e.Kind {
	case "error":
		return "RemLink：连接失败"
	case "status":
		switch e.Status {
		case base.StatusConnected:
			return "RemLink：已连接 " + server
		case base.StatusConnecting:
			return "RemLink：连接中…"
		case base.StatusNeedAuth:
			return "RemLink：等待认证…"
		case base.StatusReconnecting:
			return "RemLink：重连中…"
		case base.StatusError:
			return "RemLink：连接失败"
		case base.StatusIdle, base.StatusDisconnected:
			return "RemLink：未连接"
		}
	}
	return ""
}
