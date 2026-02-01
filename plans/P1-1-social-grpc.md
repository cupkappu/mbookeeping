# Agent P1-1: Social Service gRPC 实现决策

**创建日期:** 2026-02-01
**状态:** 待决策
**优先级:** P1-1

---

## 1. 现状调研

### 1.1 问题描述

| 项目 | AGENTS.md 声明 | 实际状态 | 差异 |
|------|---------------|---------|------|
| gRPC 端口 | 50054 | 50051 | 端口不一致 |
| proto 源文件 | 应存在 | **不存在** | 严重问题 |
| gRPC handler | 应存在 | 已实现 | 正常 |
| REST handler | 应存在 | 仅存根 | 异常 |

### 1.2 代码结构分析

#### 1.2.1 Proto 文件状态

```
api/proto/
└── social/
    ├── social.pb.go          # 已生成 ✓
    ├── social_grpc.pb.go     # 已生成 ✓
    └── social.proto          # ❌ 不存在
```

**关键发现:**
- `.pb.go` 文件已存在且完整（由 grep 确认包含所有必要代码）
- `.proto` 源文件缺失，无法重新生成或修改 protobuf
- gRPC handler 引用了不存在的 proto 包，但代码能编译（因为 .pb.go 存在）

#### 1.2.2 gRPC Handler 实现状态

**文件:** `internal/api/grpchandler/social_server.go`

实现的方法：
- `AddFriend` - 好友添加
- `AcceptFriend` - 接受好友请求
- `ListFriends` - 列出好友
- `RemoveFriend` - 删除好友
- `CreateAASplitGroup` - 创建 AA 分账群组
- `GetAASplitGroup` - 获取 AA 分账群组
- `ListAASplitGroups` - 列出 AA 分账群组
- `AddAASplitMember` - 添加 AA 分账成员
- `ListAASplitMembers` - 列出 AA 分账成员

**评估:** gRPC handler 已完整实现，状态良好。

#### 1.2.3 REST Handler 实现状态

**文件:** `internal/api/rest/handler.go`

```go
func (h *Handler) AddFriend(w http.ResponseWriter, r *http.Request) {
    h.writeJSON(w, http.StatusOK, map[string]string{
        "message": "Use gRPC endpoint for friend operations",
    })
}
```

**评估:** REST handler 仅存根实现，所有端点返回提示消息，无实际功能。

#### 1.2.4 服务入口配置

**文件:** `cmd/server/main.go`

```go
// gRPC 服务器配置 (行 86-98)
grpcAddr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.GRPCPort)
grpcListener, err := net.Listen("tcp", grpcAddr)
grpcServer := grpc.NewServer()
social.RegisterSocialServiceServer(grpcServer, grpcHandler)
reflection.Register(grpcServer)

// REST 服务器配置 (行 103-120)
router := chi.NewMux()
restHandler := rest.NewHandler(socialSvc, logger)
restHandler.RegisterRoutes(router)
```

**评估:** 双协议服务器配置完整，gRPC 和 REST 同时启动。

#### 1.2.5 配置文件

**文件:** `config.yaml`

```yaml
app:
  host: "0.0.0.0"
  grpc_port: 50051  # 注意：不是 AGENTS.md 声明的 50054
  http_port: 8080
```

### 1.3 与其他服务对比

| 服务 | proto 源文件 | gRPC 状态 | REST 状态 |
|------|-------------|-----------|-----------|
| transaction_service | 存在 | 完整实现 | 无 |
| journal_service | 存在 | 完整实现 | GraphQL |
| rate_service | 存在 | 完整实现 | 完整实现 |
| **social_service** | **缺失** | 完整实现 | 仅存根 |

---

## 2. 方案分析

### 2.1 方案 A: 移除 gRPC，仅保留 REST

**描述:** 删除所有 gRPC 相关代码，将 social_service 转为纯 REST API 服务。

