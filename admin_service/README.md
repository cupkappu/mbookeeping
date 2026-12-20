# Admin Service

集中式用户管理、RBAC权限控制、审计日志、系统配置和多租户管理服务。

## 目录结构

```
admin_service/
├── cmd/
│   ├── server/main.go          # 应用入口
│   └── migrate/main.go         # 数据库迁移工具
├── api/
│   └── proto/admin/            # gRPC 协议定义
├── internal/
│   ├── api/
│   │   ├── rest/               # REST API 处理
│   │   └── grpchandler/        # gRPC 处理器
│   ├── models/                 # 数据模型
│   ├── repository/             # 数据访问层
│   ├── service/                # 业务逻辑
│   └── middleware/             # 中间件
├── configs/
│   ├── config.go               # 配置加载器
│   └── config.yaml             # 配置文件
├── migrations/                 # 数据库迁移
├── tests/
│   └── e2e/                    # 端到端测试
├── docker-compose.dev.yaml     # 开发环境 Docker 配置
├── Makefile                    # 构建脚本
└── go.mod                      # Go 模块定义
```

## 快速开始

### 1. 启动依赖服务

```bash
docker-compose -f docker-compose.dev.yaml up -d
```

### 2. 运行数据库迁移

```bash
make migrate
```

### 3. 启动服务

```bash
make run
```

服务将在以下端口启动：
- HTTP: `:8080`
- gRPC: `:50056`

## 配置

配置文件位于 `configs/config.yaml`：

```yaml
database:
  host: "localhost"
  port: 5437
  user: "postgres"
  password: "postgres"
  name: "admin_service"
  sslmode: "disable"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

http:
  port: 8080

grpc:
  port: 50056
```

## API 端点

### 角色管理

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/admin/roles` | 获取角色列表 |
| POST | `/api/v1/admin/roles` | 创建角色 |
| GET | `/api/v1/admin/roles/{id}` | 获取角色详情 |
| PUT | `/api/v1/admin/roles/{id}` | 更新角色 |
| DELETE | `/api/v1/admin/roles/{id}` | 删除角色 |
| POST | `/api/v1/admin/roles/{id}/permissions` | 分配权限 |

### 租户管理

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/admin/tenants` | 获取租户列表 |
| POST | `/api/v1/admin/tenants` | 创建租户 |
| GET | `/api/v1/admin/tenants/{id}` | 获取租户详情 |
| PUT | `/api/v1/admin/tenants/{id}` | 更新租户 |
| PUT | `/api/v1/admin/tenants/{id}/status` | 更改租户状态 |
| PUT | `/api/v1/admin/tenants/{id}/plan` | 更改租户套餐 |

### 审计日志

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/admin/audit-logs` | 获取审计日志 |

### 用户管理

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/admin/users` | 获取用户列表 |
| PUT | `/api/v1/admin/users/{id}/role` | 更改用户角色 |
| PUT | `/api/v1/admin/users/{id}/status` | 更改用户状态 |

## Makefile 命令

```bash
make build       # 构建服务
make run         # 运行服务
make test        # 运行单元测试
make test-e2e    # 运行 E2E 测试
make migrate     # 运行数据库迁移
make clean       # 清理构建产物
make deps        # 下载依赖
make proto       # 生成 gRPC 代码
make help        # 显示帮助信息
```

## 测试

```bash
# 运行所有测试
./run_tests.sh

# 或在服务目录中运行
cd admin_service
make test
make test-e2e
```

## 许可证

本项目自有代码采用 [MITNC-1.0](../LICENSE) 许可 — © 2026 cupkappu。
第三方组件见 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)。
