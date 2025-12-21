# docSwap Dockerfile
# 用于构建 HTTP 服务的 Docker 镜像

# 构建阶段
FROM golang:1.22-alpine AS builder

# 设置工作目录
WORKDIR /build

# 安装构建依赖
RUN apk add --no-cache git make

# 复制 go.mod 和 go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用（未来的HTTP服务）
# RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o docswap-server ./cmd/server

# 最终阶段
FROM alpine:latest

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 创建非root用户
RUN addgroup -g 1000 docswap && \
    adduser -D -u 1000 -G docswap docswap

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
# COPY --from=builder /build/docswap-server .

# 创建数据目录
RUN mkdir -p /app/data /app/cache /app/logs && \
    chown -R docswap:docswap /app

# 切换到非root用户
USER docswap

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 设置环境变量
ENV DOCSWAP_ENV=production \
    DOCSWAP_HOST=0.0.0.0 \
    DOCSWAP_PORT=8080 \
    DOCSWAP_DATA_DIR=/app/data \
    DOCSWAP_CACHE_DIR=/app/cache \
    DOCSWAP_LOG_DIR=/app/logs

# 启动应用
# CMD ["./docswap-server"]

# 临时命令（在实际实现前）
CMD ["echo", "docSwap server will be available in future releases"]

