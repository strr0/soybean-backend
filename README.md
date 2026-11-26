# Soybean Admin Go

Soybean Admin Go 是 [Soybean Admin](https://github.com/soybeanjs/soybean-admin) 的 Go 后端实现，提供用户认证、RBAC 权限、菜单和前端路由管理等 API。

## 技术栈

- Go 1.26.10+
- Gin 1.12
- GORM 1.31.2 + MySQL
- Redis 7 / go-redis 9
- JWT v5
- YAML 配置
- testify 测试

## 项目结构

项目采用 `Router → Api → Service → Model` 分层，业务模块集中在 `app/admin`。

```text
├── cmd
│   └── server              # HTTP 服务入口、依赖初始化和服务启动
├── app
│   └── admin
│       ├── router          # 路由注册
│       ├── apis            # HTTP 参数绑定与响应
│       ├── service         # 业务逻辑与事务
│       │   ├── dto         # 请求 DTO
│       │   └── vo          # 响应 VO
│       └── models          # GORM 模型
├── common
│   ├── apis                # API 基类
│   ├── cache               # Redis 与 RBAC 缓存
│   ├── database            # 数据库连接与请求级 ORM
│   ├── dto                 # 通用分页
│   ├── jwt                 # JWT 生成、解析和用户上下文
│   ├── logger              # 日志初始化
│   ├── middleware          # 数据库上下文、JWT 与权限中间件
│   ├── models              # 通用模型字段
│   ├── password            # bcrypt 密码工具
│   ├── response            # 统一响应
│   ├── router              # Gin 引擎与 API 元数据收集
│   └── service             # Service 基类
├── config                  # YAML 配置定义、加载与配置文件
├── scripts                 # 数据库初始化脚本
└── test                    # SQLite 集成契约测试
```

## 数据响应

所有接口使用统一响应结构，HTTP 状态码为 200，业务状态通过 `code` 表示。

```json
{
  "code": "0000",
  "msg": "操作成功",
  "data": {}
}
```

分页接口的 `data` 结构为：

```json
{
  "current": 1,
  "size": 20,
  "total": 100,
  "records": []
}
```

## 快速开始

### 环境要求

- Go 1.26.10+
- MySQL 8
- Redis 7

### 配置

修改 `config/settings.yml`，设置应用、数据库、Redis、JWT 和日志配置。配置采用与 go-admin 一致的 `settings:` 结构，可通过 `-c` 或 `--config` 指定其他配置文件：

```bash
go run ./cmd/server -c config/settings.yml
# 或
go run ./cmd/server --config /path/to/settings.yml
```

不传配置参数时默认读取 `config/settings.yml`。`jwt.expiration` 的单位为小时。

数据库配置使用 go-admin 风格的 `driver` 和 `source`，当前支持 `mysql`；`source` 是完整的 MySQL DSN。`connMaxIdleTime` 与 `connMaxLifeTime` 的单位为秒，设为 `0` 时不额外限制。

### 初始化数据库

导入 `scripts/soybean.sql`。服务启动时会自动将已注册路由同步到 `sys_api` 表，并刷新 Redis RBAC 缓存。

### 运行

```bash
make run
# 或
go run ./cmd/server
```

默认监听 `:8080`，实际端口由 `settings.application.port` 决定。`make run` 支持通过 `CONFIG` 指定配置文件，例如 `make run CONFIG=config/settings.docker.yml`。

## 主要 API

以下路径均以 `/api/v1` 为前缀。

| 方法 | 路径 | 认证 |
|---|---|---|
| POST | `/auth/login` | 公开 |
| POST | `/auth/refreshToken` | 公开 |
| GET | `/auth/error` | 公开 |
| GET | `/auth/getUserInfo` | JWT |
| POST | `/auth/password` | JWT |
| GET | `/route/isRouteExist` | 公开 |
| GET | `/route/getConstantRoutes` | 公开 |
| GET | `/route/getUserRoutes` | JWT |
| GET | `/systemManage/getAllPages` | JWT |
| GET | `/systemManage/getMenuTree` | JWT |
| GET | `/systemManage/getAllButton` | JWT |
| GET | `/systemManage/getAllApi` | JWT |
| GET/POST/PUT/DELETE | `/systemManage/...` | JWT + API 权限 |

## 开发约定

- API 层只负责参数绑定、调用 Service 和返回响应，不直接操作数据库。
- Service 层通过 `common/service.Service.Orm` 使用请求级数据库连接，不引用 `gin.Context`。
- JWT 配置和 Redis 缓存在启动时注入，不在业务层读取全局变量。
- 新增路由集中在 `app/admin/router`，并保留现有路径、方法和权限标识。
- 新增模型放在 `app/admin/models`，请求和响应结构分别放在 `service/dto` 与 `service/vo`。

## 构建与测试

```bash
make build
make test
make vet
```

也可以直接执行：

```bash
go build -o soybean-backend ./cmd/server
go test ./...
go vet ./...
```

## Docker

Compose 会启动 MySQL、Redis 和应用。首次部署必须先启动 MySQL 并导入 `scripts/soybean.sql`，再启动应用；完整命令见 [README.docker.md](./README.docker.md)。

## 协议

[MIT](./LICENSE)
