VERSION := $(shell cat version 2>/dev/null || echo 0.0.0)

OS_TARGETS := build-windows build-linux
ANDROID_TARGETS := build-android build-android-release
BUILD_TARGETS := \
  build-windows-amd64 build-windows-arm64 \
  build-linux-amd64 build-linux-arm64 \
  build-macos build-macos-amd64 build-macos-arm64

.PHONY: all frontend build clean release android-image help $(OS_TARGETS) $(BUILD_TARGETS) $(ANDROID_TARGETS)

## 构建前端（容器内 node，产物落入 ui/assets）
frontend:
	docker run --rm --user "$(shell id -u):$(shell id -g)" \
	  -v "$(CURDIR):/app" -w /app/frontend \
	  -e npm_config_cache=/tmp/.npm \
	  node:22-alpine sh -c "npm install && npm run build"

## 编译所有平台的所有二进制
build: build-windows build-linux build-macos

build-windows: build-windows-amd64 build-windows-arm64
build-windows-amd64: TARGET := windows amd64
build-windows-arm64: TARGET := windows arm64
build-linux: build-linux-amd64 build-linux-arm64
build-linux-amd64:   TARGET := linux amd64
build-linux-arm64:   TARGET := linux arm64
build-macos:         TARGET := macos universal
build-macos-amd64:   TARGET := macos amd64
build-macos-arm64:   TARGET := macos arm64

$(BUILD_TARGETS):
	bash scripts/build_docker.sh $(TARGET)

## Android 构建的共享容器参数
ANDROID_DOCKER := docker run --rm --user "$(shell id -u):$(shell id -g)" \
  -v "$(CURDIR):/app" -w /app \
  -e ANDROID_HOME=/opt/android-sdk \
  -e ANDROID_NDK_HOME=/opt/android-sdk/ndk/29.0.14206865 \
  -e GRADLE_USER_HOME=/tmp/.gradle \
  -e HOME=/tmp/.home -e ANDROID_USER_HOME=/tmp/.android \
  -e HOST_UID="$(shell id -u)" -e HOST_GID="$(shell id -g)" \
  -e ANDROID_KEYSTORE_FILE=/app/signing/remlink-build.keystore \
  -e ANDROID_KEYSTORE_PASSWORD=remlink2026 \
  -e ANDROID_KEY_ALIAS=remlink \
  -e ANDROID_KEY_PASSWORD=remlink2026

## 缺镜像时在宿主侧自动构建 Android 编译镜像（脚本在容器内执行，不能自带 docker 检查）
android-image:
	@if ! docker image inspect remlink-android-builder:latest >/dev/null 2>&1; then \
	  echo "构建 Android 编译镜像 remlink-android-builder（首次约 20 分钟，SDK/NDK 约 6GB）..."; \
	  docker build -f docker/Dockerfile.android -t remlink-android-builder:latest .; \
	fi

## 构建 Android arm64 真机测试 APK（缺镜像自动构建）
build-android: android-image
	$(ANDROID_DOCKER) remlink-android-builder:latest bash scripts/build_android.sh

## 构建 Android arm64 发布 APK（无 debug tag，同一固定签名）
build-android-release: android-image
	$(ANDROID_DOCKER) -e BUILD_TYPE=release remlink-android-builder:latest bash scripts/build_android.sh

.NOTPARALLEL:

## 清理构建产物
clean:
	rm -f *.syso
	rm -rf build artifact-dist

## 一键发布（构建各平台产物 + GitHub Release + Gitee 同步）
release:
	bash scripts/local-release.sh $(ARGS)

## 查看帮助
help:
	@echo "RemLink 客户端构建命令（容器编译，不依赖本地 go/node/wails3）:"
	@echo "所有构建产物统一输出到 artifact-dist/，中间文件在 build/"
	@echo ""
	@echo "  make build               编译所有平台的所有二进制"
	@echo "  make build-windows       Windows amd64 + arm64"
	@echo "  make build-windows-amd64 Windows amd64 发布包"
	@echo "  make build-windows-arm64 Windows arm64 发布包"
	@echo "  make build-linux         Linux amd64 + arm64（含 root 助手与 tar.gz 分发包）"
	@echo "  make build-linux-amd64   Linux amd64（含 root 助手与 tar.gz 分发包）"
	@echo "  make build-linux-arm64   Linux arm64（含 root 助手与 tar.gz 分发包）"
	@echo "  make build-macos         macOS 通用包（Intel + Apple Silicon，一次编译）"
	@echo "  make build-macos-amd64   macOS Intel 芯片（amd64）"
	@echo "  make build-macos-arm64   macOS Apple Silicon 芯片（arm64）"
	@echo "  make build-android       Android arm64 真机测试 APK（debug）"
	@echo "  make build-android-release Android arm64 发布 APK（release）"
	@echo "  make frontend            仅构建前端"
	@echo "  make clean               清理构建产物"
	@echo "  make release             一键发布（TARGETS 可指定平台）"
	@echo "  make help                显示帮助"
	@echo ""
	@echo "当前版本: $(VERSION)"

all: build
