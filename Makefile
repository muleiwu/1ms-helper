# 1ms-helper Makefile
# 用于简化项目构建、测试和部署流程

.PHONY: help build run test clean install dev fmt lint deps

# 应用名称和版本
APP_NAME := 1ms-helper
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
COMMIT_HASH := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go 相关变量
GO := go
GOFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.CommitHash=$(COMMIT_HASH)"
BUILD_DIR := bin
DIST_DIR := dist

# 默认目标
help: ## 显示帮助信息
	@echo "1ms-helper - 毫秒镜像助手工具"
	@echo ""
	@echo "可用命令:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## 构建应用程序
	@echo "🔨 构建 $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP_NAME) main.go
	@echo "✅ 构建完成: $(BUILD_DIR)/$(APP_NAME)"

run: ## 运行应用程序
	@echo "🚀 运行 $(APP_NAME)..."
	$(GO) run main.go

test: ## 运行测试
	@echo "🧪 运行测试..."
	$(GO) test -v ./...

test-cover: ## 运行测试并生成覆盖率报告
	@echo "🧪 运行测试并生成覆盖率报告..."
	$(GO) test -v -coverprofile=coverage.txt ./...
	$(GO) tool cover -html=coverage.txt -o coverage.html
	@echo "📊 覆盖率报告已生成: coverage.html"

clean: ## 清理构建文件
	@echo "🧹 清理构建文件..."
	rm -rf $(BUILD_DIR)
	rm -rf $(DIST_DIR)
	rm -f coverage.txt coverage.html
	@echo "✅ 清理完成"

install: build ## 安装到系统PATH
	@echo "📦 安装 $(APP_NAME) 到系统PATH..."
	sudo cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/
	sudo chmod +x /usr/local/bin/$(APP_NAME)
	@echo "✅ 安装完成"

uninstall: ## 从系统PATH卸载
	@echo "🗑️  卸载 $(APP_NAME)..."
	sudo rm -f /usr/local/bin/$(APP_NAME)
	@echo "✅ 卸载完成"

dev: ## 开发模式（监听文件变化并重新构建）
	@echo "👨‍💻 启动开发模式..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "请先安装 air: go install github.com/cosmtrek/air@latest"; \
		echo "或直接运行: make run"; \
	fi

fmt: ## 格式化代码
	@echo "🎨 格式化代码..."
	$(GO) fmt ./...
	@echo "✅ 代码格式化完成"

lint: ## 代码检查
	@echo "🔍 代码检查..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "请先安装 golangci-lint: https://golangci-lint.run/usage/install/"; \
		$(GO) vet ./...; \
	fi

deps: ## 下载和整理依赖
	@echo "📦 下载和整理依赖..."
	$(GO) mod tidy
	$(GO) mod download
	@echo "✅ 依赖整理完成"

# 跨平台构建
build-all: ## 构建所有平台的二进制文件
	@echo "🔨 构建所有平台版本..."
	@mkdir -p $(DIST_DIR)
	
	# Linux
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 main.go
	GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-arm64 main.go
	
	# macOS
	GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 main.go
	GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 main.go
	
	# Windows
	GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe main.go
	
	@echo "✅ 所有平台构建完成，文件位于 $(DIST_DIR)/"

release: clean fmt lint test build-all ## 发布版本（完整流程）
	@echo "🚀 准备发布版本 $(VERSION)..."
	@echo "✅ 发布准备完成！"

docker-build: ## 构建Docker镜像
	@echo "🐳 构建Docker镜像..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "✅ Docker镜像构建完成"

version: ## 显示版本信息
	@echo "应用名称: $(APP_NAME)"
	@echo "版本: $(VERSION)"
	@echo "构建时间: $(BUILD_TIME)"
	@echo "提交哈希: $(COMMIT_HASH)" 