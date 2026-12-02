# 04work —— 博客文章与评论系统（Go + Gin + GORM）

一个基于 **Gin** 框架和 **GORM** 的博客后端服务，提供用户注册/登录、文章的增删改查与分页查询、评论的创建与查询等功能，使用 **JWT** 做接口鉴权，使用 **MySQL** 持久化数据。

## 功能特性

- 用户模块：注册、登录（密码使用 bcrypt 加密，登录签发 JWT Token）
- 文章模块：创建、更新、删除、按 ID 查询、分页查询
- 评论模块：创建评论、按文章 ID 查询评论列表
- 统一响应结构与错误处理
- JWT 鉴权中间件、请求日志中间件
- GORM 自动迁移数据表

## 技术栈

| 组件 | 说明 |
| --- | --- |
| Go | 1.26.6 |
| Gin | Web 框架 |
| GORM | ORM 框架 |
| MySQL | 数据库 |
| golang-jwt/jwt/v5 | JWT 鉴权 |
| golang.org/x/crypto/bcrypt | 密码加密 |

## 项目结构

```
04work/
├── main.go                 # 程序入口：加载配置、连接数据库、注册路由
├── config/                 # 配置加载
├── handlers/               # HTTP 处理器（Controller 层）
├── middleware/             # 中间件（鉴权、日志）
├── model/                  # 数据模型与请求/响应结构体
├── services/               # 业务逻辑层
├── utils/                  # 工具包（响应、JWT、错误处理）
├── go.mod / go.sum         # Go 模块依赖
```

## 运行环境

- **操作系统**：macOS / Linux / Windows 均可
- **Go**：1.26.6（或更高版本）
- **MySQL**：5.7+ 或 8.0+（需要可用的 MySQL 实例）

## 配置说明

项目的配置目前采用**硬编码方式**（简化实现，未使用 Viper），位于 `config/config.go` 的 `Load()` 函数中。启动前请根据你的实际环境修改：

| 配置项 | 默认值 | 说明 |
| --- | --- | --- |
| `Server.Port` | `8081` | 服务监听端口 |
| `Server.Host` | `0.0.0.0` | 服务监听地址 |
| `Database.Host` | `localhost` | MySQL 地址 |
| `Database.Port` | `3307` | MySQL 端口 |
| `Database.Username` | `root` | MySQL 用户名 |
| `Database.Password` | `123456` | MySQL 密码 |
| `Database.DBName` | `mydb` | 数据库名 |
| `JWT.Secret` | `your-secret-key-change-in-production` | JWT 签名密钥 |

## 依赖安装

在项目根目录执行：

```bash
cd /Users/xiongjuzi/GolandProjects/GoAdvance/homework/04work
go mod download
```

或直接使用 `go mod tidy` 整理并下载全部依赖：

```bash
go mod tidy
```

主要依赖：

- `github.com/gin-gonic/gin`
- `github.com/golang-jwt/jwt/v5`
- `gorm.io/gorm` / `gorm.io/driver/mysql`
- `golang.org/x/crypto`（bcrypt）

## 启动方式

### 1. 准备数据库

确保 MySQL 已启动，并创建好数据库（默认库名为 `mydb`）：

```sql
CREATE DATABASE IF NOT EXISTS mydb DEFAULT CHARACTER SET utf8mb4;
```

> 程序启动时会通过 `db.AutoMigrate` 自动创建 `users`、`posts`、`comments` 三张表，无需手动建表。

### 2. 启动服务

```bash
go run main.go
```

启动成功后可看到 GORM 的连接日志与自动迁移日志，服务默认监听 `0.0.0.0:8081`。

健康检查：

```bash
curl http://localhost:8081/health
```

## API 接口

### 公开接口（无需鉴权）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/health` | 健康检查 |
| POST | `/api/v1/users/register` | 用户注册 |
| POST | `/api/v1/users/login` | 用户登录（返回 JWT Token） |

### 受保护接口（需要 JWT 鉴权）

以下接口需在请求头 `Authorization` 中携带登录返回的 Token（**直接携带 Token 本身，不加 `Bearer` 前缀**，见下方说明）。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/web/api/post/create` | 创建文章 |
| POST | `/web/api/post/queryPage` | 分页查询文章 |
| GET | `/web/api/post/queryById` | 按 ID 查询文章 |
| POST | `/web/api/post/update` | 更新文章 |
| POST | `/web/api/post/delete` | 删除文章 |
| POST | `/web/api/comm/create` | 创建评论 |
| POST | `/web/api/comm/queryList` | 按文章 ID 查询评论 |

### 请求示例

**注册用户**

```bash
curl -X POST http://localhost:8081/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"123456"}'
```

**登录**

```bash
curl -X POST http://localhost:8081/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"123456"}'
```

登录成功后返回 `token`，后续调用受保护接口时使用。

**创建文章**

```bash
curl -X POST http://localhost:8081/web/api/post/create \
  -H "Content-Type: application/json" \
  -H "Authorization: <你的token>" \
  -d '{"title":"我的第一篇博客","content":"Hello, World!"}'
```

> **鉴权说明**：当前 `middleware.Auth` 实现的 Token 提取逻辑为「按空格切分后取 `parts[0]`」，因此请在 `Authorization` 请求头中**直接填写 Token 本身**（如 `Authorization: eyJhbGciOi...`），不要加 `Bearer ` 前缀，否则会被判定为非法格式返回 401。

## 常见问题

- **数据库连接失败**：请确认 MySQL 已启动，且 `config/config.go` 中的主机、端口、账号、密码、库名与实际环境一致。
- **401 Unauthorized**：确认已登录获取 Token，并在受保护接口的 `Authorization` 头中直接携带 Token。
- **端口占用**：如需修改监听端口，请修改 `config/config.go` 中的 `Server.Port`。