#### 优点

| 优点 | 说明 |
|------|------|
| 简化架构 | 单一协议，减少维护复杂度 |
| 移除无效代码 | 删除无法修改的 proto 生成文件 |
| 资源节省 | 不需要维护 gRPC 服务 |
| 前端友好 | Web 应用更容易调用 REST API |
| 与项目趋势一致 | 文档提到主要使用 REST + gRPC，而非强制双协议 |

#### 缺点

| 缺点 | 说明 |
|------|------|
| 破坏已有实现 | 318 行 gRPC handler 代码需要重写或删除 |
| 功能丧失 | gRPC 客户端无法调用服务 |
| 架构不一致 | 与其他双协议服务模式不符 |
| 重新实现 REST | 需将 gRPC handler 逻辑迁移到 REST handler |

#### 工作量估算

| 任务 | 复杂度 | 时间 |
|------|--------|------|
| 删除 gRPC handler | 低 | 30 分钟 |
| 删除 main.go 中的 gRPC 启动代码 | 低 | 30 分钟 |
| 重写 REST handler | 高 | 4-6 小时 |
| 删除 proto 相关导入 | 低 | 10 分钟 |
| 测试 | 中 | 2-3 小时 |
| 更新文档 | 低 | 1 小时 |

### 2.2 方案 B: 实现 gRPC（恢复 proto 源文件）

**描述:** 创建缺失的 proto 源文件，验证 gRPC 实现，移除或完善 REST API。

#### 优点

| 优点 | 说明 |
|------|------|
| 保留已有实现 | 318 行 gRPC handler 代码可直接使用 |
| 架构一致性 | 与其他服务保持双协议模式 |
| 服务间通信 | 便于其他服务（如 transaction_service）调用 |
| 性能优势 | gRPC 在服务间通信更高效 |
| 类型安全 | protobuf 提供强类型保证 |

#### 缺点

| 缺点 | 说明 |
|------|------|
| 逆向工程 | 需要从 .pb.go 文件反推 proto 定义 |
| 可能不完整 | 生成的 .pb.go 可能与实际需求有差异 |
| REST 缺失 | 需要决定 REST API 的处理方式 |
| 端口冲突 | 配置是 50051，但 AGENTS.md 说 50054 |

#### 工作量估算

| 任务 | 复杂度 | 时间 |
|------|--------|------|
| 逆向 proto 源文件 | 高 | 3-4 小时 |
| 验证 proto 编译 | 低 | 30 分钟 |
| 完善/测试 gRPC | 中 | 2-3 小时 |
| 决定 REST 处理策略 | 低 | 1 小时 |
| 更新配置（端口） | 低 | 10 分钟 |
| 更新文档 | 低 | 1 小时 |
| 集成测试 | 中 | 2-3 小时 |

### 2.3 方案对比矩阵

| 评估维度 | 方案 A (移除) | 方案 B (实现) |
|---------|--------------|--------------|
| 代码复用 | 低（需重写 REST） | 高（保留 gRPC） |
| 架构一致性 | 低 | 高 |
| 维护成本 | 低 | 中 |
| 开发时间 | 8-10 小时 | 10-13 小时 |
| 服务间通信 | REST | gRPC（更高效） |
| 前端友好度 | 高 | 中 |
| 类型安全 | 中（REST JSON） | 高（Protobuf） |

---

## 3. 推荐方案

### 推荐: 方案 B（实现 gRPC）

### 推荐理由

1. **投资保护**
   - 已有 318 行高质量 gRPC handler 实现
   - 服务层 (`internal/service/social.go`) 已完整实现业务逻辑
   - 仓库层 (`internal/repository/`) 已实现数据访问

2. **架构一致性**
   - 与 transaction_service、rate_service、journal_service 保持相同模式
   - 便于服务间 gRPC 调用
   - 符合项目整体设计决策

