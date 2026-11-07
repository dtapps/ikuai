# 设置默认目标
.DEFAULT_GOAL := setup

# 加载 .env 文件（如果存在）
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# 一键设置项目（默认执行）
setup: deps
	@echo "🎉 Project setup completed!"

# 安装依赖
deps: 
	@echo "[Deps] 安装 Go 模块依赖..."
	go mod tidy
	go mod download
	@echo "[Deps] 安装前端依赖..."
	pnpm --dir cmd/$(BINARY_NAME_FRONTEND) install --frozen-lockfile --prefer-offline
	@echo "[Deps] 完成。"

# 更新依赖
update-deps:
	@echo "[Deps] 更新 Go 模块依赖..."
	go get -u ./...
	go mod tidy
	@echo "[Deps] 更新前端依赖..."
	pnpm --dir cmd/$(BINARY_NAME_FRONTEND) self-update
# 	pnpm --dir cmd/$(BINARY_NAME_FRONTEND) update
	pnpm --dir cmd/$(BINARY_NAME_FRONTEND) update --latest
	@echo "[Deps] 完成。"

ent:
	ent new SmartDnsDailyStats SmartDnsStatsTotal --target ./internal/ent/schema

# 二进制文件名
BINARY_NAME=ikuai
BINARY_NAME_FRONTEND=frontend
BINARY_NAME_BACKEND=backend

# 编译输出目录
BUILD_DIR=bin


#####################
## 开发相关
#####################

# 环境参数（可从 .env 文件覆盖）
ENV_DEBUG ?= true
ENV_ENABLE_LOG ?= true
ENV_SERVER_ADDR ?= 0.0.0.0:9998

# 启动前端服务（css 热更新）
dev-frontend:
	cd cmd/$(BINARY_NAME_FRONTEND) && pnpm dev

# 启动后端服务
dev-backend:
	export DEBUG=$(ENV_DEBUG) && \
	export ENABLE_LOG=$(ENV_ENABLE_LOG) && \
	export SERVER_ADDR=$(ENV_SERVER_ADDR) && \
	export LOG_DB_ENABLE=true && \
	go run cmd/$(BINARY_NAME_BACKEND)/main.go

#####################
## 检查相关
#####################

# 统一定义构建命令
# CGO_ENABLED=0: 禁用 CGO，实现完全静态链接
# CGO_ENABLED=1: 启用 CGO，实现动态链接
LINT_ENV = CGO_ENABLED=0

# 定义 Lint 过程中需要激活的 Go Build Tags
LINT_TAGS = goolm,stdjson

# Lint 扫描的目标平台，默认当前平台；CI 通过 LINT_PLATFORMS=... 覆盖为全平台
LINT_PLATFORMS ?= $(shell go env GOOS)/$(shell go env GOARCH)

check-backend:
	@echo "[Check] 运行 golangci-lint 扫描 (平台: $(LINT_PLATFORMS), Tags: $(LINT_TAGS))..."

	@for os_arch in $(LINT_PLATFORMS); do \
		os=$$(echo $$os_arch | cut -d'/' -f1); \
		arch=$$(echo $$os_arch | cut -d'/' -f2); \
		echo "  -> $$os 平台 ($$arch)"; \
		$(LINT_ENV) GOOS=$$os GOARCH=$$arch golangci-lint fmt; \
		$(LINT_ENV) GOOS=$$os GOARCH=$$arch golangci-lint run --build-tags $(LINT_TAGS); \
	done

	@echo "[Check] 自动修复代码风格问题..."
	$(LINT_ENV) golangci-lint run --fix --build-tags $(LINT_TAGS)

	@echo "[Check] 完成。"

check-frontend:
	@echo "[Check] 检查前端依赖与质量..."
	@echo "  -> 同步依赖 (确保环境一致)..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm install --frozen-lockfile --prefer-offline
	
	@echo "  -> 检查安全漏洞 (仅高危阻断)..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm audit --production --audit-level high --registry=https://registry.npmjs.org
	
	@echo "  -> 检查过时依赖..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm outdated
	
	@echo "  -> 检查代码风格 (Lint)..."
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm run lint

	@echo "[Check] 前端检查完成。"

