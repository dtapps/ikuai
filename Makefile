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

# 更新 Go 依赖
deps: 
	@echo "[Depend] 更新 Go 依赖..."
	go version
	go get -u ./...
	go mod tidy
	go mod vendor

# 更新 pnpm 依赖
update-pnpm:
	@echo "[Depend] 更新 pnpm 依赖..."
	cd cmd/$(BINARY_NAME_FRONTEND) && \
	pnpm update --latest

ent_new:
	ent new SmartDnsDailyStats SmartDnsStatsTotal --target ./internal/ent/schema

# 安装 sqlc 工具和插件
sqlc_install:
	@echo "[sqlc] 安装工具和插件..."
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc-gen-json@latest

# sqlc 生成代码（SQLite）
sqlc_generate:
	@echo "[sqlc] 生成 SQLite 代码..."
	cd internal/sqlc && sqlc generate -f sqlc.sqlite.yaml
	cd internal/sqlc_log && sqlc generate -f sqlc.sqlite.yaml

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
	export LOG_DB_ENABLE=true && \
	export TASK_RUN_IMMEDIATELY=$(ENV_TASK_RUN_IMMEDIATELY) && \
	export ESA_IDENTITY=$(ENV_ESA_IDENTITY) && \
	export ESA_SCENE_ID=$(ENV_ESA_SCENE_ID) && \
	go run cmd/$(BINARY_NAME_BACKEND)/main.go

#####################
## 检查相关
#####################

# 统一定义构建命令
# CGO_ENABLED=0: 禁用 CGO，实现完全静态链接
# CGO_ENABLED=1: 启用 CGO，实现动态链接
LINT_CMD = CGO_ENABLED=0

# 定义 Lint 过程中需要激活的 Go Build Tags
LINT_TAGS = goolm,stdjson

check-backend:
	@echo "[Check]检查后端代码语法转换与格式化..."
	@echo "  -> 自动语法转换..."
	# go fix 会沿依赖链进入 vendor 目录，vendor 中 golang.org/x/net/publicsuffix
	# 缺少 go:embed 生成的 data/ 目录，导致报错但并不影响项目代码，此处忽略 vendor 相关错误
	find . -type f -name "*.go" ! -path "./vendor/*" ! -path "./internal/ent/*" ! -path "./internal/ent_log/*" -exec dirname {} \; | sort -u | xargs -I {} go fix {} || true
	@echo "  -> 格式化..."
	find . -type f -name "*.go" ! -path "./vendor/*" ! -path "./internal/ent/*" ! -path "./internal/ent_log/*" -exec gofmt -w {} +
	@echo "[Check] 运行 golangci-lint 深度扫描 (Tags: $(LINT_TAGS))..."
	@echo "  -> Linux 平台 (amd64)"
	$(LINT_CMD) GOOS=linux GOARCH=amd64 golangci-lint fmt
	$(LINT_CMD) GOOS=linux GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=linux GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Linux 平台 (arm64)"
	$(LINT_CMD) GOOS=linux GOARCH=arm64 golangci-lint fmt
	$(LINT_CMD) GOOS=linux GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=linux GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> macOS 平台 (amd64)"
	$(LINT_CMD) GOOS=darwin GOARCH=amd64 golangci-lint fmt
	$(LINT_CMD) GOOS=darwin GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=darwin GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> macOS 平台 (arm64)"
	$(LINT_CMD) GOOS=darwin GOARCH=arm64 golangci-lint fmt
	$(LINT_CMD) GOOS=darwin GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=darwin GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Windows 平台 (amd64)"
	$(LINT_CMD) GOOS=windows GOARCH=amd64 golangci-lint fmt
	$(LINT_CMD) GOOS=windows GOARCH=amd64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=windows GOARCH=amd64 golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "  -> Windows 平台 (arm64)"
	$(LINT_CMD) GOOS=windows GOARCH=arm64 golangci-lint fmt
	$(LINT_CMD) GOOS=windows GOARCH=arm64 golangci-lint run --build-tags $(LINT_TAGS)
	$(LINT_CMD) GOOS=windows GOARCH=arm64 golangci-lint run --fix --build-tags $(LINT_TAGS)

