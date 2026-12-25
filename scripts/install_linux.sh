#!/bin/sh
# 安装 RemLink 客户端到用户目录（默认 ~/.local），或 PREFIX=/usr 系统级安装
set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-$HOME/.local}"
if [ "$PREFIX" = "/usr" ]; then
    BIN="/usr/bin"
    APP="/usr/lib/remlink"
    SHARE="/usr/share"
else
    BIN="$PREFIX/bin"
    APP="$PREFIX/opt/remlink"
    SHARE="$PREFIX/share"
fi

mkdir -p "$BIN" "$APP" "$SHARE/applications" "$SHARE/icons/hicolor/256x256/apps"
install -m 755 "$DIR/remlink-client" "$APP/remlink-client"
install -m 755 "$DIR/remlink-helper" "$APP/remlink-helper"
ln -sf "$APP/remlink-client" "$BIN/remlink-client"
sed "s|@EXEC@|$APP/remlink-client|" "$DIR/remlink-client.desktop" > "$SHARE/applications/remlink-client.desktop"
install -m 644 "$DIR/icon.png" "$SHARE/icons/hicolor/256x256/apps/remlink-client.png"
update-desktop-database "$SHARE/applications" 2>/dev/null || true

echo "已安装 RemLink 客户端到 $APP"
echo "启动命令：$BIN/remlink-client"
echo "首次连接时会请求管理员权限安装一次性 root 助手，应用本体始终以普通用户权限运行。"
