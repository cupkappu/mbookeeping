# mbookeeping 部署指南

## 快速部署

```bash
# 1. 构建并启动所有服务
docker-compose up -d --build

# 2. 查看服务状态
docker-compose ps

# 3. 查看日志
docker-compose logs -f

# 4. 停止所有服务
docker-compose down
```

## 服务端口

| 服务 | 端口 | 协议 |
|------|------|------|
| rate_service | 8080 / 50051 | REST + gRPC |
| journal_service | 8080 | GraphQL |
| identity_service | 8082 / 50052 | REST + gRPC |
| transaction_service | 50053 | gRPC |
| social_service | 8083 / 50054 | REST + gRPC |
| category_service | 8084 | REST |
| report_service | 8085 | REST |

## 基础设施

| 组件 | 端口 | 说明 |
|------|------|------|
| Redis | 6379 | 缓存 |
| ClickHouse | 8123 | 日志存储 |
| PostgreSQL | 5432 | 主数据库 |

## 环境变量

所有服务支持以下环境变量：

```bash
# 数据库配置
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=mbookeeping
DB_TABLE_PREFIX=service_  # 服务前缀

# gRPC 服务地址
JOURNAL_SERVICE_ADDR=journal_service:50051
RATE_SERVICE_ADDR=rate_service:50051
IDENTITY_SERVICE_ADDR=identity_service:50052
```

## 健康检查

```bash
# 检查所有服务健康状态
curl http://localhost:8080/health   # rate_service
curl http://localhost:8081/health   # journal_service
curl http://localhost:8082/health   # identity_service
curl http://localhost:8083/health   # social_service
curl http://localhost:8084/health   # category_service
curl http://localhost:8085/health   # report_service
```

## 数据持久化

```bash
# 备份 PostgreSQL
docker exec mbookeeping-postgres pg_dump -U postgres mbookeeping > backup.sql

# 备份 ClickHouse
docker exec mbookeeping-clickhouse clickhouse-client -q "SELECT * FROM journal_entries FORMAT CSVWithNames" > journal_backup.csv

# 备份 Redis
docker exec mbookeeping-redis redis-cli BGSAVE
docker cp mbookeeping-redis:/data/dump.rdb ./redis_backup.rdb
```

## 更新部署

```bash
# 拉取最新代码并重新部署
git pull
docker-compose down
docker-compose up -d --build
```

## 清理

```bash
# 停止服务并删除数据卷
docker-compose down -v

# 删除所有镜像
docker-compose down --rmi all
```
