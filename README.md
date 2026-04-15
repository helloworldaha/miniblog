# miniblog 项目

## 项目介绍

**小而美的 Go 实战项目，入门但不简单。**

miniblog（微博客） 是一个 Go 语言入门项目，用来完成用户注册、博客创建等业务功能。miniblog 入门但不简单：

- **入门：** 适用于刚学习完 Go 基础语法，零项目开发经验的 Go 开发者；
- **不简单：** 本项目来自于一线企业的大型线上项目，项目本身是一个企业级的项目，学习完之后，完全可以用来作为企业级项目的开发脚手架。

miniblog 实现了以下 2 类功能：
- **用户管理：** 支持用户注册、用户登录、获取用户列表、获取用户详情、更新用户信息、修改用户密码等操作；
- **博客管理：** 支持创建博客、获取博客列表、获取博客详情、更新博客内容、删除博客等操作；
- **健康检查：** 提供 `/healthz` 接口用于服务存活探测。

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
- 配置管理：支持配置文件和环境变量两种配置方式，便于容器化部署；
- 容器化支持：提供 Dockerfile 支持基于源码构建镜像，实现工程化交付。

## 快速开始

### 1. 源码启动

要求 Go 版本 >= 1.23.4。安装命令如下：

```bash
$ git clone https://github.com/onexstack/miniblog.git # 克隆项目
$ cd miniblog
$ go work init . # 初始化 Go 工作区
$ go work use .
$ make build BINS=mb-apiserver # 编译源码
$ _output/platforms/linux/amd64/mb-apiserver -c configs/mb-apiserver.yaml
```

### 2. Docker 镜像构建与运行

#### 构建镜像

```bash
# 步骤1：在项目根目录编译 Linux 版本二进制（MacOS 需要跨平台编译）
$ CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o mb-apiserver-linux ./cmd/mb-apiserver/main.go

# 步骤2：构建 Docker 镜像
$ docker build -f build/docker/mb-apiserver/Dockerfile -t mb-apiserver:latest .
```

#### 启动容器

```bash
# 使用默认配置（内存数据库模式）启动
$ docker run -d --name mb-apiserver -p 5555:5555 -p 6666:6666 mb-apiserver:latest
```

### 3. 配置管理

#### 配置文件方式

容器内默认配置文件路径：`/opt/miniblog/etc/mb-apiserver.yaml`

可以通过挂载自定义配置文件：

```bash
$ docker run -d --name mb-apiserver -p 5555:5555 \
  -v /path/to/your/mb-apiserver.yaml:/opt/miniblog/etc/mb-apiserver.yaml \
  mb-apiserver:latest
```

#### 环境变量方式

支持通过环境变量覆盖配置项，环境变量前缀为 `MINIBLOG`，配置项中的 `.` 和 `-` 替换为 `_`：

| 配置项 | 环境变量 | 说明 |
|--------|----------|------|
| server-mode | MINIBLOG_SERVER_MODE | 服务器模式：grpc-gateway/grpc/gin |
| jwt-key | MINIBLOG_JWT_KEY | JWT 签名密钥 |
| enable-memory-store | MINIBLOG_ENABLE_MEMORY_STORE | 是否启用内存数据库 |
| mysql.addr | MINIBLOG_MYSQL_ADDR | MySQL 地址 |
| mysql.username | MINIBLOG_MYSQL_USERNAME | MySQL 用户名 |
| mysql.password | MINIBLOG_MYSQL_PASSWORD | MySQL 密码 |
| mysql.database | MINIBLOG_MYSQL_DATABASE | MySQL 数据库名 |
| http.addr | MINIBLOG_HTTP_ADDR | HTTP 监听地址 |
| grpc.addr | MINIBLOG_GRPC_ADDR | gRPC 监听地址 |

环境变量启动示例：

```bash
$ docker run -d --name mb-apiserver -p 5555:5555 \
  -e MINIBLOG_SERVER_MODE=grpc-gateway \
  -e MINIBLOG_JWT_KEY=your-secret-key \
  -e MINIBLOG_ENABLE_MEMORY_STORE=true \
  mb-apiserver:latest
```

#### MySQL 数据库模式

如需使用 MySQL 数据库，按以下步骤操作：

1. 使用 `configs/miniblog.sql` 初始化数据库表结构
2. 关闭内存数据库模式，配置 MySQL 连接：

```bash
$ docker run -d --name mb-apiserver -p 5555:5555 \
  -e MINIBLOG_ENABLE_MEMORY_STORE=false \
  -e MINIBLOG_MYSQL_ADDR=mysql-host:3306 \
  -e MINIBLOG_MYSQL_USERNAME=miniblog \
  -e MINIBLOG_MYSQL_PASSWORD=miniblog1234 \
  -e MINIBLOG_MYSQL_DATABASE=miniblog \
  mb-apiserver:latest
```

### 4. 接口验证示例

#### 健康检查接口

```bash
$ curl http://127.0.0.1:5555/healthz

# 响应示例：
# {"status":"Healthy","timestamp":"2024-12-26 23:50:29"}
```

#### 用户接口 - 创建用户

```bash
$ curl -X POST http://127.0.0.1:5555/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "Test@123456",
    "nickname": "测试用户",
    "email": "test@example.com",
    "phone": "13800138000"
  }'
```

#### 用户接口 - 用户登录

```bash
$ curl -X POST http://127.0.0.1:5555/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "Test@123456"
  }'

# 响应中会包含 token，后续接口需要携带此 token
```

#### 博客接口 - 创建博客（需要先登录获取 token）

```bash
$ curl -X POST http://127.0.0.1:5555/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "我的第一篇博客",
    "content": "这是博客的正文内容..."
  }'
```

#### 博客接口 - 查询博客列表

```bash
$ curl http://127.0.0.1:5555/v1/posts \
  -H "Authorization: Bearer <your-token>"
```

## Documentation

[用户手册](./docs/guide/zh-CN/README.md)、[开发手册](./docs/devel/zh-CN/README.md)

## Feedback

如果您有任何反馈，请通过 `colin404@foxmail.com` 与我联系。

## License

[MIT](https://choosealicense.com/licenses/mit/)
