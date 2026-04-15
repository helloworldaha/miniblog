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
- 部署难度低：实战项目可以快速部署，支持 Docker 容器化部署。

## 快速开始

### 方式一：源码编译运行

要求 Go 版本 >= 1.23.4。安装命令如下：

```bash
$ git clone https://github.com/onexstack/miniblog.git # 克隆项目
$ cd miniblog
$ go mod tidy # 下载依赖
$ go build -o mb-apiserver ./cmd/mb-apiserver # 编译源码
$ ./mb-apiserver # 启动服务
$ curl http://127.0.0.1:5555/healthz # 调用健康检查接口，测试是否安装成功
{"timestamp":"2024-12-26 23:50:29"}
```

### 方式二：Docker 容器化部署（推荐）

#### 1. 镜像构建

```bash
# 克隆项目
$ git clone https://github.com/onexstack/miniblog.git
$ cd miniblog

# 构建 Docker 镜像
$ docker build -t mb-apiserver:latest -f build/docker/mb-apiserver/Dockerfile .
```

#### 2. 启动容器

**使用默认配置启动（内存数据库模式）：**

```bash
$ docker run -d --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  mb-apiserver:latest
```

**使用环境变量覆盖配置：**

```bash
$ docker run -d --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -e MINIBLOG_LOG_LEVEL=debug \
  -e MINIBLOG_LOG_FORMAT=console \
  -e MINIBLOG_JWT_KEY=your-secret-key \
  mb-apiserver:latest
```

**使用自定义配置文件启动：**

```bash
$ docker run -d --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -v /path/to/your/config.yaml:/opt/miniblog/configs/mb-apiserver.yaml \
  mb-apiserver:latest
```

#### 3. 配置注入方式

mb-apiserver 支持以下配置注入方式（优先级从高到低）：

1. **命令行参数**：如 `--server-mode=gin`
2. **环境变量**：以 `MINIBLOG_` 为前缀，如 `MINIBLOG_SERVER_MODE=gin`
3. **配置文件**：默认读取 `/opt/miniblog/configs/mb-apiserver.yaml`

**支持的环境变量：**

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `MINIBLOG_SERVER_MODE` | 服务器模式（grpc/grpc-gateway/gin） | grpc-gateway |
| `MINIBLOG_JWT_KEY` | JWT 签发密钥 | Rtg8BPKNEf2mB4mgvKONGPZZQSaJWNLijxR42qRgq0iBb5 |
| `MINIBLOG_EXPIRATION` | JWT Token 过期时间 | 2h |
| `MINIBLOG_ENABLE_MEMORY_STORE` | 是否启用内存数据库 | true |
| `MINIBLOG_HTTP_ADDR` | HTTP 服务器监听地址 | :5555 |
| `MINIBLOG_GRPC_ADDR` | gRPC 服务器监听地址 | :6666 |
| `MINIBLOG_LOG_LEVEL` | 日志级别（debug/info/warn/error） | info |
| `MINIBLOG_LOG_FORMAT` | 日志格式（json/console） | json |
| `MINIBLOG_MYSQL_ADDR` | MySQL 地址 | 127.0.0.1 |
| `MINIBLOG_MYSQL_USERNAME` | MySQL 用户名 | miniblog |
| `MINIBLOG_MYSQL_PASSWORD` | MySQL 密码 | miniblog1234 |
| `MINIBLOG_MYSQL_DATABASE` | MySQL 数据库名 | miniblog |

#### 4. 接口验证示例

**健康检查：**

```bash
$ curl http://localhost:5555/healthz
{"timestamp":"2026-04-16 01:48:28"}
```

**用户注册：**

```bash
$ curl -X POST http://localhost:5555/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "testpass123",
    "nickname": "Test User",
    "email": "test@example.com",
    "phone": "13800138000"
  }'
{"userID":"user-rub0cp"}
```

**用户登录：**

```bash
$ curl -X POST http://localhost:5555/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "testpass123"
  }'
{"token":"eyJhbGciOiJIUzI1NiIs...","expireAt":"2026-04-15T19:48:36Z"}
```

**创建博客：**

```bash
$ curl -X POST http://localhost:5555/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "My First Post",
    "content": "This is the content of my first blog post."
  }'
{"postID":"post-ahfue9"}
```

**获取博客列表：**

```bash
$ curl "http://localhost:5555/v1/posts?userID=user-rub0cp" \
  -H "Authorization: Bearer <your-token>"
{"totalCount":"1","posts":[{"postID":"post-ahfue9",...}]}
```

### 方式三：连接 MySQL 数据库

mb-apiserver 支持内存数据库和 MySQL 数据库，默认使用内存数据库启动。如果你想切换为 MySQL 数据库请按以下方式准备一个 MySQL 数据库：
- 您可以根据 [安装和配置 MariaDB 数据库](./docs/devel/zh-CN/mysql.md) 文档中的指引，安装并初始化一个 `miniblog` 数据库；
- 如果您有自己的数据库，请使用 `configs/miniblog.sql` 中的 SQL 初始化 miniblog 依赖的数据库及表。

**使用 MySQL 启动容器：**

```bash
$ docker run -d --name mb-apiserver \
  -p 5555:5555 \
  -e MINIBLOG_ENABLE_MEMORY_STORE=false \
  -e MINIBLOG_MYSQL_ADDR=your-mysql-host:3306 \
  -e MINIBLOG_MYSQL_USERNAME=miniblog \
  -e MINIBLOG_MYSQL_PASSWORD=miniblog1234 \
  -e MINIBLOG_MYSQL_DATABASE=miniblog \
  mb-apiserver:latest
```

## 项目结构

```
miniblog/
├── api/                    # API 定义（OpenAPI/Swagger）
├── build/                  # 构建相关文件
│   └── docker/             # Dockerfile
├── cmd/                    # 应用程序入口
│   └── mb-apiserver/       # API 服务器主程序
├── configs/                # 配置文件
├── deployments/            # Kubernetes 部署文件
├── docs/                   # 文档
├── examples/               # 示例代码
├── internal/               # 内部代码
│   ├── apiserver/          # API 服务器实现
│   └── pkg/                # 内部共享包
├── pkg/                    # 公共包
├── scripts/                # 脚本文件
└── third_party/            # 第三方 protobuf 定义
```

## API 接口列表

### 健康检查
- `GET /healthz` - 服务健康检查

### 用户管理
- `POST /v1/users` - 创建用户（无需认证）
- `POST /login` - 用户登录（无需认证）
- `PUT /refresh-token` - 刷新 Token
- `GET /v1/users` - 获取用户列表
- `GET /v1/users/:userID` - 获取用户详情
- `PUT /v1/users/:userID` - 更新用户信息
- `PUT /v1/users/:userID/change-password` - 修改密码
- `DELETE /v1/users/:userID` - 删除用户

### 博客管理
- `POST /v1/posts` - 创建博客
- `GET /v1/posts` - 获取博客列表
- `GET /v1/posts/:postID` - 获取博客详情
- `PUT /v1/posts/:postID` - 更新博客
- `DELETE /v1/posts` - 删除博客

## Documentation

[用户手册](./docs/guide/zh-CN/README.md)、[开发手册](./docs/devel/zh-CN/README.md)

## Feedback

如果您有任何反馈，请通过 `colin404@foxmail.com` 与我联系。

## License

[MIT](https://choosealicense.com/licenses/mit/)