check: check-backend check-frontend

#####################
## 测试覆盖率（CI / 本地共用，命令口径唯一定义在这里）
#####################

# -coverpkg 排除 internal/ent：ent 生成代码占总语句数 94.6%（实测 225382 条中占 213232 条），
# 计入会把指标压到接近 0，失去意义；测试范围取 ./internal/...（业务代码全在 internal/ 下）。
# 用 $$(...) 让 go list 在配方执行时才跑，避免任何 make 目标都触发一次包扫描。
GO_COVER_PKGS = $$(go list ./internal/... | grep -v '/internal/ent' | paste -sd, -)
GO_COVER_ARGS = -coverpkg=$(GO_COVER_PKGS) -coverprofile=coverage.out ./internal/...

# Go 覆盖率（golang 格式）→ coverage.out；CNB 的 testing:coverage 与 Codecov 都读这份
.PHONY: cover-go
cover-go:
	@echo "[Coverage] Go 测试覆盖率 → coverage.out"
	go test $(GO_COVER_ARGS)
	go tool cover -func=coverage.out

# Go 覆盖率 + JUnit（Codecov Test Analytics 用），依赖 CI 镜像预装的 gotestsum
.PHONY: junit-go
junit-go:
	@command -v gotestsum >/dev/null 2>&1 || { \
		echo "❌ 缺少 gotestsum，请安装 gotest.tools/gotestsum" >&2; \
		exit 1; \
	}
	@echo "[Coverage] Go 测试 → coverage.out + go-test-report.xml"
	gotestsum --junitfile go-test-report.xml -- $(GO_COVER_ARGS)
	go tool cover -func=coverage.out

# Coveralls 的 golang parser 会把包前缀压成 basename，改用 Cobertura 保留完整 filename 路径。
# gocover-cobertura 由统一 CI 镜像预装；-strict 让「包/模块信息缺失被静默跳过」直接失败。
.PHONY: cover-go-cobertura
cover-go-cobertura: cover-go
	@command -v gocover-cobertura >/dev/null 2>&1 || { \
		echo "❌ 缺少 gocover-cobertura（统一 CI 镜像已预装）" >&2; \
		exit 1; \
	}
	@echo "[Coverage] coverage.out → coverage.xml（Cobertura）"
	gocover-cobertura -by-files -strict < coverage.out > coverage.xml

# 前端覆盖率（Vitest v8）→ cmd/frontend/coverage/lcov.info
.PHONY: cover-node
cover-node:
	@echo "[Coverage] 前端覆盖率 → cmd/frontend/coverage/lcov.info"
	pnpm --dir cmd/$(BINARY_NAME_FRONTEND) test:coverage

# 前端 JUnit（Codecov Test Analytics 用）；outputFile 用绝对路径避开 vitest root 的相对路径歧义
.PHONY: junit-node
junit-node:
	@echo "[Coverage] 前端 JUnit → cmd/frontend/coverage/junit.xml"
	@mkdir -p cmd/$(BINARY_NAME_FRONTEND)/coverage
	cd cmd/$(BINARY_NAME_FRONTEND) && pnpm exec vitest run --reporter=junit --outputFile=$(CURDIR)/cmd/$(BINARY_NAME_FRONTEND)/coverage/junit.xml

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

