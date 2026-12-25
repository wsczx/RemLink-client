//go:build ignore

// 合并 amd64 与 arm64 的 Mach-O 为 universal 二进制，用法：go run scripts/macos_universal.go -out out.bin amd64.bin arm64.bin
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
)

type fatArch struct {
	CPUType    int32
	CPUSubType int32
	Offset     uint32
	Size       uint32
	Align      uint32
}

func main() {
	out := flag.String("out", "", "output path")
	flag.Parse()
	if *out == "" || flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: macos_universal.go -out <dst> <amd64> <arm64>")
		os.Exit(2)
	}
	amd64, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		panic(err)
	}
	arm64, err := os.ReadFile(flag.Arg(1))
	if err != nil {
		panic(err)
	}
	data, err := merge(amd64, arm64)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(*out, data, 0o755); err != nil {
		panic(err)
	}
}

func merge(amd64, arm64 []byte) ([]byte, error) {
	for _, b := range [][]byte{amd64, arm64} {
		if len(b) < 4 || bytes.Equal(b[:4], []byte{0xca, 0xfe, 0xba, 0xbe}) {
			return nil, fmt.Errorf("输入不是单架构 Mach-O")
		}
	}
	archs := []struct {
		data  []byte
		entry fatArch
	}{
		{amd64, fatArch{CPUType: 0x01000007, CPUSubType: 3, Align: 12}},
		{arm64, fatArch{CPUType: 0x0100000c, CPUSubType: 0, Align: 14}},
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, uint32(0xcafebabe))
	binary.Write(&buf, binary.BigEndian, uint32(len(archs)))
	headerSize := 8 + 20*len(archs)
	offset := uint32(headerSize)
	for i := range archs {
		align := uint32(1) << archs[i].entry.Align
		offset = (offset + align - 1) &^ (align - 1)
		archs[i].entry.Offset = offset
		archs[i].entry.Size = uint32(len(archs[i].data))
		offset += archs[i].entry.Size
	}
	for _, a := range archs {
		binary.Write(&buf, binary.BigEndian, a.entry)
	}
	for _, a := range archs {
		pad := int(a.entry.Offset) - buf.Len()
		if pad < 0 {
			return nil, fmt.Errorf("universal 布局错误")
		}
		buf.Write(make([]byte, pad))
		buf.Write(a.data)
	}
	return buf.Bytes(), nil
}
