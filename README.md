# miniblog 项目

## 项目介绍

**小而美的 Go 实战项目，入门但不简单。**

miniblog（微博客） 是一个 Go 语言入门项目，用来完成用户注册、博客创建等业务功能。miniblog 入门但不简单：

- **入门：** 适用于刚学习完 Go 基础语法，零项目开发经验的 Go 开发者；
- **不简单：** 本项目来自于一线企业的大型线上项目，项目本身是一个企业级的项目，学习完之后，完全可以用来作为企业级项目的开发脚手架。

miniblog 实现了以下 2 类功能：
- **用户管理：** 支持用户注册、用户登录、获取用户列表、获取用户详情、更新用户信息、修改用户密码等操作；
- **博客管理：** 支持创建博客、获取博客列表、获取博客详情、更新博客内容、删除博客等操作。

## 功能特点

- 软件架构：采用简洁架构设计，确保项目结构清晰、易维护；
- 高频 Go 包：使用了 Go 项目开发中常用的包，如 gorm、casbin、govalidator、jwt-go、gin、cobra、viper、pflag、zap、pprof、grpc、protobuf、uuid、grpc-gateway 等；
- 目录结构：遵循 project-layout 规范，采用标准化的目录结构；
- 认证与授权：实现了基于 JWT 的认证和基于 Casbin 的授权功能；
- 日志与错误处理：设计了独立的日志包和错误码管理机制；
- 构建与管理：使用高质量的 Makefile 对项目进行管理；
- 代码质量：通过 golangci-lint 工具对代码进行静态检查，确保代码质量；
- 测试覆盖：包含单元测试、性能测试、模糊测试和示例测试等多种测试案例；
- 丰富的 Web 功能：支持请求 ID、优雅关停、中间件、跨域处理、异常恢复等功能；
- 多种服务器类型：实现了 gRPC 服务器、HTTP 服务器和 HTTP 反向代理服务器；
- 多种数据交换格式：支持 JSON 和 Protobuf 数据格式的交换；
- 开发规范：遵循多种开发规范，包括代码规范、版本规范、接口规范、日志规范、错误规范以及提交规范等；
- API 设计：接口设计遵循 RESTful API 规范，并提供 OpenAPI 3.0 和 Swagger 2.0 格式的 API 文档；
- 部署难度低：实战项目可以快速部署。

## 快速开始

要求 Go 版本 >= 1.23.4。安装命令如下：

```bash
$ git clone https://github.com/onexstack/miniblog.git # 克隆项目
$ cd miniblog
$ go work init . # 初始化 Go 工作区
$ go work use .
$ make build BINS=mb-apiserver # 编译源码
$ _output/platforms/linux/amd64/mb-apiserver
$ curl http://127.0.0.1:5555/healthz # 调用健康检查接口，测试是否安装成功（HTTPS 协议）
{"timestamp":"2024-12-26 23:50:29"}
$ go run examples/client/health/main.go # 测试健康检查接口（gRPC 协议）
$ go run examples/client/user/main.go # 测试用户相关接口（gRPC 协议）
$ go run examples/client/post/main.go # 测试博客相关接口（gRPC 协议）
```

mb-apiserver 支持内存数据库和 MySQL 数据库，默认使用内存数据库启动。如果你想切换为 MySQL 数据库请按以下方式准备一个 MySQL 数据库：
- 您可以根据 [安装和配置 MariaDB 数据库](./docs/devel/zh-CN/mysql.md) 文档中的指引，安装并初始化一个 `miniblog` 数据库；
- 如果您有自己的数据库，请使用 `configs/miniblog.sql` 中的 SQL 初始化 miniblog 依赖的数据库及表，并更新 `configs/mb-apiserver.yaml` 文件中 `mysql` 配置项中的 `host`、`username`、`password`、`database`。

并修改 configs/mb-apiserver.yaml 文件中的 `enable-memory-store` 为 `false`。

---

## 工程化交付指南

### 一、项目启动方式

#### 1.1 本地源码启动

**方式一：使用 go run 直接运行**

```bash
# 使用默认配置文件启动
$ go run ./cmd/mb-apiserver

# 指定配置文件启动
$ go run ./cmd/mb-apiserver --config=configs/test-config.yaml
```

