#!/bin/bash
# 交叉编译客户端：scripts/build.sh <os> <arch>
# os: windows | linux | macos(darwin)，arch: amd64 | arm64 | universal(仅 macOS)
# 最终产物统一输出到 artifact-dist，中间文件在 build
set -e

OS="${1:-windows}"
ARCH="${2:-amd64}"
case "$OS" in windows|linux|darwin|macos) ;; *) echo "不支持的系统: $OS"; exit 1;; esac
case "$ARCH" in amd64|arm64|universal) ;; *) echo "不支持的架构: $ARCH"; exit 1;; esac
if [ "$ARCH" = "universal" ] && [ "$OS" != "darwin" ] && [ "$OS" != "macos" ]; then
    echo "universal 仅支持 macOS"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR/.."

mkdir -p artifact-dist build

ver=$(cat version 2>/dev/null || echo "0.0.0")
verFlag="-X remlink-client/base.appVer=$ver"
commitId=$(git rev-parse HEAD 2>/dev/null || echo "unknown")
buildDate=$(date -Iseconds)

echo "=============================="
echo "  系统:   $OS/$ARCH"
echo "  版本:   $ver"
echo "  Commit: $(printf '%s' "$commitId" | cut -c1-8)"
echo "  日期:   $buildDate"
echo "=============================="

echo "生成图标 ..."
GOWORK=off go run scripts/genicon.go

flags="-H=windowsgui -w -s $verFlag"
tags="-tags production"
if [ "$OS" != "windows" ]; then
    flags="-w -s $verFlag"
    tags="-tags production,purego"
fi
goOS="$OS"
[ "$OS" = "macos" ] && goOS="darwin"

syso=""
trap '[ -n "$syso" ] && rm -f "$syso"' EXIT

if [ "$OS" = "windows" ]; then
    # Windows 资源（图标 + manifest + 版本信息）生成 .syso 并嵌入 exe
    if ! command -v wails3 &>/dev/null; then
        export PATH="$(go env GOPATH)/bin:$PATH"
    fi
    if ! command -v wails3 &>/dev/null; then
        echo "未找到 wails3，请先安装："
        echo "  go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"
        exit 1
    fi

    echo "生成版本信息 build/info.json ..."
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

    out="artifact-dist/remlink-client-windows-${ARCH}.exe"
    echo "交叉编译 $goOS/$ARCH ..."
    GOWORK=off GOOS="$goOS" GOARCH="$ARCH" CGO_ENABLED=0 \
      go build -buildvcs=false -trimpath $tags -ldflags "$flags" -o "$out" .
    # upx 不支持 win64/arm64
    if [ "$ARCH" = "amd64" ]; then
        echo "压缩 $out ..."
        upx --best "$out"
    fi
    rm -f "$syso"
    syso=""
fi

if [ "$OS" = "darwin" ] || [ "$OS" = "macos" ]; then
    if [ "$ARCH" = "universal" ]; then
        bundle="artifact-dist/RemLink.app"
    else
        bundle="artifact-dist/RemLink-${ARCH}.app"
    fi
    echo "生成 macOS 应用包 $bundle ..."
    rm -rf "$bundle"
    mkdir -p "$bundle/Contents/MacOS" "$bundle/Contents/Resources"
    rm -rf build/macos-amd64 build/macos-arm64
    mkdir -p build/macos-amd64 build/macos-arm64

    for a in amd64 arm64; do
        if [ "$ARCH" = "universal" ] || [ "$ARCH" = "$a" ]; then
            echo "编译权限助手 $a ..."
            GOWORK=off GOOS=darwin GOARCH="$a" CGO_ENABLED=0 \
              go build -buildvcs=false -trimpath -ldflags "-w -s" \
              -o "build/macos-$a/remlink-helper" ./cmd
            echo "编译主程序 $a ..."
            GOWORK=off GOOS=darwin GOARCH="$a" CGO_ENABLED=0 \
              go build -buildvcs=false -trimpath $tags -ldflags "$flags" \
              -o "build/macos-$a/RemLink" .
        fi
    done

    if [ "$ARCH" = "universal" ]; then
        echo "合并 universal 二进制 ..."
        GOWORK=off go run scripts/macos_universal.go -out "$bundle/Contents/MacOS/RemLink" \
          build/macos-amd64/RemLink build/macos-arm64/RemLink
        GOWORK=off go run scripts/macos_universal.go -out "$bundle/Contents/Resources/remlink-helper" \
          build/macos-amd64/remlink-helper build/macos-arm64/remlink-helper
    else
        cp "build/macos-$ARCH/RemLink" "$bundle/Contents/MacOS/RemLink"
        cp "build/macos-$ARCH/remlink-helper" "$bundle/Contents/Resources/remlink-helper"
    fi
    chmod 755 "$bundle/Contents/MacOS/RemLink" "$bundle/Contents/Resources/remlink-helper"
    cp build/icon.icns "$bundle/Contents/Resources/icon.icns"
    cat > "$bundle/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key>
    <string>RemLink</string>
    <key>CFBundleDisplayName</key>
    <string>RemLink</string>
    <key>CFBundleIdentifier</key>
    <string>com.remlink.client</string>
    <key>CFBundleExecutable</key>
    <string>RemLink</string>
    <key>CFBundleIconFile</key>
    <string>icon</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>$ver</string>
    <key>CFBundleVersion</key>
    <string>$ver</string>
    <key>LSMinimumSystemVersion</key>
    <string>11.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
    <key>NSPrincipalClass</key>
    <string>NSApplication</string>
</dict>
</plist>
PLIST
    out="artifact-dist/remlink-client-${OS}-${ARCH}.app.zip"
    echo "生成 macOS 分发包 $out ..."
    rm -f "$out"
    (cd artifact-dist && zip -qr "$(basename "$out")" "$(basename "$bundle")")
    rm -rf "$bundle"
fi

if [ "$OS" = "linux" ]; then
    mkdir -p "build/linux-$ARCH"
    echo "交叉编译 $goOS/$ARCH ..."
    GOWORK=off GOOS="$goOS" GOARCH="$ARCH" CGO_ENABLED=0 \
      go build -buildvcs=false -trimpath $tags -ldflags "$flags" -o "build/linux-$ARCH/remlink-client" .
    echo "编译权限助手 $ARCH ..."
    GOWORK=off GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 \
      go build -buildvcs=false -trimpath -ldflags "-w -s" \
      -o "build/linux-$ARCH/remlink-helper" ./cmd
    cp scripts/install_linux.sh build/linux-$ARCH/install.sh
    cp scripts/remlink-client.desktop build/linux-$ARCH/remlink-client.desktop
    cp build/icon.png build/linux-$ARCH/icon.png
    chmod 755 "build/linux-$ARCH/remlink-client" "build/linux-$ARCH/remlink-helper" "build/linux-$ARCH/install.sh"
    out="artifact-dist/remlink-client-linux-${ARCH}.tar.gz"
    echo "生成 Linux 分发包 $out ..."
    tar -C "build/linux-$ARCH" -czf "$out" remlink-client remlink-helper install.sh remlink-client.desktop icon.png
fi

echo "=============================="
if [ "$OS" = "linux" ]; then
    ls -lh "build/linux-$ARCH/remlink-client" "build/linux-$ARCH/remlink-helper" "$out"
    file "build/linux-$ARCH/remlink-client" "build/linux-$ARCH/remlink-helper" "$out"
else
    ls -lh "$out"
    file "$out"
fi
echo "完成: $SCRIPT_DIR/../$out"
