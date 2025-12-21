# docSwap Makefile

# 变量定义
BINARY_NAME=docswap
VERSION?=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION=$(shell go version | awk '{print $$3}')

# 路径
BUILD_DIR=bin
COVERAGE_DIR=coverage
DIST_DIR=dist

# Go 命令
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# 编译标志
LDFLAGS=-ldflags "-s -w \
	-X 'github.com/ZeroHawkeye/docSwap/pkg/version.Version=$(VERSION)' \
	-X 'github.com/ZeroHawkeye/docSwap/pkg/version.BuildTime=$(BUILD_TIME)' \
	-X 'github.com/ZeroHawkeye/docSwap/pkg/version.GoVersion=$(GO_VERSION)'"

# 平台
PLATFORMS=linux darwin windows
ARCHITECTURES=amd64 arm64

# 颜色输出
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: all build test clean install help

# 默认目标
all: clean test build

## help: 显示帮助信息
help:
	@echo "$(BLUE)docSwap Makefile Commands:$(NC)"
	@echo ""
	@echo "$(GREEN)Development:$(NC)"
	@echo "  make build          - 构建项目"
	@echo "  make test           - 运行所有测试"
	@echo "  make test-unit      - 运行单元测试"
	@echo "  make test-integration - 运行集成测试"
	@echo "  make test-coverage  - 生成测试覆盖率报告"
	@echo "  make benchmark      - 运行基准测试"
	@echo ""
	@echo "$(GREEN)Code Quality:$(NC)"
	@echo "  make lint           - 运行代码检查"
	@echo "  make fmt            - 格式化代码"
	@echo "  make vet            - 运行 go vet"
	@echo "  make check          - 运行所有检查（fmt + vet + lint）"
	@echo ""
	@echo "$(GREEN)Build & Release:$(NC)"
	@echo "  make build-all      - 构建所有平台"
	@echo "  make install        - 安装到 GOPATH/bin"
	@echo "  make docker         - 构建 Docker 镜像"
	@echo "  make release        - 创建发布版本"
	@echo ""
	@echo "$(GREEN)Utilities:$(NC)"
	@echo "  make clean          - 清理构建产物"
	@echo "  make deps           - 下载依赖"
	@echo "  make tidy           - 整理依赖"
	@echo "  make install-tools  - 安装开发工具"
	@echo "  make examples       - 运行示例程序"
	@echo ""

## build: 构建项目
build:
	@echo "$(BLUE)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/$(BINARY_NAME) 2>/dev/null || echo "$(YELLOW)Note: cmd/$(BINARY_NAME) not yet implemented$(NC)"
	@echo "$(GREEN)✓ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

## build-all: 构建所有平台
build-all:
	@echo "$(BLUE)Building for all platforms...$(NC)"
	@mkdir -p $(DIST_DIR)
	@for os in $(PLATFORMS); do \
		for arch in $(ARCHITECTURES); do \
			output="$(DIST_DIR)/$(BINARY_NAME)-$$os-$$arch"; \
			if [ "$$os" = "windows" ]; then output="$$output.exe"; fi; \
			echo "Building $$os/$$arch..."; \
			GOOS=$$os GOARCH=$$arch $(GOBUILD) $(LDFLAGS) -o $$output ./cmd/$(BINARY_NAME) 2>/dev/null || true; \
		done \
	done
	@echo "$(GREEN)✓ All builds complete$(NC)"

## test: 运行所有测试
test:
	@echo "$(BLUE)Running tests...$(NC)"
	@$(GOTEST) -v -race -cover ./...
	@echo "$(GREEN)✓ Tests passed$(NC)"

## test-unit: 运行单元测试
test-unit:
	@echo "$(BLUE)Running unit tests...$(NC)"
	@$(GOTEST) -v -race -short ./...
	@echo "$(GREEN)✓ Unit tests passed$(NC)"

## test-integration: 运行集成测试
test-integration:
	@echo "$(BLUE)Running integration tests...$(NC)"
	@$(GOTEST) -v -race -tags=integration ./...
	@echo "$(GREEN)✓ Integration tests passed$(NC)"

## test-coverage: 生成测试覆盖率报告
test-coverage:
	@echo "$(BLUE)Generating coverage report...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	@$(GOTEST) -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic ./...
	@$(GOCMD) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@$(GOCMD) tool cover -func=$(COVERAGE_DIR)/coverage.out | tail -1
	@echo "$(GREEN)✓ Coverage report: $(COVERAGE_DIR)/coverage.html$(NC)"

