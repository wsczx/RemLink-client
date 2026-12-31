package ui

import (
	"bytes"
	"embed"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"math"
	"net/http"
	"time"
)

//go:embed all:assets
var assetsFS embed.FS

// 返回 http.Handler，提供客户端原生引导页（index.html / styles.css / app.js / logo.svg）
func Handler() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			data, err := fs.ReadFile(sub, "index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(data))
			return
		}
		files.ServeHTTP(w, r)
	})
	return mux
}

// 生成 256x256 的 PNG 图标，与 RemLink 真实 logo 保持一致：
// 纯色 #0EA5E9 圆角矩形 + 浅色箭头折线 + 三个节点圆点，用于窗口与关于页
func Icon() []byte { return renderIcon(256, false) }

// 托盘图标：多尺寸 ICO（16/20/24/32/48），Wails 按 SM_CXSMICON 选中生条目原样上屏，
// 避免 PNG 被系统缩放到 16px 的模糊
func TrayIcon() []byte { return IconICO(16, 20, 24, 32, 48) }

// 指定尺寸的图标；小尺寸自动加粗线条并提亮节点
func IconAt(size int) []byte {
	if size <= 48 {
		return renderIcon(size, true)
	}
	return renderIcon(size, false)
}

// 按 64 基准设计参数渲染任意尺寸；bold=true 时加粗线条，箭头改浅蓝、节点改纯白，
// 保证 16px 缩放后节点仍与线条区分
func renderIcon(size int, bold bool) []byte {
	s := float64(size) / 64
	stroke, dot, centerDot := 5.0, 5.0, 4.0
	strokeColor := color.RGBA{240, 249, 255, 255} // #F0F9FF
	dotColor := color.RGBA{186, 230, 253, 255}    // #BAE6FD
	if bold {
		stroke, dot, centerDot = 7, 6, 5
		strokeColor = color.RGBA{255, 255, 255, 255}
		dotColor = color.RGBA{186, 230, 253, 255} // #BAE6FD
	}
	blue := color.RGBA{14, 165, 233, 255} // #0EA5E9

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	drawRoundRect(img, 2*s, 2*s, 62*s, 62*s, 14*s, blue)
	drawThickLine(img, 14*s, 40*s, 30*s, 24*s, stroke*s, strokeColor)
	drawThickLine(img, 30*s, 24*s, 38*s, 32*s, stroke*s, strokeColor)
	drawThickLine(img, 30*s, 24*s, 50*s, 24*s, stroke*s, strokeColor)
	drawThickLine(img, 50*s, 24*s, 42*s, 34*s, stroke*s, strokeColor)
	drawDisk(img, 14*s, 40*s, dot*s, dotColor)
	drawDisk(img, 50*s, 24*s, dot*s, dotColor)
	drawDisk(img, 30*s, 24*s, centerDot*s, dotColor)

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// 把各尺寸 PNG 图标打包为 ICO；256 档目录项宽高写 0
func IconICO(sizes ...int) []byte {
	entries := make([][]byte, len(sizes))
	for i, s := range sizes {
		entries[i] = renderIcon(s, s <= 48)
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(len(sizes)))
	offset := uint32(6 + 16*len(sizes))
	for i, s := range sizes {
		dim := byte(s)
		if s == 256 {
			dim = 0
		}
		buf.WriteByte(dim)
		buf.WriteByte(dim)
		buf.WriteByte(0)
		buf.WriteByte(0)
		binary.Write(&buf, binary.LittleEndian, uint16(1))
		binary.Write(&buf, binary.LittleEndian, uint16(32))
		binary.Write(&buf, binary.LittleEndian, uint32(len(entries[i])))
		binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(entries[i]))
	}
	for _, data := range entries {
		buf.Write(data)
	}
	return buf.Bytes()
}

func drawRoundRect(img *image.RGBA, x0, y0, x1, y1, r float64, c color.RGBA) {
	for y := int(math.Floor(y0)); y < int(math.Ceil(y1)); y++ {
		for x := int(math.Floor(x0)); x < int(math.Ceil(x1)); x++ {
			if inRoundRect(float64(x)-x0, float64(y)-y0, x1-x0, y1-y0, r) {
				img.Set(x, y, c)
			}
		}
	}
}

func inRoundRect(x, y, w, h, r float64) bool {
	if x < r && y < r {
		return math.Hypot(x-r, y-r) <= r
	}
	if x >= w-r && y < r {
		return math.Hypot(x-(w-r), y-r) <= r
	}
	if x < r && y >= h-r {
		return math.Hypot(x-r, y-(h-r)) <= r
	}
	if x >= w-r && y >= h-r {
		return math.Hypot(x-(w-r), y-(h-r)) <= r
	}
	return true
}

func drawDisk(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	for y := int(math.Floor(cy - r)); y <= int(math.Ceil(cy+r)); y++ {
		for x := int(math.Floor(cx - r)); x <= int(math.Ceil(cx+r)); x++ {
			if math.Hypot(float64(x)-cx, float64(y)-cy) <= r {
				img.Set(x, y, c)
			}
		}
	}
}

// drawThickLine 以 r=w/2 的实心圆沿线段填充，天然得到圆头线段
func drawThickLine(img *image.RGBA, x0, y0, x1, y1, w float64, c color.RGBA) {
	steps := max(int(math.Hypot(x1-x0, y1-y0))*2, 1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		drawDisk(img, x0+t*(x1-x0), y0+t*(y1-y0), w/2, c)
	}
}