# 定义打包压缩逻辑：参数 $(1) 为源文件路径
# 源文件命名规范: {binary-name}-{os}-{arch}[.exe]，例如: backend-linux-amd64, reporter-windows-amd64.exe
# Linux/macOS 使用 tar.gz, Windows 使用 zip
define archive_binary
	@if [ "$(ENABLE_ARCHIVE)" = "1" ]; then \
		SOURCE_FILE=$(1); \
		BIN_NAME=$$(basename "$${SOURCE_FILE}"); \
		ARCHIVE_NAME="$(BUILD_DIR)/$${BIN_NAME}"; \
		\
		if echo "$${BIN_NAME}" | grep -q "\.exe$$"; then \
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
# 参数 $(1) 为二进制文件路径
# 源文件命名规范: {binary-name}-{os}-{arch}[.exe]，例如: backend-linux-amd64, reporter-windows-amd64.exe
define clean_binary
	@SOURCE_FILE=$(1); \
	BIN_NAME=$$(basename "$${SOURCE_FILE}"); \
	if echo "$${BIN_NAME}" | grep -q "\.exe$$"; then \
		ARCHIVE_NAME="$(BUILD_DIR)/$${BIN_NAME}.zip"; \
	else \
		ARCHIVE_NAME="$(BUILD_DIR)/$${BIN_NAME}.tar.gz"; \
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

# 定义构建单个二进制文件的通用逻辑
# 参数: $(1)=GOOS, $(2)=GOARCH, $(3)=描述信息, $(4)=扩展名(.exe 或空)
define build_binary
	@echo ""
	@echo "┌────────────────────────────────────────────────────────────"
	@echo "│ [构建] $(3)"
	@echo "└────────────────────────────────────────────────────────────"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=$(1) GOARCH=$(2) $(BUILD_CMD) -o ../../$(BUILD_DIR)/$(BINARY_NAME)-$(1)-$(2)$(4) .
	$(call archive_binary,./$(BUILD_DIR)/$(BINARY_NAME)-$(1)-$(2)$(4))
endef

build-linux-amd64:
	$(call build_binary,linux,amd64,Linux x86_64,)

build-linux-arm64:
	$(call build_binary,linux,arm64,Linux ARM64,)

build-windows-amd64:
	$(call build_binary,windows,amd64,Windows x86_64,.exe)

build-windows-arm64:
	$(call build_binary,windows,arm64,Windows ARM64,.exe)

build-darwin-amd64:
	$(call build_binary,darwin,amd64,macOS x86_64,)

build-darwin-arm64:
	$(call build_binary,darwin,arm64,macOS Apple Silicon,)

