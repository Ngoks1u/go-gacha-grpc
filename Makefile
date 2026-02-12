.PHONY: all run build docker-run docker-stop help

# 变量定义
BINARY_NAME=gacha-service
MAIN_FILE=cmd/main.go

# 默认动作：输入 make 会执行 help
all: help

# 🟢 启动本地服务 (最常用)
# 使用方法: make run
run:
	@echo "🚀 正在启动 Go 服务..."
	go run $(MAIN_FILE)

# 🔨 编译成二进制文件
# 使用方法: make build
build:
	@echo "📦 正在编译..."
	go build -o $(BINARY_NAME) $(MAIN_FILE)

# 🐳 启动本地 Docker 环境 (Mongo + Redis)
# 使用方法: make docker-up
docker-up:
	@echo "🐳 正在启动基础设施 (后台运行)..."
	docker compose up -d mongo redis

# 🛑 停止本地 Docker 环境
# 使用方法: make docker-down
docker-down:
	@echo "🛑 正在停止容器..."
	docker compose down

# 🧹 清理依赖 (go mod tidy)
# 使用方法: make tidy
tidy:
	go mod tidy

# ℹ️ 帮助信息
help:
	@echo "使用方法:"
	@echo "  make run         - 本地运行 Go 代码"
	@echo "  make build       - 编译二进制文件"
	@echo "  make docker-up   - 启动 Mongo 和 Redis 容器"
	@echo "  make docker-down - 停止容器"
	@echo "  make tidy        - 整理 Go 依赖"