**方式二：编译后运行**

```bash
# 编译源码
$ make build BINS=mb-apiserver

# 运行编译后的二进制文件
$ _output/platforms/darwin/amd64/mb-apiserver --config=configs/test-config.yaml
```

#### 1.2 配置说明

mb-apiserver 支持 **配置文件** 和 **环境变量** 两种配置方式，优先级为：
`环境变量 > 配置文件 > 默认值`

**配置文件路径搜索顺序：**
1. 命令行 `--config` 参数指定的路径
2. `~/.miniblog/mb-apiserver.yaml`
3. 当前目录下的 `mb-apiserver.yaml`

### 二、配置注入方式

#### 2.1 配置文件方式

创建配置文件 `mb-apiserver.yaml`：

```yaml
# 服务器模式：grpc、gin、grpc-gateway
server-mode: grpc-gateway

# JWT 签发密钥
jwt-key: your-secret-key-at-least-6-chars

# JWT Token 过期时间
expiration: 2h

# 是否启用内存数据库（true: 内存/SQLite, false: MySQL）
enable-memory-store: true

# TLS 配置
tls:
  use-tls: false  # 生产环境建议设置为 true
  cert: /opt/miniblog/etc/cert/server.crt
  key: /opt/miniblog/etc/cert/server.key

# HTTP 服务器配置
http:
  addr: :5555

# gRPC 服务器配置
grpc:
  addr: :6666

# MySQL 数据库配置（enable-memory-store=false 时生效）
mysql:
  addr: mysql-host:3306
  username: miniblog
  password: miniblog1234
  database: miniblog
  max-idle-connections: 100
  max-open-connections: 100
  max-connection-life-time: 10s
  log-level: 4

# 日志配置
log:
  disable-caller: false
  disable-stacktrace: false
  level: info
  format: json
  output-paths: [stdout]
```

#### 2.2 环境变量方式

环境变量前缀为 `MINIBLOG`，配置项中的 `.` 和 `-` 替换为 `_`。

**环境变量映射规则示例：**

| 配置项 (YAML) | 环境变量 | 说明 |
|---------------|---------|------|
| `server-mode` | `MINIBLOG_SERVER_MODE` | 服务器模式 |
| `jwt-key` | `MINIBLOG_JWT_KEY` | JWT 密钥 |
| `enable-memory-store` | `MINIBLOG_ENABLE_MEMORY_STORE` | 内存数据库开关 |
| `mysql.addr` | `MINIBLOG_MYSQL_ADDR` | MySQL 地址 |
| `mysql.username` | `MINIBLOG_MYSQL_USERNAME` | MySQL 用户名 |
| `mysql.password` | `MINIBLOG_MYSQL_PASSWORD` | MySQL 密码 |
| `mysql.database` | `MINIBLOG_MYSQL_DATABASE` | MySQL 数据库名 |
| `http.addr` | `MINIBLOG_HTTP_ADDR` | HTTP 监听地址 |
| `grpc.addr` | `MINIBLOG_GRPC_ADDR` | gRPC 监听地址 |
| `tls.use-tls` | `MINIBLOG_TLS_USE_TLS` | 是否启用 TLS |
| `log.level` | `MINIBLOG_LOG_LEVEL` | 日志级别 |

**使用示例：**

```bash
# 使用环境变量覆盖配置
$ export MINIBLOG_SERVER_MODE=gin
$ export MINIBLOG_HTTP_ADDR=:8080
$ export MINIBLOG_LOG_LEVEL=debug
$ export MINIBLOG_ENABLE_MEMORY_STORE=true

$ go run ./cmd/mb-apiserver
```

**MySQL 连接示例：**

```bash
$ export MINIBLOG_ENABLE_MEMORY_STORE=false
$ export MINIBLOG_MYSQL_ADDR=127.0.0.1:3306
$ export MINIBLOG_MYSQL_USERNAME=root
$ export MINIBLOG_MYSQL_PASSWORD=your-password
$ export MINIBLOG_MYSQL_DATABASE=miniblog

$ go run ./cmd/mb-apiserver
```

### 三、Docker 镜像构建与运行

