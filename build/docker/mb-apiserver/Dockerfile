# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# 构建阶段
FROM golang:1.23-alpine AS builder

# 设置工作目录
WORKDIR /build

# 安装构建依赖
RUN apk add --no-cache git make

# 复制 go.mod 和 go.sum 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制项目源码
COPY . .

# 构建 mb-apiserver 二进制文件（禁用 CGO，使用纯 Go 的 SQLite 驱动）
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o mb-apiserver ./cmd/mb-apiserver

# 生产阶段
FROM alpine:latest

# 设置维护者信息
LABEL maintainer="<colin404@foxmail.com>"
LABEL description="mb-apiserver - MiniBlog API Server"

# 安装基础工具
RUN apk add --no-cache ca-certificates tzdata curl

# 设置时区为上海
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

# 创建应用目录
RUN mkdir -p /opt/miniblog/bin /opt/miniblog/configs /opt/miniblog/log

# 设置工作目录
WORKDIR /opt/miniblog

# 从构建阶段复制二进制文件
COPY --from=builder /build/mb-apiserver /opt/miniblog/bin/

# 复制配置文件
COPY --from=builder /build/configs/mb-apiserver.docker.yaml /opt/miniblog/configs/mb-apiserver.yaml
COPY --from=builder /build/configs/miniblog.sql /opt/miniblog/configs/

# 创建非 root 用户运行应用（可选，增强安全性）
RUN adduser -D -s /bin/sh miniblog 2>/dev/null || true

# 暴露端口
# 5555 - HTTP/gRPC-Gateway 端口
# 6666 - gRPC 端口
EXPOSE 5555 6666

# 设置环境变量默认值
ENV MINIBLOG_SERVER_MODE=grpc-gateway \
    MINIBLOG_ENABLE_MEMORY_STORE=true \
    MINIBLOG_HTTP_ADDR=:5555 \
    MINIBLOG_GRPC_ADDR=:6666 \
    MINIBLOG_LOG_LEVEL=info \
    MINIBLOG_LOG_FORMAT=json

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:5555/healthz || exit 1

# 设置容器启动时执行的命令
ENTRYPOINT ["/opt/miniblog/bin/mb-apiserver"]

# 默认使用配置文件启动，可以通过环境变量覆盖配置
CMD ["--config", "/opt/miniblog/configs/mb-apiserver.yaml"]
