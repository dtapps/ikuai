
tidy:
	go mod tidy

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
