.PHONY: all frontend build build-windows-arm64 build-linux build-linux-arm64 build-darwin build-darwin-arm64 clean release help

VERSION := $(shell cat version 2>/dev/null || echo 0.0.0)

## 构建前端（容器内 node，产物落入 ui/assets）
frontend:
	docker run --rm --user "$(shell id -u):$(shell id -g)" \
	  -v "$(CURDIR)/frontend:/app" -w /app \
	  -e npm_config_cache=/tmp/.npm \
	  node:22-alpine sh -c "npm install && npm run build"

## 交叉编译 Windows amd64（默认）
build:
	bash scripts/build_docker.sh windows amd64

## 交叉编译 Windows arm64
build-windows-arm64:
	bash scripts/build_docker.sh windows arm64

## 本地 Linux amd64
build-linux:
	bash scripts/build_docker.sh linux amd64

## 交叉编译 Linux arm64
build-linux-arm64:
	bash scripts/build_docker.sh linux arm64

## 交叉编译 macOS amd64
build-darwin:
	bash scripts/build_docker.sh darwin amd64

## 交叉编译 macOS arm64
build-darwin-arm64:
	bash scripts/build_docker.sh darwin arm64

## 清理构建产物
clean:
	rm -f remlink-client remlink-client.exe *.syso
	rm -rf build

## 一键发布（构建各平台产物 + GitHub Release + Gitee 同步）
release:
	bash scripts/local-release.sh $(ARGS)

## 查看帮助
help:
	@echo "RemLink 客户端构建命令（容器编译，不依赖本地 go/node/wails3）:"
	@echo ""
	@echo "  make build               Windows amd64 发布包（默认）"
	@echo "  make build-windows-arm64 Windows arm64 发布包"
	@echo "  make build-linux         Linux amd64"
	@echo "  make build-linux-arm64   Linux arm64"
	@echo "  make build-darwin        macOS amd64"
	@echo "  make build-darwin-arm64  macOS arm64"
	@echo "  make frontend            仅构建前端"
	@echo "  make clean               清理构建产物"
	@echo "  make release             一键发布（TARGETS 可指定平台）"
	@echo "  make help                显示帮助"
	@echo ""
	@echo "当前版本: $(VERSION)"

all: build
