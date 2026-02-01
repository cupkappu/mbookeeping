# P1-2: category_service 架构问题修复计划

## 1. 现状调研

### 1.1 当前状态
| 项目 | 声明 | 实际 |
|------|------|------|
| REST API | :8080 | ✅ 存在 |
| gRPC | :50055 | ❌ api/ 目录不存在 |
| 数据库 | PostgreSQL | ✅ 正常 |

### 1.2 已完成组件
- ✅ `internal/api/rest/handler.go` - REST handler
- ✅ `internal/service/category.go` - 服务层
- ✅ `internal/repository/category.go` - 数据访问层
- ✅ `cmd/server/main.go` - 服务入口

### 1.3 参考实现
- `transaction_service/api/proto/transaction/` - 完整的 proto 定义

## 2. 方案分析

### 方案 A: 只保留 REST（推荐）
**优点:**
- 开发量小（0.5-1 天）
- 与 report_service 架构一致
- 符合当前代码完成度

**缺点:**
- 与 AGENTS.md 声明不符
- 未来添加 gRPC 需要额外工作

### 方案 B: 添加 gRPC 支持
**优点:**
- 完全符合 AGENTS.md
- 服务间通信更高效
- 与其他服务架构一致

**缺点:**
- 开发量大（3-5 天）
- 需要创建 proto 文件
- 需要实现 gRPC handler

## 3. 推荐方案

**方案 A: 只保留 REST**

理由:
1. REST 实现完整，gRPC 未实现
2. 与 report_service 保持一致
3. 可快速修复 AGENTS.md 声明

## 4. 实施步骤

| 步骤 | 内容 | 时间 |
|------|------|------|
| 1 | 更新 AGENTS.md 移除 gRPC 端口 50055 | 10 分钟 |
| 2 | 更新 category_service/AGENTS.md | 10 分钟 |
| 3 | 验证 REST API 完整可用 | 30 分钟 |
| 4 | 添加缺失的 E2E 测试 | 2 小时 |

## 5. 需要修改的文件

- `AGENTS.md` - 移除 gRPC 端口 50055
- `category_service/AGENTS.md` - 更新协议声明

## 6. 时间估算

**总计: 3-4 小时**
