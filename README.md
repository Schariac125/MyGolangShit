# Lab3

一个基于 Go、Hertz、GORM、MySQL 和 Redis 实现的备忘录后端服务。

项目提供用户注册、登录、登出、JWT 鉴权，以及备忘录的创建、更新、查询、删除和按状态批量删除能力。所有备忘录数据都按当前登录用户隔离，避免跨用户访问和误删。登出后，当前 JWT 会被加入 Redis 黑名单并立即失效。项目还为第一页的备忘录列表提供了基于 Redis 的轻量缓存。

## 功能特性

- 用户注册、登录与登出
- 基于 JWT 的接口鉴权
- 基于 Redis 的 JWT 黑名单失效控制
- 备忘录创建、更新、分页查询、单条删除、批量删除
- 支持按状态、关键词、时间范围筛选备忘录
- 为第一页、无关键词、无时间筛选的备忘录列表提供 Redis 缓存
- 使用 GORM 自动迁移 `users` 和 `memos` 表
- 基于 Hertz 路由和 Thrift IDL 生成接口模型
- 内置一个简单前端测试页：`/` 或 `/frontend`

## 技术栈

- Go
- Hertz
- GORM
- MySQL
- Redis
- Viper
- JWT
- Thrift IDL

## 项目结构

```text
lab3/
|-- biz/                   # handler、路由、生成的请求/响应模型
|-- docs/                  # 项目文档与调试页面
|   |-- API.md             # API 接口文档
|   `-- frontend.html      # 前端测试页
|-- idl/                   # Thrift IDL 定义
|   `-- memo.thrift
|-- internal/
|   |-- config/            # 配置加载、数据库初始化
|   |-- entity/            # 数据库实体
|   |-- repository/        # 数据访问层
|   `-- service/           # 业务逻辑层
|-- pkg/
|   |-- global/            # 全局共享对象
|   |-- middlewares/       # JWT 中间件
|   `-- redis/             # Redis 初始化
|-- main.go                # 服务入口
|-- router.go              # 初始化配置、服务依赖注入、自定义路由
|-- router_gen.go          # Hertz 生成路由入口
|-- go.mod
`-- README.md
```

## 环境要求

- Go 1.25+
- MySQL 5.7+ 或 8.0+
- Redis 6+

## 快速开始

### 1. 安装依赖

项目使用 Go Modules，首次运行前执行：

```bash
go mod tidy
```

### 2. 准备数据库

先在 MySQL 中创建数据库，例如：

```sql
CREATE DATABASE lab3 DEFAULT CHARACTER SET utf8mb4;
```

### 3. 准备 Redis

本地默认使用：

```text
127.0.0.1:6379
```

如果你使用了密码或其他数据库编号，请在配置文件里修改。

### 4. 配置应用

将配置模板复制为正式配置文件：

```bash
cp internal/config/config.example.yaml internal/config/config.yaml
```

Windows PowerShell 可用：

```powershell
Copy-Item internal\config\config.example.yaml internal\config\config.yaml
```

然后根据你的环境修改 `internal/config/config.yaml`。

示例配置：

```yaml
app:
  name: lab3
  port: ":8888"

database:
  dsn: "root:your_password@tcp(127.0.0.1:3306)/lab3?charset=utf8mb4&parseTime=True&loc=Local"
  MaxIdleConns: 10
  MaxOpenConns: 100

jwt:
  secret: "your-jwt-secret-key"
  expireH: 24

redis:
  addr: "127.0.0.1:6379"
  password: ""
  db: 0
