# 多阶段构建 - 减小最终镜像体积
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 编译二进制文件 (静态链接，无 CGO)
RUN CGO_ENABLED=0 GOOS=linux go build \
  -ldflags="-s -w" \
  -o server \
  ./cmd/main.go

# 生产阶段 - 使用最小化 Alpine
FROM alpine:latest

# 安装必要工具
RUN apk --no-cache add ca-certificates curl tzdata

# 设置时区
ENV TZ=Europe/Berlin

# 创建非 root 用户
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 复制编译好的二进制文件
COPY --from=builder /app/server /app/
COPY --from=builder /app/internal/repository/schema.sql /app/schema.sql

# 切换到非 root 用户
USER appuser

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# 启动应用
CMD ["/app/server"]