# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# 使用 alpine 作为基础镜像
FROM alpine:latest

LABEL maintainer="<colin404@foxmail.com>"

WORKDIR /opt/miniblog

RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone \
    && mkdir -p /opt/miniblog/bin \
    && mkdir -p /opt/miniblog/etc \
    && mkdir -p /opt/miniblog/log

COPY _output/platforms/linux/amd64/mb-apiserver /opt/miniblog/bin/mb-apiserver
COPY configs/mb-apiserver-docker.yaml /opt/miniblog/etc/mb-apiserver.yaml
COPY configs/miniblog.sql /opt/miniblog/etc/miniblog.sql

RUN chmod +x /opt/miniblog/bin/mb-apiserver

EXPOSE 5555 6666

ENTRYPOINT ["/opt/miniblog/bin/mb-apiserver"]
CMD ["--config", "/opt/miniblog/etc/mb-apiserver.yaml"]
