# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# 构建阶段：使用 Go 官方镜像编译源码
ARG GO_VERSION=1.23
FROM golang:${GO_VERSION}-alpine AS builder

# 安装必要的构建工具
RUN apk add --no-cache git make

# 设置工作目录
WORKDIR /build

# 设置 Go 环境变量
# 注意：禁用 CGO 以简化容器化部署
# 容器化部署时建议使用 MySQL 数据库（enable-memory-store=false）
# 如果需要内存数据库模式（SQLite），需要启用 CGO 并使用兼容的基础镜像
# GOPROXY 使用国内镜像加速依赖下载
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://goproxy.cn,direct

# 先复制 go.mod 和 go.sum，以便缓存依赖
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制整个项目源码
COPY . .

# 构建二进制文件
# 使用纯 Go 编译，不依赖 CGO
RUN go build -ldflags="-s -w" -o /build/mb-apiserver ./cmd/mb-apiserver

# 运行阶段：使用 Alpine 作为基础镜像
FROM alpine:latest

# 设置维护者信息
LABEL maintainer="<colin404@foxmail.com>"

# 设置工作目录
WORKDIR /app

# 安装必要的运行时依赖
RUN apk add --no-cache ca-certificates tzdata

# 创建必要的目录
RUN mkdir -p /app/bin /app/configs /app/log

# 从构建阶段复制二进制文件
COPY --from=builder /build/mb-apiserver /app/bin/

# 复制配置文件模板
COPY configs/mb-apiserver.yaml /app/configs/
COPY configs/miniblog.sql /app/configs/

# 暴露端口
# HTTP 端口（gRPC-Gateway 或 Gin 模式）
EXPOSE 5555
# gRPC 端口
EXPOSE 6666

# 设置环境变量（默认值）
ENV MINIBLOG_CONFIG=/app/configs/mb-apiserver.yaml

# 设置容器启动时执行的命令
ENTRYPOINT ["/app/bin/mb-apiserver"]

# 默认参数（可以通过环境变量覆盖）
CMD ["--config", "/app/configs/mb-apiserver.yaml"]
