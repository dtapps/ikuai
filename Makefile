# 设置默认目标
.DEFAULT_GOAL := setup

# 一键设置项目（默认执行）
setup: mod pnpm_update
	@echo "🎉 Project setup completed!"

version:
	go version

fix:
	go fix ./...

download:
	go get -u ./...

tidy:
	go mod tidy

vendor:
	go mod vendor

mod: 
	go version
	go get -u ./...
	go mod tidy
	go fix ./...

pnpm_update:
	cd cmd/$(BINARY_NAME_FRONTEND) && \
	pnpm update --latest

ent_new:
	ent new SmartDnsDailyStats SmartDnsStatsTotal --target ./internal/ent/schema

# 二进制文件名
BINARY_NAME=ikuai
BINARY_NAME_FRONTEND=frontend
BINARY_NAME_BACKEND=backend

# 编译输出目录
BUILD_DIR=bin

# 环境参数
ENV_DEBUG=true
ENV_ENABLE_LOG=true
ENV_SERVER_ADDR=0.0.0.0:9998
ENV_TASK_RUN_IMMEDIATELY=false
ENV_ESA_IDENTITY=xxx
ENV_ESA_SCENE_ID=xxx

# 启动前端服务（css 热更新）
dev_frontend:
	cd cmd/$(BINARY_NAME_FRONTEND) && \
	pnpm dev

# 启动后端服务
dev_backend:
	export DEBUG=$(ENV_DEBUG) && \
	export ENABLE_LOG=$(ENV_ENABLE_LOG) && \
	export SERVER_ADDR=$(ENV_SERVER_ADDR) && \
	export TASK_RUN_IMMEDIATELY=$(ENV_TASK_RUN_IMMEDIATELY) && \
	export ESA_IDENTITY=$(ENV_ESA_IDENTITY) && \
	export ESA_SCENE_ID=$(ENV_ESA_SCENE_ID) && \
	go run cmd/$(BINARY_NAME_BACKEND)/main.go

# 已应用的优化：
# CGO_ENABLED=0 - 禁用CGO，实现完全静态链接
# -ldflags="-s -w" - 移除符号表和调试信息
# -gcflags="-m" - 启用内联优化分析

# 版本信息（支持外部传入）
VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILDTIME ?= $(shell date -u '+%Y-%m-%d %H:%M:%S UTC')

# 路径
PKG_PATH = ikuai/internal/global

# ldflags 模板（注意：单引号在 Make 中需转义或使用双引号包裹）
LDFLAGS = -s -w \
	-X '$(PKG_PATH).Version=$(VERSION)' \
	-X '$(PKG_PATH).GitCommit=$(COMMIT)' \
	-X '$(PKG_PATH).BuildTime=$(BUILDTIME)'

# 构建所有平台
build-all: clean build-linux-amd64 build-linux-arm64 build-windows-amd64 build-windows-arm64 build-darwin-amd64 build-darwin-arm64

clean:
	@echo "清理..."
	@rm -f $(BUILD_DIR)/$(BINARY_NAME_BACKEND)-*

build-frontend:
	@echo "编译 $(BINARY_NAME_FRONTEND) 为 静态文件... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm build

build-linux-amd64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 linux/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64 .

build-linux-arm64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 linux/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64 .

build-windows-amd64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 windows/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe .

build-windows-arm64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 windows/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe .

build-darwin-amd64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 darwin/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64 .

build-darwin-arm64:
	@echo "编译 $(BINARY_NAME_BACKEND) 为 darwin/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64 .
