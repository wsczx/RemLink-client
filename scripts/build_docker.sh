#!/bin/bash
# 容器内编译客户端，不依赖本地 go/node/wails3
# 用法：bash scripts/build_docker.sh <os> <arch>
set -e

OS="${1:-windows}"
ARCH="${2:-amd64}"
case "$OS" in windows|linux|darwin|macos) ;; *) echo "不支持的系统: $OS"; exit 1;; esac
case "$ARCH" in amd64|arm64|universal) ;; *) echo "不支持的架构: $ARCH"; exit 1;; esac

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR/.."

IMAGE="remlink-client-builder"
echo "构建编译镜像 $IMAGE ..."
docker build -q -f docker/Dockerfile.builder -t "$IMAGE" .

echo "容器内编译 $OS/$ARCH ..."
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD:/app" -w /app \
  -e HOME=/tmp \
  "$IMAGE" \
  bash -c "cd frontend && npm install && npm run build && cd .. && bash scripts/build.sh $OS $ARCH"
