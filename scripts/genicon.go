//go:build ignore

// 生成 Windows 图标 build/icon.ico、macOS 图标 build/icon.icns 与 Linux 图标 build/icon.png
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"remlink-client/ui"
)

var sizes = []int{16, 32, 48, 64, 128, 256}

func main() {
	src, err := png.Decode(bytes.NewReader(ui.Icon()))
	if err != nil {
		panic(err)
	}
	var entries [][]byte
	for _, s := range sizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, scale(src, s, s)); err != nil {
			panic(err)
		}
		entries = append(entries, buf.Bytes())
	}
	out := filepath.Join("build", "icon.ico")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, buildICO(entries), 0o644); err != nil {
		panic(err)
	}
	println("wrote", out)

	pngs := make(map[int][]byte)
	for _, s := range []int{16, 32, 64, 128, 256, 512, 1024} {
		var buf bytes.Buffer
		if err := png.Encode(&buf, scale(src, s, s)); err != nil {
			panic(err)
		}
		pngs[s] = buf.Bytes()
	}
	icnsOut := filepath.Join("build", "icon.icns")
	if err := os.WriteFile(icnsOut, buildICNS(pngs), 0o644); err != nil {
		panic(err)
	}
	println("wrote", icnsOut)

	pngOut := filepath.Join("build", "icon.png")
	if err := os.WriteFile(pngOut, pngs[256], 0o644); err != nil {
		panic(err)
	}
	println("wrote", pngOut)
}

func buildICNS(pngs map[int][]byte) []byte {
	types := []struct {
		ostype string
		size   int
	}{
		{"icp4", 16}, {"icp5", 32}, {"icp6", 64},
		{"ic07", 128}, {"ic08", 256}, {"ic09", 512}, {"ic10", 1024},
		{"ic11", 64}, {"ic12", 128}, {"ic13", 512}, {"ic14", 1024},
	}
	var buf bytes.Buffer
	buf.WriteString("icns")
	sizePos := buf.Len()
	binary.Write(&buf, binary.BigEndian, uint32(0))
	for _, t := range types {
		data := pngs[t.size]
		buf.WriteString(t.ostype)
		binary.Write(&buf, binary.BigEndian, uint32(8+len(data)))
		buf.Write(data)
	}
	binary.BigEndian.PutUint32(buf.Bytes()[sizePos:], uint32(buf.Len()))
	return buf.Bytes()
}

func buildICO(entries [][]byte) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(len(entries)))
	offset := uint32(6 + 16*len(entries))
	for i, data := range entries {
		dim := byte(sizes[i])
		if sizes[i] == 256 {
			dim = 0
		}
		buf.WriteByte(dim)
		buf.WriteByte(dim)
		buf.WriteByte(0)
		buf.WriteByte(0)
		binary.Write(&buf, binary.LittleEndian, uint16(1))
		binary.Write(&buf, binary.LittleEndian, uint16(32))
		binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
		binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(data))
	}
	for _, data := range entries {
		buf.Write(data)
	}
	return buf.Bytes()
}

func scale(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := float64(b.Min.Y) + (float64(y)+0.5)*float64(b.Dy())/float64(h) - 0.5
		y0 := clamp(int(sy), b.Min.Y, b.Max.Y-1)
		y1 := clamp(y0+1, b.Min.Y, b.Max.Y-1)
		fy := sy - float64(y0)
		for x := 0; x < w; x++ {
			sx := float64(b.Min.X) + (float64(x)+0.5)*float64(b.Dx())/float64(w) - 0.5
			x0 := clamp(int(sx), b.Min.X, b.Max.X-1)
			x1 := clamp(x0+1, b.Min.X, b.Max.X-1)
			fx := sx - float64(x0)
			var r, g, bl, a float64
			for _, p := range []struct {
				x, y, wx, wy float64
			}{
				{float64(x0), float64(y0), 1 - fx, 1 - fy},
				{float64(x1), float64(y0), fx, 1 - fy},
				{float64(x0), float64(y1), 1 - fx, fy},
				{float64(x1), float64(y1), fx, fy},
			} {
				pr, pg, pb, pa := src.At(int(p.x), int(p.y)).RGBA()
				wt := p.wx * p.wy
				r += float64(pr) * wt
				g += float64(pg) * wt
				bl += float64(pb) * wt
				a += float64(pa) * wt
			}
			dst.SetRGBA(x, y, color.RGBA{
				uint8(uint32(r) >> 8), uint8(uint32(g) >> 8),
				uint8(uint32(bl) >> 8), uint8(uint32(a) >> 8),
			})
		}
	}
	return dst
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