#### 3.1 构建镜像

项目提供了多阶段构建的 Dockerfile，支持直接从源码构建镜像。

```bash
# 在项目根目录下构建镜像
$ docker build -t mb-apiserver:latest -f build/docker/mb-apiserver/Dockerfile .
```

**构建参数说明：**
- `GO_VERSION`: Go 版本，默认 1.23
- 使用多阶段构建，最终镜像仅包含运行时必要文件

#### 3.2 运行容器

**方式一：使用内存数据库（快速测试）**

```bash
# 运行容器（内存数据库模式，无需 MySQL）
$ docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -e MINIBLOG_ENABLE_MEMORY_STORE=true \
  -e MINIBLOG_TLS_USE_TLS=false \
  mb-apiserver:latest
```

**方式二：使用 MySQL 数据库**

```bash
# 先启动 MySQL（可选，使用已有 MySQL 可跳过）
$ docker run -d \
  --name mysql \
  -e MYSQL_ROOT_PASSWORD=root1234 \
  -e MYSQL_DATABASE=miniblog \
  -e MYSQL_USER=miniblog \
  -e MYSQL_PASSWORD=miniblog1234 \
  -p 3306:3306 \
  mysql:8.0

# 初始化数据库（导入 configs/miniblog.sql）
$ docker exec -i mysql mysql -uroot -proot1234 miniblog < configs/miniblog.sql

# 运行 mb-apiserver 容器，连接 MySQL
$ docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -e MINIBLOG_ENABLE_MEMORY_STORE=false \
  -e MINIBLOG_MYSQL_ADDR=host.docker.internal:3306 \
  -e MINIBLOG_MYSQL_USERNAME=miniblog \
  -e MINIBLOG_MYSQL_PASSWORD=miniblog1234 \
  -e MINIBLOG_MYSQL_DATABASE=miniblog \
  -e MINIBLOG_TLS_USE_TLS=false \
  mb-apiserver:latest
```

**方式三：挂载自定义配置文件**

```bash
# 使用自定义配置文件
$ docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -v /path/to/your/config.yaml:/app/configs/mb-apiserver.yaml \
  mb-apiserver:latest
```

#### 3.3 容器管理命令

```bash
# 查看容器状态
$ docker ps -a

# 查看容器日志
$ docker logs mb-apiserver

# 实时查看日志
$ docker logs -f mb-apiserver

# 停止容器
$ docker stop mb-apiserver

# 启动已停止的容器
$ docker start mb-apiserver

# 删除容器
$ docker rm -f mb-apiserver

# 进入容器内部
$ docker exec -it mb-apiserver sh
```

### 四、接口验证示例

服务启动后，可通过以下方式验证接口。

#### 4.1 健康检查接口

```bash
# 检查服务是否存活
$ curl http://localhost:5555/healthz

# 预期输出
{"timestamp":"2026-04-24 15:30:00"}
```

#### 4.2 用户接口验证

**步骤 1：创建用户**

```bash
$ curl -s -X POST http://localhost:5555/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser001",
    "password": "TestPass123!",
    "nickname": "TestUser",
    "email": "testuser001@example.com",
    "phone": "13800138001"
  }'

# 预期输出
{"userID":"user-xxxxxx"}
```

**步骤 2：用户登录**

```bash
$ curl -s -X POST http://localhost:5555/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser001",
    "password": "TestPass123!"
  }'

# 预期输出（保存 token 用于后续请求）
{"token":"eyJhbGciOiJIUzI1NiIs...","expireAt":"..."}
```

**步骤 3：获取用户信息**

```bash
# 替换 <your-token> 为登录返回的 token，<user-id> 为创建用户返回的 userID
$ curl -s -H "Authorization: Bearer <your-token>" \
  http://localhost:5555/v1/users/<user-id>

# 预期输出
{
  "user": {
    "userID": "user-xxxxxx",
    "username": "testuser001",
    "nickname": "TestUser",
    "email": "testuser001@example.com",
    "phone": "13800138001",
    "createdAt": "...",
    "updatedAt": "..."
  }
}
```

#### 4.3 博客接口验证

**步骤 1：创建博客**