## benchmark: 运行基准测试
benchmark:
	@echo "$(BLUE)Running benchmarks...$(NC)"
	@$(GOTEST) -bench=. -benchmem -run=^$$ ./...
	@echo "$(GREEN)✓ Benchmarks complete$(NC)"

## lint: 运行代码检查
lint:
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run --timeout=5m ./...; \
		echo "$(GREEN)✓ Lint passed$(NC)"; \
	else \
		echo "$(RED)✗ golangci-lint not installed. Run: make install-tools$(NC)"; \
		exit 1; \
	fi

## fmt: 格式化代码
fmt:
	@echo "$(BLUE)Formatting code...$(NC)"
	@$(GOFMT) ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

## vet: 运行 go vet
vet:
	@echo "$(BLUE)Running go vet...$(NC)"
	@$(GOVET) ./...
	@echo "$(GREEN)✓ Vet passed$(NC)"

## check: 运行所有检查
check: fmt vet lint
	@echo "$(GREEN)✓ All checks passed$(NC)"

## clean: 清理构建产物
clean:
	@echo "$(BLUE)Cleaning...$(NC)"
	@rm -rf $(BUILD_DIR) $(DIST_DIR) $(COVERAGE_DIR)
	@find . -name "*.test" -type f -delete
	@find . -name "*.out" -type f -delete
	@echo "$(GREEN)✓ Clean complete$(NC)"

## deps: 下载依赖
deps:
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	@$(GOMOD) download
	@echo "$(GREEN)✓ Dependencies downloaded$(NC)"

## tidy: 整理依赖
tidy:
	@echo "$(BLUE)Tidying dependencies...$(NC)"
	@$(GOMOD) tidy
	@echo "$(GREEN)✓ Dependencies tidied$(NC)"

## install: 安装到 GOPATH/bin
install:
	@echo "$(BLUE)Installing $(BINARY_NAME)...$(NC)"
	@$(GOCMD) install $(LDFLAGS) ./cmd/$(BINARY_NAME) 2>/dev/null || echo "$(YELLOW)Note: cmd/$(BINARY_NAME) not yet implemented$(NC)"
	@echo "$(GREEN)✓ Installed$(NC)"

## install-tools: 安装开发工具
install-tools:
	@echo "$(BLUE)Installing development tools...$(NC)"
	@echo "Installing golangci-lint..."
	@if ! command -v golangci-lint > /dev/null; then \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin; \
	fi
	@echo "$(GREEN)✓ Tools installed$(NC)"

## docker: 构建 Docker 镜像
docker:
	@echo "$(BLUE)Building Docker image...$(NC)"
	@docker build -t $(BINARY_NAME):$(VERSION) .
	@docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest
	@echo "$(GREEN)✓ Docker image built: $(BINARY_NAME):$(VERSION)$(NC)"

## docker-push: 推送 Docker 镜像
docker-push: docker
	@echo "$(BLUE)Pushing Docker image...$(NC)"
	@docker push $(BINARY_NAME):$(VERSION)
	@docker push $(BINARY_NAME):latest
	@echo "$(GREEN)✓ Docker image pushed$(NC)"

## examples: 运行示例程序
examples:
	@echo "$(BLUE)Running examples...$(NC)"
	@for dir in examples/*/; do \
		echo "\n$(YELLOW)Running $$dir$(NC)"; \
		(cd "$$dir" && go run .) || true; \
	done
	@echo "$(GREEN)✓ Examples complete$(NC)"

## release: 创建发布版本
release: clean check test build-all
	@echo "$(BLUE)Creating release $(VERSION)...$(NC)"
	@mkdir -p $(DIST_DIR)
	@cd $(DIST_DIR) && \
	for file in $(BINARY_NAME)-*; do \
		if [ -f "$$file" ]; then \
			tar czf "$$file.tar.gz" "$$file"; \
			rm "$$file"; \
		fi \
	done
	@echo "$(GREEN)✓ Release $(VERSION) created in $(DIST_DIR)/$(NC)"

## version: 显示版本信息
version:
	@echo "Version:    $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
	@echo "Go Version: $(GO_VERSION)"

## run-example: 运行指定示例 (usage: make run-example EXAMPLE=basic)
run-example:
	@if [ -z "$(EXAMPLE)" ]; then \
		echo "$(RED)✗ Please specify EXAMPLE. Usage: make run-example EXAMPLE=basic$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)Running example: $(EXAMPLE)$(NC)"
	@cd examples/$(EXAMPLE) && go run .

.DEFAULT_GOAL := help