3. **技术优势**
   - gRPC 更适合微服务间通信
   - Protobuf 提供强类型和版本管理
   - HTTP/2 带来性能优势

4. **可操作性**
   - 可参考 transaction_service 的 proto 文件结构
   - 可从现有 .pb.go 文件反推 proto 定义

### 需解决的前置问题

| 问题 | 解决方案 |
|------|----------|
| proto 源文件缺失 | 从 .pb.go 文件逆向恢复 |
| AGENTS.md 端口错误 | 更新为实际端口 50051 |
| REST handler 存根 | 决定保留提示或实现完整 REST |
| 文档更新 | 更新 AGENTS.md 和服务文档 |

---

## 4. 实施步骤

### Phase 1: Proto 源文件恢复 (Day 1)

#### 步骤 1.1: 分析现有 .pb.go 文件
```
产出物: proto 定义草稿
时间: 1 小时
负责人: 开发者
验证标准: 所有消息类型和枚举已识别
```

#### 步骤 1.2: 逆向 proto 源文件
```
产出物: api/proto/social/social.proto
时间: 2-3 小时
负责人: 开发者
验证标准:
  - protoc 能成功编译
  - 生成代码与现有 .pb.go 兼容
```

#### 步骤 1.3: 更新 Makefile 添加 proto 生成
```makefile
proto:
    protoc --go_out=. --go_opt=paths=source_relative \
           --go-grpc_out=. --go-grpc_opt=paths=source_relative \
           api/proto/social/*.proto
```
```
产出物: Makefile 更新
时间: 30 分钟
负责人: 开发者
验证标准: make proto 命令成功执行
```

### Phase 2: 配置和文档修复 (Day 1)

#### 步骤 2.1: 修正 AGENTS.md 端口
```markdown
# AGENTS.md 修改
- gRPC on port 50054  →  gRPC on port 50051
```
```
产出物: AGENTS.md 更新
时间: 10 分钟
负责人: 开发者
验证标准: 文档与实际配置一致
```

#### 步骤 2.2: 更新服务配置文档
```
产出物: 服务 README 或 CLAUDE.md
时间: 30 分钟
负责人: 开发者
```

### Phase 3: gRPC 验证和测试 (Day 2)

#### 步骤 3.1: 验证 gRPC 服务启动
```bash
cd social_service
docker-compose -f docker-compose.dev.yaml up -d
make run
```
```
验证标准:
  - gRPC 服务器在 0.0.0.0:50051 启动
  - 无 proto 相关错误
```

#### 步骤 3.2: 编写 gRPC 单元测试
```
产出物: internal/api/grpchandler/social_server_test.go
时间: 2-3 小时
负责人: 开发者
```

#### 步骤 3.3: 集成测试（可选）
```
时间: 2 小时
负责人: 开发者
说明: 如果有其他服务需要调用 social_service
```

### Phase 4: REST API 处理（可选）

#### 方案选择 1: 移除 REST
```go
// main.go 修改
// 删除 REST 服务器启动代码
```

#### 方案选择 2: 实现完整 REST
```go
// internal/api/rest/handler.go
// 基于 internal/service/social.go 重写所有处理函数
```

**建议: 根据实际需求选择，当前存根状态说明 REST 非必需**

---

## 5. 时间估算

### 总时间估算

| Phase | 任务 | 时间 |
|-------|------|------|
| Phase 1 | Proto 源文件恢复 | 4-5 小时 |
| Phase 2 | 配置和文档修复 | 1 小时 |
| Phase 3 | gRPC 验证和测试 | 5-7 小时 |
| Phase 4 | REST API 处理（可选） | 4-8 小时 |
| **合计** | | **14-21 小时（2-3 工作日）** |

### 里程碑

