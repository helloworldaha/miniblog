# Copyright 2024 孔令飞 <colin404@foxmail.com>. All rights reserved.
# Use of this source code is governed by a MIT style
# license that can be found in the LICENSE file. The original repo for
# this file is https://github.com/onexstack/miniblog. The professional
# version of this repository is https://github.com/onexstack/onex.

# 定义生产环境的基础镜像为 Alpine
ARG prod_image=alpine:latest
# ARG prod_image=docker.m.daocloud.io/library/alpine:3.20

# 使用指定的基础镜像
FROM ${prod_image}
# 设置维护者信息
LABEL maintainer="<colin404@foxmail.com>"

# 设置工作目录为 /app
WORKDIR /app

RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
      echo "Asia/Shanghai" > /etc/timezone  # 设置时区为上海

RUN mkdir -p /app/log /app/bin /app/configs # 创建日志目录和配置目录

# 将宿主机当前目录下的 miniblog 仓库文件夹内的所有内容复制到容器 /app 目录下
COPY . /app/

# 将编译好的 Linux 二进制文件复制到 bin 目录
COPY _output/platforms/linux/amd64/mb-apiserver /app/bin/

# 设置容器启动时执行的命令
ENTRYPOINT ["/app/bin/mb-apiserver"]
