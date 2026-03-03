
version:
	go version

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
	go mod vendor

pnpm_update:
	cd cmd/$(BINARY_NAME_FRONTEND) && \
	pnpm update --latest

ent_new:
	ent new MonitorAppFlowProto3List --target ./internal/ent/schema

ent_new_log:
	ent new CronJobLog --target ./internal/ent_log/schema

# 二进制文件名
BINARY_NAME=ikuai
BINARY_NAME_FRONTEND=frontend
BINARY_NAME_BACKEND=backend

# 编译输出目录
BUILD_DIR=bin

# 环境参数
ENV_DEBUG=true

# 启动前端服务（css 热更新）
dev_frontend:
	cd cmd/$(BINARY_NAME_FRONTEND) && \
	pnpm dev

# 启动后端服务
dev_backend:
	export DEBUG=$(ENV_DEBUG) && \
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
# 	@rm -f $(BUILD_DIR)/$(BINARY_NAME_CLI)-*
	@rm -f $(BUILD_DIR)/$(BINARY_NAME_BACKEND)-*
	@rm -f $(BUILD_DIR)/$(BINARY_NAME_REPORTER)-*
	@rm -f $(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-*

build-frontend:
	@echo "编译 $(BINARY_NAME_FRONTEND) 为 静态文件... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FRONTEND) && pnpm build

build-linux-amd64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 linux/amd64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-linux-amd64 .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 linux/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-amd64 .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 linux/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-linux-amd64 .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 linux/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-linux-amd64 .

build-linux-arm64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 linux/arm64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-linux-arm64 .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 linux/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-linux-arm64 .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 linux/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-linux-arm64 .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 linux/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-linux-arm64 .

build-windows-amd64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 windows/amd64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-windows-amd64.exe .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 windows/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-amd64.exe .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 windows/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-windows-amd64.exe .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 windows/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-windows-amd64.exe .

build-windows-arm64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 windows/arm64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-windows-arm64.exe .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 windows/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-windows-arm64.exe .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 windows/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-windows-arm64.exe .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 windows/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-windows-arm64.exe .

build-darwin-amd64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 darwin/amd64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-darwin-amd64 .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 darwin/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-amd64 .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 darwin/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-darwin-amd64 .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 darwin/amd64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-darwin-amd64 .

build-darwin-arm64:
# 	@echo "编译 $(BINARY_NAME_CLI) 为 darwin/arm64... (version: $(VERSION))"
# 	@cd cmd/$(BINARY_NAME_CLI) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_CLI)-darwin-arm64 .
	@echo "编译 $(BINARY_NAME_BACKEND) 为 darwin/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_BACKEND) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_BACKEND)-darwin-arm64 .
	@echo "编译 $(BINARY_NAME_REPORTER) 为 darwin/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_REPORTER) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_REPORTER)-darwin-arm64 .
	@echo "编译 $(BINARY_NAME_FORWARDER) 为 darwin/arm64... (version: $(VERSION))"
	@cd cmd/$(BINARY_NAME_FORWARDER) && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o ../../$(BUILD_DIR)/$(BINARY_NAME_FORWARDER)-darwin-arm64 .
