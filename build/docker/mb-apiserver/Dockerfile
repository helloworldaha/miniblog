# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# ==================== 构建阶段 ====================
FROM golang:1.23.5-bookworm AS builder

ARG GOPROXY=https://goproxy.cn,direct
ARG GOOS=linux
ARG GOARCH=amd64

ENV GOPROXY=${GOPROXY} \
    CGO_ENABLED=0 \
    GOOS=${GOOS} \
    GOARCH=${GOARCH}

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN rm -f go.work go.work.sum && \
    go build -ldflags="-s -w" -o /build/mb-apiserver ./cmd/mb-apiserver

# ==================== 生产阶段 ====================
FROM debian:bookworm-slim AS prod

LABEL maintainer="<colin404@foxmail.com>"
LABEL description="MiniBlog API Server"

RUN sed -i 's/deb.debian.org/mirrors.aliyun.com/g' /etc/apt/sources.list.d/debian.sources && \
    apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

WORKDIR /opt/miniblog

RUN mkdir -p /opt/miniblog/bin /opt/miniblog/etc /opt/miniblog/log

COPY --from=builder /build/mb-apiserver /opt/miniblog/bin/
COPY --from=builder /build/configs/mb-apiserver.yaml /opt/miniblog/etc/mb-apiserver.yaml

RUN chmod +x /opt/miniblog/bin/mb-apiserver

EXPOSE 5555 6666

ENTRYPOINT ["/opt/miniblog/bin/mb-apiserver"]
CMD ["--config", "/opt/miniblog/etc/mb-apiserver.yaml"]
