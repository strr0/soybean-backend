# Soybean Admin Go - Docker 部署指南

本文档提供了使用 Docker 和 Docker Compose 部署 Soybean Admin Go 项目的详细说明。

## 前提条件

- 安装 [Docker](https://docs.docker.com/get-docker/)
- 安装 [Docker Compose](https://docs.docker.com/compose/install/)

## 快速开始

### 使用 Docker Compose 启动所有服务

```bash
# 在项目根目录下执行，先启动数据库和缓存
docker-compose up -d mysql redis

# 首次部署时导入初始化脚本
docker-compose exec -T mysql sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" soybean' < scripts/soybean.sql

# 构建并启动应用
docker-compose up -d --build app
```

后续更新应用时，只需重新执行最后一条命令。初始化脚本包含删表语句，请勿在已有生产数据的库中直接执行。

这将启动以下服务：
- MySQL 数据库 (端口: 13306)
- Redis 服务 (端口: 16379)
- Soybean Admin Go 应用 (端口: 8080)

### 查看日志

```bash
# 查看所有服务的日志
docker-compose logs -f

# 只查看应用的日志
docker-compose logs -f app
```

### 停止服务

```bash
docker-compose down
```

## 配置说明

### 数据持久化

- MySQL 数据存储在名为 `mysql_data` 的 Docker 卷中
- Redis 数据存储在名为 `redis_data` 的 Docker 卷中
- 应用日志存储在宿主机的 `./logs` 目录中

### 环境配置

项目使用 `config/settings.docker.yml` 作为 Docker 环境的配置文件，该文件在构建 Docker 镜像时会被复制到容器中的 `/app/config/settings.yml`，入口脚本会通过 `-c /app/config/settings.yml` 启动应用。

如需修改配置，请编辑 `config/settings.docker.yml` 文件，然后重新构建镜像：

```bash
docker-compose build app
docker-compose up -d app
```

## 自定义构建

如果需要单独构建应用镜像，可以执行：

```bash
docker build -t soybean-backend .
```

## 故障排除

### 数据库连接问题

如果应用无法连接到数据库，请检查：

1. MySQL 服务是否正常运行：`docker-compose ps mysql`
2. 数据库配置是否正确：检查 `config/settings.docker.yml` 中的数据库配置
3. 首次启动前是否已导入 `scripts/soybean.sql`

### Redis 连接问题

如果应用无法连接到 Redis，请检查：

1. Redis 服务是否正常运行：`docker-compose ps redis`
2. Redis 配置是否正确：检查 `config/settings.docker.yml` 中的 Redis 配置
