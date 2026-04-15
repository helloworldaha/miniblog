# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# 使用说明:
# 方式一：先在项目根目录编译 Linux 二进制，再构建镜像
#   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o mb-apiserver-linux ./cmd/mb-apiserver/main.go
#   docker build -f build/docker/mb-apiserver/Dockerfile -t mb-apiserver:latest .
#
# 方式二：使用多阶段构建（需要良好的网络环境下载 Go 依赖）
#   取消注释下面的构建阶段，注释下面的直接构建阶段

# ========== 方式：直接使用预编译二进制构建 ==========
FROM alpine:latest

LABEL maintainer="<colin404@foxmail.com>"

WORKDIR /opt/miniblog

RUN apk add --no-cache tzdata ca-certificates && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
    mkdir -p /opt/miniblog/bin /opt/miniblog/etc /opt/miniblog/log

COPY mb-apiserver-linux /opt/miniblog/bin/mb-apiserver
COPY configs/mb-apiserver.yaml /opt/miniblog/etc/

RUN chmod +x /opt/miniblog/bin/mb-apiserver

ENV MINIBLOG_CONFIG=/opt/miniblog/etc/mb-apiserver.yaml

EXPOSE 5555 6666

ENTRYPOINT ["/opt/miniblog/bin/mb-apiserver"]
CMD ["-c", "/opt/miniblog/etc/mb-apiserver.yaml"]
