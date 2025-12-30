# docSwap Makefile
# 便捷的构建和测试命令

.PHONY: all build test clean lint fmt vet check cover help

# 变量
BINARY_NAME=docswap
BUILD_DIR=bin
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

# 默认目标
all: check build

# 构建
build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(LDFLAGS) ./api

# 构建所有示例
examples:
	@echo "Building examples..."
	@for dir in examples/*/; do \
		if [ -f "$$dir/main.go" ]; then \
			echo "Building $$dir"; \
			go build -o $(BUILD_DIR)/$$(basename $$dir) $$dir/*.go; \
		fi \
	done

# 测试
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

# 测试（不含竞态检测，更快）
test-quick:
	@echo "Running quick tests..."
	@go test -v ./...

# 覆盖率
cover: test
	@echo "Generating coverage report..."
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# 代码检查
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# 格式化代码
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	fi

# 静态检查
vet:
	@echo "Running go vet..."
	@go vet ./...

# 完整检查
check: fmt vet lint test
	@echo "All checks passed!"

# 性能基准测试
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# 清理
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@rm -f *.test

# 安装依赖
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# 生成代码
generate:
	@echo "Generating code..."
	@go generate ./...

# 运行示例
run-example:
	@echo "Available examples:"
	@ls -1 examples/ | grep -v _test.go

# 帮助
help:
	@echo "Available targets:"
	@echo "  all        - Run check and build (default)"
	@echo "  build      - Build the binary"
	@echo "  examples   - Build all examples"
	@echo "  test       - Run tests with race detection"
	@echo "  test-quick - Run tests without race detection"
	@echo "  cover      - Generate coverage report"
	@echo "  lint       - Run linter"
	@echo "  fmt        - Format code"
	@echo "  vet        - Run go vet"
	@echo "  check      - Run all checks (fmt, vet, lint, test)"
	@echo "  bench      - Run benchmarks"
	@echo "  clean      - Clean build artifacts"
	@echo "  deps       - Install dependencies"
	@echo "  generate   - Generate code"
	@echo "  help       - Show this help message"
