//go:build ignore

// 生成 Windows 图标 build/icon.ico、macOS 图标 build/icon.icns 与 Linux 图标 build/icon.png
package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"

	"remlink-client/ui"
)

var sizes = []int{16, 32, 48, 64, 128, 256}

func main() {
	out := filepath.Join("build", "icon.ico")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, ui.IconICO(sizes...), 0o644); err != nil {
		panic(err)
	}
	println("wrote", out)

	pngs := make(map[int][]byte)
	for _, s := range []int{16, 32, 64, 128, 256, 512, 1024} {
		pngs[s] = ui.IconAt(s)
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
