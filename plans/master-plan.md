# 项目修复主计划 (Master Plan)

## 执行摘要

| 指标 | 数值 |
|------|------|
| 发现问题总数 | 18 |
| P0 阻塞性问题 | 3 |
| P1 架构问题 | 3 |
| P2 代码质量问题 | 3 |
| P3 标准化问题 | 3 |
| 预估修复时间 | 4-5 天 |

## 问题清单

### P0 - 阻塞性问题 (Critical)

| ID | 问题 | 文件 | 风险 |
|----|------|------|------|
| P0-1 | 错误忽略导致 panic | transaction_server.go (16处) | 🔴 高 |
| P0-2 | Context 类型断言 panic | report_service/handler.go (4处) | 🔴 高 |
| P0-3 | gRPC 未实现 (33方法) | 5个服务的 grpc handler | 🔴 高 |

### P1 - 架构问题

| ID | 问题 | 状态 | 方案 |
|----|------|------|------|
| P1-1 | social_service gRPC 缺失 | proto目录空 | 逆向proto |
| P1-2 | category_service gRPC 缺失 | api目录不存在 | 移除gRPC |
| P1-3 | social_service 缺E2E | 只有单元测试 | 添加测试 |

### P2 - 代码质量

| ID | 问题 | 位置 | 修复 |
|----|------|------|------|
| P2-1 | t.Skip() 跳过测试 | 5处 | 修复或移除 |
| P2-2 | 资源未关闭 | 2文件 | 添加defer |
| P2-3 | TRASH目录未清理 | 4文件 | 删除 |

### P3 - 标准化

| ID | 问题 | 影响 |
|----|------|------|
| P3-1 | Makefile 不一致 | 开发效率 |
| P3-2 | docker-compose 不一致 | 部署一致性 |
| P3-3 | run_tests.sh 缺前端 | 测试覆盖 |

---

## 修复阶段

### 阶段一: P0 阻塞性问题 (1-2天)

| 任务 | 负责人 | 依赖 | 时间 |
|------|--------|------|------|
| P0-1 修复 | Agent | 无 | 1-2h |
| P0-2 修复 | Agent | 无 | 30m |
| P0-3 rate_service | Agent | P0-1 | 2-3h |
| P0-3 identity_service | Agent | P0-1 | 3-4h |
| P0-3 journal_service | Agent | identity | 4-6h |
| P0-3 transaction_service | Agent | journal | 6-8h |
| P0-3 social_service | Agent | transaction | 4-6h |

### 阶段二: P1 架构问题 (1-2天)

| 任务 | 负责人 | 依赖 | 时间 |
|------|--------|------|------|
| P1-1 social gRPC | Agent | P0完成 | 2-3天 |
| P1-2 category 文档 | Agent | 无 | 30m |
| P1-3 social E2E | Agent | P1-1 | 5-6h |

### 阶段三: P2 代码质量 (4-6h)

| 任务 | 负责人 | 时间 |
|------|--------|------|
| P2-1 移除 t.Skip() | 1h |
| P2-2 修复资源关闭 | 30m |
| P2-3 清理 TRASH | 30m |

### 阶段四: P3 标准化 (1天)

| 任务 | 负责人 | 时间 |
|------|--------|------|
| P3-1 统一 Makefile | 4-6h |
| P3-2 统一 docker-compose | 2-3h |
| P3-3 更新 run_tests.sh | 1h |

---

## 时间线

```
第1周
├── 周一: P0-1, P0-2 修复 (2-3h)
├── 周二: P0-3 rate+identity (5-6h)
├── 周三: P0-3 journal+transaction (10-14h)
├── 周四: P0-3 social + P1-1 调研 (8-10h)
└── 周五: P1-2 + P1-3 (6-7h)

第2周
├── 周一: P2 代码质量 (4-6h)
├── 周二-周三: P3 标准化 (1天)
└── 周四-周五: 验证和修复遗漏
```

---

## 依赖关系

```
P0-1 ──┬──► P0-3 rate_service ──► P0-3 identity_service
       │                         │
P0-2 ──┘                         ▼
                        P0-3 journal_service
                               │
                               ▼
                        P0-3 transaction_service
                               │
                               ▼
                        P0-3 social_service
                               │
                               ▼
                        P1-1 social gRPC 实现
                               │
                               ▼
                        P1-3 social E2E 测试
```

---

## 验证清单

### 阶段一验证
- [ ] `transaction_service make test` 通过
- [ ] `report_service make test` 通过
- [ ] 5个服务 gRPC E2E 测试通过

### 阶段二验证
- [ ] social_service gRPC 可用
- [ ] AGENTS.md 端口声明正确
- [ ] social_service E2E 测试通过

### 阶段三验证
- [ ] 无 t.Skip() 测试
- [ ] 资源正确关闭
- [ ] TRASH 目录清理

### 阶段四验证
- [ ] 所有 Makefile 有一致目标
- [ ] 所有 docker-compose 有健康检查
- [ ] run_tests.sh 包含前端测试

---

## 风险缓解

| 风险 | 概率 | 影响 | 缓解措施 |
|------|------|------|----------|
| P1-1 proto 逆向失败 | 中 | 高 | 从 handler 逆向推理 |
| 测试环境不稳定 | 高 | 中 | 使用 testcontainers |
| 代码冲突 | 低 | 中 | 小 PR 频繁合并 |

---

## 下一步行动

### 立即开始 (今天)

1. **修复 P0-1**: transaction_server.go 错误忽略
   ```bash
   cd transaction_service && make test
   ```

2. **修复 P0-2**: report_service context 验证
   ```bash
   cd report_service && make test
   ```

### 本周完成

- [ ] 阶段一全部完成
- [ ] 阶段二完成 50%

---

## 计划文件索引

| 文件 | 描述 |
|------|------|
| `P0-1-transaction-fix.md` | P0-1 详细修复计划 |
| `P0-2-report-context.md` | P0-2 详细修复计划 |
| `P0-3-grpc-implementation.md` | P0-3 gRPC 实现计划 |
| `P1-1-social-grpc.md` | P1-1 social gRPC 决策 |
| `P1-2-category-arch.md` | P1-2 category 架构方案 |
| `P1-3-missing-e2e-tests.md` | P1-3 E2E 测试计划 |
| `P2-code-quality.md` | P2 代码质量改进 |
| `P3-standardization.md` | P3 标准化改进 |

---

## 统计

- **总计划文件**: 8 个
- **已创建**: 8/8 ✅
- **待执行**: 全部