check-frontend:
	@echo "[Check] 检查前端依赖..."
	@echo "  -> 检查安全漏洞 (audit)"
	-cd cmd/$(BINARY_NAME_FRONTEND) && pnpm audit || echo "  ⚠️  audit 检查失败，可能镜像源不支持"
	@echo "  -> 检查过时依赖 (outdated)"
	-cd cmd/$(BINARY_NAME_FRONTEND) && pnpm outdated || true

check-all: check-backend check-frontend

#####################
## 构建相关
#####################

# 功能开关（设置为 1 开启，0 关闭）
ENABLE_UPX ?= 1
ENABLE_ARCHIVE ?= 1

# 检测是否存在 upx 压缩工具
UPX = $(shell command -v upx 2> /dev/null)
# 检测是否存在 tar 和 zip
TAR = $(shell command -v tar 2> /dev/null)
ZIP = $(shell command -v zip 2> /dev/null)

# 定义压缩逻辑：参数 $(1) 为文件路径
define compress_file
	@if [ "$(ENABLE_UPX)" = "1" ] && [ "$(UPX)" ]; then \
		FILE_SIZE=$$(stat -c%s "$(1)" 2>/dev/null || stat -f%z "$(1)"); \
		ORIG_SIZE_H=$$(du -h "$(1)" | cut -f1); \
		\
		if [ $$FILE_SIZE -lt 10485760 ]; then \
			LEVEL="--best"; \
			DESC="小文件-极限压缩"; \
		elif [ $$FILE_SIZE -lt 52428800 ]; then \
			LEVEL="-6"; \
			DESC="中等文件-平衡模式"; \
		else \
			LEVEL="-1"; \
			DESC="大文件-极速模式"; \
		fi; \
		\
		echo "  📦 正在以 [$$DESC ($$LEVEL)] 压缩..."; \
		ERR_MSG=$$($(UPX) $$LEVEL "$(1)" 2>&1); \
		\
		if [ $$? -eq 0 ]; then \
			NEW_SIZE_H=$$(du -h "$(1)" | cut -f1); \
			echo "  ⚡ UPX 压缩完成: $(1) [ $${ORIG_SIZE_H} -> $${NEW_SIZE_H} ]"; \
		else \
			echo "  ⚠️  UPX 压缩跳过: $(1) ($$ERR_MSG)"; \
		fi \
	elif [ "$(ENABLE_UPX)" = "1" ] && [ ! "$(UPX)" ]; then \
		echo "  ⏭️  UPX 未安装，跳过压缩"; \
	elif [ "$(ENABLE_UPX)" = "0" ]; then \
		echo "  ⏭️  UPX 已禁用"; \
	fi
endef

# 定义打包压缩逻辑：参数 $(1) 为源文件路径, $(2) 为目标平台 (如 linux-amd64)
# Linux/macOS 使用 tar.gz, Windows 使用 zip
define archive_binary
	@if [ "$(ENABLE_ARCHIVE)" = "1" ]; then \
		SOURCE_FILE=$(1); \
		PLATFORM=$(2); \
		ARCHIVE_NAME="$(BUILD_DIR)/$(BINARY_NAME)-$${PLATFORM}"; \
		\
		if echo "$${PLATFORM}" | grep -q "windows"; then \
			if [ "$(ZIP)" ]; then \
				ARCHIVE_NAME="$${ARCHIVE_NAME}.zip"; \
				echo "  📦 正在打包 Windows 压缩包: $${ARCHIVE_NAME}..."; \
				cd $(BUILD_DIR) && zip -q "$$(basename $${ARCHIVE_NAME})" "$$(basename $${SOURCE_FILE})"; \
				cd ..; \
				ARCHIVE_SIZE=$$(du -h "$${ARCHIVE_NAME}" | cut -f1); \
				BIN_SIZE=$$(du -h "$${SOURCE_FILE}" | cut -f1); \
				echo "  ✓ 打包完成: $${ARCHIVE_NAME} [ 二进制: $${BIN_SIZE} -> 压缩包: $${ARCHIVE_SIZE} ]"; \
			else \
				echo "  ⚠️  zip 未安装，无法打包 Windows 压缩包"; \
			fi \
		else \
			if [ "$(TAR)" ]; then \
				ARCHIVE_NAME="$${ARCHIVE_NAME}.tar.gz"; \
				echo "  📦 正在打包 Unix 压缩包: $${ARCHIVE_NAME}..."; \
				tar -czf "$${ARCHIVE_NAME}" -C $(BUILD_DIR) "$$(basename $${SOURCE_FILE})"; \
				ARCHIVE_SIZE=$$(du -h "$${ARCHIVE_NAME}" | cut -f1); \
				BIN_SIZE=$$(du -h "$${SOURCE_FILE}" | cut -f1); \
				echo "  ✓ 打包完成: $${ARCHIVE_NAME} [ 二进制: $${BIN_SIZE} -> 压缩包: $${ARCHIVE_SIZE} ]"; \
			else \
				echo "  ⚠️  tar 未安装，无法打包 Unix 压缩包"; \
			fi \
		fi; \
	elif [ "$(ENABLE_ARCHIVE)" = "0" ]; then \
		echo "  ⏭️  压缩包已禁用"; \
	fi