```

### 5. 启动服务

```bash
go run .
```

服务默认监听：

```text
http://localhost:8888
```

### 6. 打开前端测试页

浏览器访问：

```text
http://localhost:8888/
```

也可以访问：

```text
http://localhost:8888/frontend
```

## 配置说明

程序启动时会读取固定路径的配置文件：

- `internal/config/config.yaml`

配置项说明：

| 字段 | 说明 |
|------|------|
| `app.name` | 应用名称 |
| `app.port` | 服务监听地址，例如 `:8888` |
| `database.dsn` | MySQL 连接串 |
| `database.MaxIdleConns` | 最大空闲连接数 |
| `database.MaxOpenConns` | 最大打开连接数 |
| `jwt.secret` | JWT 签名密钥 |
| `jwt.expireH` | Token 过期时间，单位小时 |
| `redis.addr` | Redis 地址，例如 `127.0.0.1:6379` |
| `redis.password` | Redis 密码 |
| `redis.db` | Redis 数据库编号 |

## 运行机制说明

- 服务启动时会先加载 `internal/config/config.yaml`
- 配置加载完成后初始化 MySQL 和 Redis 连接
- 程序会自动执行数据库迁移，创建或更新 `users`、`memos` 表
- JWT 密钥和过期时间会在启动时注入鉴权中间件
- JWT 在签发时会带唯一 `jti`
- 登出时，当前 token 的 `jti` 会写入 Redis 黑名单，TTL 与 token 剩余有效期一致
- 备忘录列表缓存只作用于：第一页、无关键词、无时间范围筛选的查询
- 备忘录新增、更新、删除、批量删除后，会清理当前用户的列表缓存
- 备忘录相关接口以及 `/api/logout` 都必须携带 `Authorization: Bearer <token>`

## 主要接口

| 模块 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 健康检查 | `GET` | `/ping` | 服务探活 |
| 用户 | `POST` | `/api/register` | 用户注册 |
| 用户 | `POST` | `/api/login` | 用户登录 |
| 用户 | `POST` | `/api/logout` | 用户登出，并使当前 token 失效 |
| 备忘录 | `POST` | `/api/memos` | 创建备忘录 |
| 备忘录 | `PUT` | `/api/memos/:id` | 更新备忘录 |
| 备忘录 | `GET` | `/api/memos` | 查询备忘录列表 |
| 备忘录 | `DELETE` | `/api/memos/:id` | 删除单条备忘录 |
| 备忘录 | `DELETE` | `/api/memos` | 按状态批量删除 |

完整接口说明见 [docs/API.md](/D:/w2Go/lab3/docs/API.md)。

## 数据隔离与安全

- 除注册和登录外，所有备忘录接口都需要 JWT 认证
- 备忘录查询只返回当前登录用户自己的数据
- 更新、删除和批量删除操作都只允许作用于当前用户的数据
- 登出后，当前 token 会进入 Redis 黑名单，后续再次访问会返回 `401`
- `internal/config/config.yaml` 包含敏感信息，已加入 `.gitignore`

## 已验证行为

我已经做过一轮本地联调，验证通过的链路包括：

- `GET /ping`
- `POST /api/register`
- `POST /api/login`
- 使用登录 token 访问 `GET /api/memos?page=1&pageSize=5`，在 `status` 为空时正常返回
- `POST /api/memos` 创建备忘录后，再次查询第一页列表，`memos` 和 `total` 正确更新
- 连续两次访问 `GET /api/memos?status=pending&page=1&pageSize=5`，结果稳定可用
- `PUT /api/memos/:id` 更新备忘录后，再次查询第一页列表，能拿到更新后的标题，说明缓存失效正常
- `POST /api/logout`
- 使用同一个 token 再次访问 `GET /api/memos`，返回 `401` 且提示“令牌已失效”

## 开发说明

### IDL 文件

接口模型和部分路由由 `idl/memo.thrift` 生成，文件位置：

- [idl/memo.thrift](/D:/w2Go/lab3/idl/memo.thrift)

如果你修改了 IDL，需要重新生成对应代码。

### 文档位置

- API 文档：[docs/API.md](/D:/w2Go/lab3/docs/API.md)
- 配置模板：[internal/config/config.example.yaml](/D:/w2Go/lab3/internal/config/config.example.yaml)
- 前端测试页：[docs/frontend.html](/D:/w2Go/lab3/docs/frontend.html)

## 测试

可以使用下面的命令做基础编译检查：

```bash
go test ./...
```

如果当前环境的默认 Go 缓存目录没有写权限，可以临时指定工作区内缓存目录，例如：

```powershell
$env:GOCACHE='D:\w2Go\lab3\.gocache'; go test ./...
```

## 后续可改进项

- 为 JWT 黑名单补充自动化测试
- 为缓存命中与失效补充自动化测试
- 增加刷新 token 和统一登录态控制
- 统一错误码和错误响应格式
- 为注册、登录和备忘录接口增加参数校验规则
- 为 README 增加 curl 调用示例