| 里程碑 | 时间点 | 交付物 |
|--------|--------|--------|
| M1: Proto 恢复完成 | Day 1 结束 | social.proto 文件 |
| M2: 服务启动验证 | Day 2 中午 | 可运行的 gRPC 服务 |
| M3: 测试通过 | Day 2 结束 | 测试报告 |
| M4: 文档更新 | Day 3 | 更新的项目文档 |

---

## 6. 风险评估

### 风险清单

| 风险 ID | 风险描述 | 概率 | 影响 | 等级 | 缓解措施 |
|---------|---------|------|------|------|----------|
| R1 | 逆向 proto 与原始定义有差异 | 中 | 高 | 高 | 仔细比对 .pb.go 文件，多轮验证 |
| R2 | .pb.go 文件损坏或不完整 | 低 | 高 | 中 | 检查所有消息类型是否一致 |
| R3 | gRPC 与 REST 端口冲突 | 低 | 低 | 低 | 使用配置文件的端口值 |
| R4 | 服务间依赖问题 | 中 | 中 | 中 | 先实现核心功能，再处理集成 |
| R5 | 时间超出预估 | 中 | 中 | 中 | 预留 20% 缓冲时间 |
| R6 | 文档更新遗漏 | 低 | 低 | 低 | 创建检查清单，逐项确认 |

### 风险应对策略

#### 高风险应对 (R1, R2)

1. **全面代码审查**
   - 在逆向 proto 前，完整阅读 `social.pb.go`
   - 标记所有自定义类型和枚举

2. **渐进式验证**
   ```bash
   # 每完成一部分 proto 定义就编译验证
   protoc --proto_path=api/proto \
          --go_out=api/proto/social \
          --go-grpc_out=api/proto/social \
          api/proto/social/social.proto
   ```

3. **对比测试**
   - 编译后的代码应与现有 .pb.go 几乎完全一致
   - 任何差异都需要仔细评估

#### 中风险应对 (R4, R5)

1. **分阶段交付**
   - 先完成 proto 恢复和服务启动
   - 测试放到第二阶段

2. **时间缓冲**
   - 原计划 14-21 小时
   - 实际预留 20 小时

### 验收标准

| 验收项 | 标准 |
|--------|------|
| Proto 文件 | 能成功编译，无错误 |
| gRPC 服务 | 能在 0.0.0.0:50051 启动 |
| 功能测试 | 所有 gRPC 方法返回预期结果 |
| 文档 | AGENTS.md 端口正确 |
| 代码质量 | 无 proto 相关警告 |

---

## 7. 附录

### A. 参考资料

1. **transaction_service proto 实现:**
   - `/transaction_service/api/proto/transaction.proto`
   - 完整的 proto 源文件示例

2. **当前 gRPC handler 实现:**
   - `/social_service/internal/api/grpchandler/social_server.go`
   - 318 行完整实现

3. **项目配置模式:**
   - `/social_service/config.yaml`
   - `/social_service/internal/config/config.go`

### B. Proto 逆向检查清单

- [ ] Friendship 相关消息
  - [ ] FriendshipProto
  - [ ] AddFriendRequest/Response
  - [ ] AcceptFriendRequest/Response
  - [ ] ListFriendsRequest/Response
  - [ ] RemoveFriendRequest/Response

- [ ] AA Split Group 相关消息
  - [ ] AASplitGroupProto
  - [ ] CreateAASplitGroupRequest/Response
  - [ ] GetAASplitGroupRequest/Response
  - [ ] ListAASplitGroupsRequest/Response

- [ ] AA Split Member 相关消息
  - [ ] AASplitMemberProto
  - [ ] AddAASplitMemberRequest/Response
  - [ ] ListAASplitMembersRequest/Response

- [ ] 枚举类型
  - [ ] FriendStatusProto

### C. 决策日志

| 日期 | 决策 | 决策人 | 备注 |
|------|------|--------|------|
| 2026-02-01 | 创建计划 | Agent | 待团队确认 |

---

**计划编制:** Agent
**审核状态:** 待审核
**批准状态:** 待批准