endef

# 定义清理二进制文件逻辑：如果存在对应压缩包则删除二进制
# 参数 $(1) 为二进制文件路径, $(2) 为目标平台 (如 linux-amd64)
define clean_binary
	@SOURCE_FILE=$(1); \
	PLATFORM=$(2); \
	if echo "$${PLATFORM}" | grep -q "windows"; then \
		ARCHIVE_NAME="$(BUILD_DIR)/$(BINARY_NAME)-$${PLATFORM}.zip"; \
	else \
		ARCHIVE_NAME="$(BUILD_DIR)/$(BINARY_NAME)-$${PLATFORM}.tar.gz"; \
	fi; \
	if [ -f "$${ARCHIVE_NAME}" ] && [ -f "$${SOURCE_FILE}" ]; then \
		rm -f "$${SOURCE_FILE}"; \
		echo "  🗑️  已清理二进制: $${SOURCE_FILE} (存在 $${ARCHIVE_NAME})"; \
	else \
		echo "  ⏭️  未找到压缩包或二进制，跳过: $${SOURCE_FILE}"; \
	fi
endef

# 版本信息（支持外部传入）
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILDTIME ?= $(shell date -u '+%Y-%m-%d %H:%M:%S UTC')

# 路径
PKG_PATH = ikuai/internal/global

# ldflags 模板
# -s -w: 移除符号表和调试信息，减小体积
# -buildid=: 移除构建指纹
LDFLAGS = -s -w \
	-X '$(PKG_PATH).Version=$(VERSION)' \
	-X '$(PKG_PATH).GitCommit=$(COMMIT)' \
	-X '$(PKG_PATH).BuildTime=$(BUILDTIME)'

# 统一定义构建命令
# CGO_ENABLED=0: 禁用 CGO，实现完全静态链接
# CGO_ENABLED=1: 启用 CGO，实现动态链接
# -trimpath: 移除本地路径，保护隐私
BUILD_CMD = CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)"

# 构建所有平台
build-all: clean \
	build-linux-amd64 \
	build-linux-arm64 \
	build-windows-amd64 \
	build-windows-arm64 \
	build-darwin-amd64 \
	build-darwin-arm64

clean:
	@echo "[Clean] 清理构建目录..."
	@rm -rf $(BUILD_DIR)
	@mkdir -p $(BUILD_DIR)

build-frontend:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] 前端静态文件..."
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm build

build-linux-amd64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] Linux AMD64 (通用服务器/PC x86_64)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=amd64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64 .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64,linux-amd64)

build-linux-arm64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] Linux ARM64 (树莓派4/5, AWS Graviton, 苹果M系Linux虚拟机)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=arm64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64 .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64,linux-arm64)

build-windows-amd64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] Windows AMD64 (主流 Windows PC/服务器)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=amd64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe,windows-amd64)

build-windows-arm64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] Windows ARM64 (Surface Pro X, 骁龙笔记本等)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=arm64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe,windows-arm64)

build-darwin-amd64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] macOS Intel (旧款 Macbook/iMac)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=amd64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64 .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64,darwin-amd64)

build-darwin-arm64:
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] macOS Apple Silicon (M1/M2/M3 芯片)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=arm64 $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64 .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64,darwin-arm64)

# 清理所有已压缩的二进制文件（上传前执行）
.PHONY: clean-binaries
clean-binaries:
	@echo "[清理] 删除已压缩的二进制文件..."
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64,linux-amd64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64,linux-arm64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe,windows-amd64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe,windows-arm64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64,darwin-amd64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64,darwin-arm64)
	@echo "✓ 清理完成"

#####################
## 同步相关
#####################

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