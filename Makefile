# 设置默认目标
.DEFAULT_GOAL := setup

# 加载 .env 文件（如果存在）
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# 一键设置项目（默认执行）
setup: deps pnpm_update
	@echo "🎉 Project setup completed!"

deps: 
	@echo "[Depend] 更新依赖..."
	go version
	go get -u ./...
	go mod tidy
	go mod vendor

pnpm_update:
	@echo "[Depend] 更新前端依赖..."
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

# 环境参数（可从 .env 文件覆盖）
ENV_DEBUG ?= true
ENV_ENABLE_LOG ?= true
ENV_SERVER_ADDR ?= 0.0.0.0:9998
ENV_TASK_RUN_IMMEDIATELY ?= false
# ESA_IDENTITY 和 ESA_SCENE_ID 从 .env 文件读取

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

# 版本信息（支持外部传入）
VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILDTIME ?= $(shell date -u '+%Y-%m-%d %H:%M:%S UTC')

# 路径
PKG_PATH = ikuai/internal/global

# ldflags 模板（注意：单引号在 Make 中需转义或使用双引号包裹）
# -ldflags="-s -w" - 移除符号表和调试信息
# -gcflags="-m" - 启用内联优化分析
LDFLAGS = -s -w \
	-X '$(PKG_PATH).Version=$(VERSION)' \
	-X '$(PKG_PATH).GitCommit=$(COMMIT)' \
	-X '$(PKG_PATH).BuildTime=$(BUILDTIME)'

# 禁用CGO，实现完全静态链接
CGO_ENABLED=1

# 构建所有平台
build-all: clean \
	build-linux-amd64 \
	build-linux-arm64 \
	build-linux-arm-v7 \
	build-linux-riscv64 \
	build-windows-amd64 \
	build-windows-arm64 \
	build-darwin-amd64 \
	build-darwin-arm64

clean:
	@echo "[Clean] 清理构建目录..."
	@rm -rf $(BUILD_DIR)
	@mkdir -p $(BUILD_DIR)

build-frontend:
	@echo "[构建] 前端静态文件..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm build

build-linux-amd64:
	@echo "[构建] Linux AMD64 (通用服务器/PC x86_64)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64 .

build-linux-arm64:
	@echo "[构建] Linux ARM64 (树莓派4/5, AWS Graviton, 苹果M系Linux虚拟机)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64 .

build-linux-arm-v7:
	@echo "[构建] Linux ARM v7 (32位, 旧款树莓派, 大部分NAS, 嵌入式盒子)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm-v7 .

build-linux-riscv64:
	@echo "[构建] Linux RISC-V 64位 (新兴开源指令集架构)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=riscv64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-riscv64 .

build-windows-amd64:
	@echo "[构建] Windows AMD64 (主流 Windows PC/服务器)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe .

build-windows-arm64:
	@echo "[构建] Windows ARM64 (Surface Pro X, 骁龙笔记本等)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe .

build-darwin-amd64:
	@echo "[构建] macOS Intel (旧款 Macbook/iMac)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64 .

build-darwin-arm64:
	@echo "[构建] macOS Apple Silicon (M1/M2/M3 芯片)"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=$(CGO_ENABLED) go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64 .

# 定义 Lint 过程中需要激活的 Go Build Tags
LINT_TAGS = goolm,stdjson

check:
	@echo "[Check] 自动语法转换与格式化..."
	go fix ./...
	go fmt ./...
	@echo "[Check] 运行 golangci-lint 深度扫描 (Tags: $(LINT_TAGS))..."
	@echo "  -> Linux 平台 (amd64)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Linux 平台 (arm64)"
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> macOS 平台 (amd64)"
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> macOS 平台 (arm64)"
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Windows 平台 (amd64)"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Windows 平台 (arm64)"
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 golangci-lint fmt
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

# 显示帮助信息
sync-help:
	@./scripts/sync-repo.sh help

# 推送到备用仓库 (GitHub)
sync-backup-push:
	@./scripts/sync-repo.sh backup-push

# 从备用仓库拉取代码
sync-backup-pull:
	@./scripts/sync-repo.sh backup-pull

# 推送到两个仓库（主仓库 + 备用仓库
sync-push:
	@./scripts/sync-repo.sh sync-push

# 从备用仓库拉取并推送到主仓库（用于同步 Dependabot 合并的更新）
sync-pull:
	@./scripts/sync-repo.sh sync-pull

# 显示远程仓库状态
sync-status:
	@./scripts/sync-repo.sh status