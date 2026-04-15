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

## Docker 部署

### 镜像构建

在项目根目录下执行以下命令构建 Docker 镜像：

```bash
# 构建镜像
docker build -f build/docker/mb-apiserver/Dockerfile -t miniblog/mb-apiserver:latest .

# 查看镜像
docker images | grep mb-apiserver
```

### 启动容器

#### 方式一：使用默认配置（内存数据库）

```bash
# 启动容器
docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  miniblog/mb-apiserver:latest

# 查看日志
docker logs -f mb-apiserver
```

#### 方式二：使用环境变量覆盖配置

支持通过环境变量覆盖配置项，环境变量前缀为 `MINIBLOG`，配置项中的 `.` 和 `-` 需要替换为 `_`：

```bash
# 使用环境变量启动（连接 MySQL 数据库）
docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -e MINIBLOG_SERVER_MODE=gin \
  -e MINIBLOG_JWT_KEY=your-secret-key-at-least-6-chars \
  -e MINIBLOG_ENABLE_MEMORY_STORE=false \
  -e MINIBLOG_MYSQL_ADDR=mysql:3306 \
  -e MINIBLOG_MYSQL_USERNAME=miniblog \
  -e MINIBLOG_MYSQL_PASSWORD=miniblog1234 \
  -e MINIBLOG_MYSQL_DATABASE=miniblog \
  miniblog/mb-apiserver:latest
```

#### 方式三：挂载自定义配置文件

```bash
# 挂载自定义配置文件
docker run -d \
  --name mb-apiserver \
  -p 5555:5555 \
  -p 6666:6666 \
  -v /path/to/your/mb-apiserver.yaml:/opt/miniblog/etc/mb-apiserver.yaml \
  miniblog/mb-apiserver:latest
```

### 配置注入方式

mb-apiserver 支持以下三种配置方式，优先级从高到低：

1. **命令行参数**：直接通过命令行参数传递配置
2. **环境变量**：以 `MINIBLOG_` 为前缀的环境变量
3. **配置文件**：YAML 格式的配置文件

#### 环境变量映射规则

| 配置文件项 | 环境变量 |
|-----------|---------|
| `server-mode` | `MINIBLOG_SERVER_MODE` |
| `jwt-key` | `MINIBLOG_JWT_KEY` |
| `expiration` | `MINIBLOG_EXPIRATION` |
| `enable-memory-store` | `MINIBLOG_ENABLE_MEMORY_STORE` |
| `http.addr` | `MINIBLOG_HTTP_ADDR` |
| `grpc.addr` | `MINIBLOG_GRPC_ADDR` |
| `mysql.addr` | `MINIBLOG_MYSQL_ADDR` |
| `mysql.username` | `MINIBLOG_MYSQL_USERNAME` |
| `mysql.password` | `MINIBLOG_MYSQL_PASSWORD` |
| `mysql.database` | `MINIBLOG_MYSQL_DATABASE` |

### 接口验证

容器启动后，可通过以下方式验证服务是否正常运行：

#### 1. 健康检查接口

```bash
# 健康检查
curl http://localhost:5555/healthz
# 预期返回：{"status":"Healthy","timestamp":"2024-12-26 23:50:29"}
```

#### 2. 用户接口验证

```bash
# 创建用户
curl -X POST http://localhost:5555/v1/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"test123456","nickname":"测试用户","email":"test@example.com"}'

# 用户登录（获取 Token）
curl -X POST http://localhost:5555/login \
  -H "Content-Type: application/json" \
  -d '{"username":"root","password":"miniblog1234"}'
# 返回示例：{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}

# 获取用户列表（需要认证）
curl http://localhost:5555/v1/users \
  -H "Authorization: Bearer <your-token>"

# 获取用户详情（需要认证）
curl http://localhost:5555/v1/users/<userID> \
  -H "Authorization: Bearer <your-token>"
```

#### 3. 博客接口验证

```bash
# 创建博客（需要认证）
curl -X POST http://localhost:5555/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"title":"我的第一篇博客","content":"这是博客内容"}'

# 获取博客列表（需要认证）
curl http://localhost:5555/v1/posts \
  -H "Authorization: Bearer <your-token>"

# 获取博客详情（需要认证）
curl http://localhost:5555/v1/posts/<postID> \
  -H "Authorization: Bearer <your-token>"

# 更新博客（需要认证）
curl -X PUT http://localhost:5555/v1/posts/<postID> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"title":"更新后的标题","content":"更新后的内容"}'

# 删除博客（需要认证）
curl -X DELETE http://localhost:5555/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"postIDs":["<postID>"]}'
```

### 默认用户

系统默认创建了一个管理员用户：

| 字段 | 值 |
|-----|-----|
| 用户名 | `root` |
| 密码 | `miniblog1234` |
| 用户ID | `user-000000` |

### 容器管理

```bash
# 停止容器
docker stop mb-apiserver

# 启动容器
docker start mb-apiserver

# 重启容器
docker restart mb-apiserver

# 删除容器
docker rm -f mb-apiserver

# 进入容器
docker exec -it mb-apiserver /bin/bash
```

---

## Documentation

[用户手册](./docs/guide/zh-CN/README.md)、[开发手册](./docs/devel/zh-CN/README.md)

## Feedback

如果您有任何反馈，请通过 `colin404@foxmail.com` 与我联系。

## License

[MIT](https://choosealicense.com/licenses/mit/)