# 清理所有已压缩的二进制文件（上传前执行）
.PHONY: clean-binaries
clean-binaries:
	@echo "[清理] 删除已压缩的二进制文件..."
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-linux-amd64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-linux-arm64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-windows-arm64.exe)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64)
	$(call clean_binary,./$(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64)
	@echo "✓ 清理完成"

#####################
## 工具相关
#####################

# 格式化（Go + 配置 + 文档 + 脚本 + Docker）
.PHONY: format
format: format-go format-yaml format-markdown format-shell format-docker

# 格式化 Go 代码
.PHONY: format-go
format-go:
	@echo "[Format] 格式化后端文件 (GO)..."
	gofmt -w -s $(shell find . -type f -name '*.go' -not -path './internal/ent/*' -not -path './internal/ent_log/*')
	go fmt ./...
	go fix ./...

# 格式化 YAML 文件
.PHONY: format-yaml
format-yaml:
	@echo "[Format] 格式化配置文件 (YAML)…"
	@command -v yamlfmt >/dev/null 2>&1 || { \
		echo "⚠️  yamlfmt 未安装，跳过 YAML 格式化。" ; \
		echo "   提示: 可通过运行 'go install github.com/google/yamlfmt/cmd/yamlfmt@latest' 安装" ; \
		exit 0 ; \
	}
	@echo "[Format] 使用 yamlfmt 格式化 YAML..."
	@yamlfmt -conf .yamlfmt \
		".cnb" \
		".github" \
		".gitlab" \
		".cnb.yml" \
		".nfpm.yaml" \
		".golangci.yml" \
		".gitlab-ci.yml" || { echo "❌ yamlfmt 格式化失败"; exit 1; }
	@echo "[Format] YAML 格式化完成（yamlfmt）。"

# 格式化 Markdown 文件
.PHONY: format-markdown
format-markdown:
	@echo "[Format] 格式化文档 (Markdown)…"
	@command -v markdownfmt >/dev/null 2>&1 || { \
		echo "⚠️  markdownfmt 未安装，跳过 Markdown 格式化。" ; \
		echo "   提示: 可通过运行 'go install github.com/Kunde21/markdownfmt/v3/cmd/markdownfmt@latest' 安装" ; \
		exit 0 ; \
	}
	@echo "[Format] 使用 markdownfmt 格式化 Markdown..."
	@for f in $(shell find . -type f -name '*.md' \
		-not -path '*/backend/static/*' \
		-not -path '*/node_modules/*' \
		-not -path './.git/*' \
		-not -path './.vscode/*' \
		-not -path './.idea/*' \
		-not -path './.codebuddy/*' \
		-not -path './.trae/*' \
		-not -path './.mimocode/*'); do \
		[ -f "$$f" ] || continue; \
		markdownfmt -w "$$f" || { echo "❌ markdownfmt 格式化失败: $$f"; exit 1; }; \
	done
	@echo "[Format] Markdown 格式化完成（markdownfmt）。"

# 格式化 Shell 脚本
.PHONY: format-shell
format-shell:
	@echo "[Format] 格式化脚本 (Shell)…"
	@command -v shfmt >/dev/null 2>&1 || { \
		echo "⚠️  shfmt 未安装，跳过 Shell 格式化。" ; \
		echo "   提示: 可通过运行 'go install mvdan.cc/sh/v3/cmd/shfmt@latest' 安装" ; \
		exit 0 ; \
	}
	@echo "[Format] 使用 shfmt 格式化 Shell..."
	@shfmt -w -i 2 -ci -bn -s -ln bash scripts/ || { echo "❌ shfmt 格式化失败"; exit 1; }
	@echo "[Format] Shell 格式化完成（shfmt）。"

# 格式化 Dockerfile 文件
.PHONY: format-docker
format-docker:
	@echo "[Format] 格式化 Dockerfile..."
	@command -v dockerfmt >/dev/null 2>&1 || { \
		echo "⚠️  dockerfmt 未安装，跳过 Dockerfile 格式化。" ; \
		echo "   提示: 可通过运行 'go install github.com/reteps/dockerfmt@latest' 安装" ; \
		exit 0 ; \
	}
	@echo "[Format] 使用 dockerfmt 格式化 Dockerfile..."
	@find .cnb -type f -name "Dockerfile*" -exec dockerfmt -w {} + || { echo "❌ dockerfmt 格式化失败"; exit 1; }
	@find .github -type f -name "Dockerfile*" -exec dockerfmt -w {} + || { echo "❌ dockerfmt 格式化失败"; exit 1; }
	@echo "[Format] Dockerfile 格式化完成（dockerfmt）。"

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

# ==================== 推送 ====================

# 拉取所有远程最新（先 CNB，后 GitHub 镜像）然后推送
sync: sync-cnb sync-github push

# 拉取 CNB 最新并以 fast-forward 合并（保留本地未提交改动）
sync-cnb:
	git fetch origin
	git merge --ff-only origin/master
	@echo "已同步 origin/master 最新代码，本地未提交改动已保留"

# 拉取 GitHub 最新并以 fast-forward 合并（保留本地未提交改动）
sync-github:
	git fetch backup
	git merge --ff-only backup/master
	@echo "已同步 backup/master 最新代码，本地未提交改动已保留"

# 推送到所有远程仓库
.PHONY: push
push:
	git push origin HEAD
	git push backup HEAD
	@echo "推送完成！"

# 强制推送到所有远程仓库（忽略冲突）
.PHONY: push-force
push-force:
	git push --force origin HEAD
	git push --force backup HEAD
	@echo "强制推送完成！"

