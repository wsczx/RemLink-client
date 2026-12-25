#!/bin/bash
# 交叉编译客户端：scripts/build.sh <os> <arch>
# os: windows | linux | darwin，arch: amd64 | arm64
set -e

OS="${1:-windows}"
ARCH="${2:-amd64}"
case "$OS" in windows|linux|darwin) ;; *) echo "不支持的系统: $OS"; exit 1;; esac
case "$ARCH" in amd64|arm64) ;; *) echo "不支持的架构: $ARCH"; exit 1;; esac

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR/.."

ver=$(cat version 2>/dev/null || echo "0.0.0")
commitId=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
buildDate=$(date -Iseconds)

echo "=============================="
echo "  系统:   $OS/$ARCH"
echo "  版本:   $ver"
echo "  Commit: $(printf '%s' "$commitId" | cut -c1-8)"
echo "  日期:   $buildDate"
echo "=============================="

out="remlink-client"
[ "$OS" = "windows" ] && out="remlink-client.exe"

# Windows 资源（图标 + manifest + 版本信息）生成 .syso 并嵌入 exe
syso=""
if [ "$OS" = "windows" ]; then
    if ! command -v wails3 &>/dev/null; then
        export PATH="$(go env GOPATH)/bin:$PATH"
    fi
    if ! command -v wails3 &>/dev/null; then
        echo "未找到 wails3，请先安装："
        echo "  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"
        exit 1
    fi

    echo "生成图标 build/icon.ico ..."
    GOWORK=off go run scripts/genicon.go
    echo "生成版本信息 build/info.json ..."
    mkdir -p build
    cat > build/info.json <<JSON
{
  "fixed": {
    "file_version": "$ver"
  },
  "info": {
    "0000": {
      "ProductVersion": "$ver",
      "CompanyName": "RemLink",
      "FileDescription": "RemLink 安全远程接入客户端",
      "LegalCopyright": "Copyright © 2026 RemLink",
      "ProductName": "RemLink",
      "Comments": ""
    }
  }
}
JSON
    syso="wails_${OS}_${ARCH}.syso"
    echo "生成资源 $syso ..."
    wails3 generate syso -arch "$ARCH" \
      -icon build/icon.ico \
      -manifest scripts/windows.manifest \
      -info build/info.json \
      -out "$syso"
fi

echo "交叉编译 $OS/$ARCH ..."
flags="-H=windowsgui -w -s"
tags="-tags production"
if [ "$OS" != "windows" ]; then
    flags="-w -s"
    tags="-tags production,purego"
fi
GOWORK=off GOOS="$OS" GOARCH="$ARCH" CGO_ENABLED=0 \
  go build -buildvcs=false -trimpath $tags -ldflags "$flags" -o "$out" .

[ -n "$syso" ] && rm -f "$syso"

echo "=============================="
ls -lh "$out"
file "$out"
echo "完成: $SCRIPT_DIR/../$out"