```bash
$ curl -s -X POST http://localhost:5555/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post. Welcome to miniblog!"
  }'

# 预期输出
{"postID":"post-xxxxxx"}
```

**步骤 2：获取博客详情**

```bash
# 替换 <post-id> 为创建博客返回的 postID
$ curl -s -H "Authorization: Bearer <your-token>" \
  http://localhost:5555/v1/posts/<post-id>

# 预期输出
{
  "post": {
    "postID": "post-xxxxxx",
    "userID": "user-xxxxxx",
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post. Welcome to miniblog!",
    "createdAt": "...",
    "updatedAt": "..."
  }
}
```

**步骤 3：获取博客列表**

```bash
$ curl -s -H "Authorization: Bearer <your-token>" \
  "http://localhost:5555/v1/posts?offset=0&limit=10"

# 预期输出
{
  "totalCount": 1,
  "posts": [
    {
      "postID": "post-xxxxxx",
      "userID": "user-xxxxxx",
      "title": "My First Blog Post",
      "content": "This is the content of my first blog post. Welcome to miniblog!",
      "createdAt": "...",
      "updatedAt": "..."
    }
  ]
}
```

#### 4.4 完整验证脚本

保存以下内容为 `test-api.sh` 并执行：

```bash
#!/bin/bash

BASE_URL="http://localhost:5555"

echo "=== 1. 健康检查 ==="
curl -s "${BASE_URL}/healthz"
echo -e "\n"

echo "=== 2. 创建用户 ==="
CREATE_USER_RESP=$(curl -s -X POST "${BASE_URL}/v1/users" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "demo_user_'$(date +%s)'",
    "password": "DemoPass123!",
    "nickname": "DemoUser",
    "email": "demo@example.com",
    "phone": "139'$(date +%s | cut -c1-8)'"
  }')
echo "${CREATE_USER_RESP}"
USER_ID=$(echo "${CREATE_USER_RESP}" | sed 's/.*"userID":"\([^"]*\)".*/\1/')
echo "UserID: ${USER_ID}"
echo ""

echo "=== 3. 用户登录 ==="
LOGIN_RESP=$(curl -s -X POST "${BASE_URL}/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "'$(echo "${CREATE_USER_RESP}" | sed 's/.*"username":"\([^"]*\)".*/\1/')'",
    "password": "DemoPass123!"
  }')
echo "${LOGIN_RESP}"
TOKEN=$(echo "${LOGIN_RESP}" | sed 's/.*"token":"\([^"]*\)".*/\1/')
echo "Token: ${TOKEN:0:50}..."
echo ""

echo "=== 4. 获取用户信息 ==="
curl -s -H "Authorization: Bearer ${TOKEN}" \
  "${BASE_URL}/v1/users/${USER_ID}"
echo -e "\n"

echo "=== 5. 创建博客 ==="
CREATE_POST_RESP=$(curl -s -X POST "${BASE_URL}/v1/posts" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${TOKEN}" \
  -d '{
    "title": "Demo Blog Post",
    "content": "This is a demo blog post created for API testing."
  }')
echo "${CREATE_POST_RESP}"
POST_ID=$(echo "${CREATE_POST_RESP}" | sed 's/.*"postID":"\([^"]*\)".*/\1/')
echo "PostID: ${POST_ID}"
echo ""

echo "=== 6. 获取博客详情 ==="
curl -s -H "Authorization: Bearer ${TOKEN}" \
  "${BASE_URL}/v1/posts/${POST_ID}"
echo -e "\n"

echo "=== 7. 验证完成 ==="
echo "所有接口测试通过！"
```

### 五、端口说明

| 端口 | 协议 | 说明 |
|------|------|------|
| 5555 | HTTP/gRPC-Gateway | HTTP 接口或 gRPC-Gateway 反向代理 |
| 6666 | gRPC | gRPC 原生接口 |

---

## Documentation

[用户手册](./docs/guide/zh-CN/README.md)、[开发手册](./docs/devel/zh-CN/README.md)

## Feedback

如果您有任何反馈，请通过 `colin404@foxmail.com` 与我联系。

## License

[MIT](https://choosealicense.com/licenses/mit/)
