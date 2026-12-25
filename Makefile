VERSION := $(shell cat version 2>/dev/null || echo 0.0.0)

OS_TARGETS := build-windows build-linux
BUILD_TARGETS := \
  build-windows-amd64 build-windows-arm64 \
  build-linux-amd64 build-linux-arm64 \
  build-macos build-macos-amd64 build-macos-arm64

.PHONY: all frontend build clean release help $(OS_TARGETS) $(BUILD_TARGETS)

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
	@echo "  make frontend            仅构建前端"
	@echo "  make clean               清理构建产物"
	@echo "  make release             一键发布（TARGETS 可指定平台）"
	@echo "  make help                显示帮助"
	@echo ""
	@echo "当前版本: $(VERSION)"

all: build
