# Feature Specification: Fix Security Audit Issues

**Feature Branch**: `001-fix-security-audit-issues`  
**Created**: 2026-02-09  
**Status**: Draft  
**Input**: User description: "修复审计中发现的安全漏洞和致命问题，包括SQL注入、认证绕过、goroutine泄漏、数据不一致等关键安全问题"

## Overview

基于全面的代码安全审计，发现60+个关键问题，包括12个致命级别(P0)和28个高危级别(P1)的安全漏洞。本特性旨在系统性修复这些问题，确保系统在生产环境中的安全性和稳定性。

## Critical Issues Summary

### P0 - 致命问题 (12个)
1. **gRPC服务缺少优雅关闭** - 资源泄漏风险
2. **Logger初始化错误被忽略** - 可能导致崩溃
3. **数据库连接池未配置** - 连接耗尽风险
4. **SQL注入漏洞** - 多租户数据隔离失效
5. **GraphQL解析器缺少租户过滤** - 数据泄露风险
6. **JWT/API Key认证绕过** - 未授权访问
7. **所有gRPC服务缺少认证拦截器** - 完全绕过认证
8. **硬编码密钥和默认密码** - 安全风险
9. **CORS配置过于宽松** - CSRF攻击风险
10. **不安全的数据库类型断言** - 服务崩溃风险
11. **ClickHouse缺少事务支持** - 数据不一致
12. **账户余额更新存在竞态条件** - 财务数据错误

### P1 - 高危问题 (28个)
包括敏感数据日志、API Key处理不安全、无速率限制、错误信息泄露、HTTP客户端超时缺失等。

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 修复SQL注入漏洞 (Priority: P1)

作为系统管理员，我需要确保租户数据完全隔离，防止SQL注入攻击导致的数据泄露。

**Why this priority**: SQL注入是最严重的安全漏洞之一，可能导致整个多租户系统的数据泄露。

**Independent Test**: 
- 使用恶意tenantID尝试访问其他租户数据
- 验证所有数据库查询使用参数化查询
- 确认tenantID经过严格验证和清理

**Acceptance Scenarios**:

1. **Given** 攻击者尝试使用 `tenant_id = "1' OR '1'='1"`  **When** 系统执行查询  **Then** 查询被拒绝并记录安全事件
2. **Given** 正常的租户查询  **When** 使用参数化查询  **Then** 只返回该租户的数据
3. **Given** 缺少tenantID的请求  **When** 到达GraphQL解析器  **Then** 返回401未授权错误

---

### User Story 2 - 实现gRPC认证拦截器 (Priority: P1)

作为安全工程师，我需要确保所有gRPC服务都有适当的认证机制，防止未授权访问。

**Why this priority**: 当前所有gRPC服务都缺少认证拦截器，任何人都可以调用敏感方法。

**Independent Test**:
- 测试未认证请求被拦截
- 测试有效JWT令牌可以访问
- 验证所有服务都实现了统一的认证拦截器

**Acceptance Scenarios**:

1. **Given** 未认证的gRPC请求  **When** 发送到任何服务  **Then** 返回UNAUTHENTICATED状态码
2. **Given** 有效的JWT令牌  **When** 包含在gRPC元数据中  **Then** 请求被正确处理
3. **Given** 过期的JWT令牌  **When** 用于gRPC调用  **Then** 返回UNAUTHENTICATED并提示令牌过期

---

### User Story 3 - 修复数据一致性问题 (Priority: P1)

作为财务系统用户，我需要确保日记账条目和账户余额始终保持一致，防止财务数据错误。

**Why this priority**: 缺少事务支持可能导致孤儿记录和余额不一致，影响财务准确性。

**Independent Test**:
- 模拟部分失败的日记账创建
- 验证事务回滚机制
- 测试并发过账的余额准确性

**Acceptance Scenarios**:

1. **Given** 创建日记账条目时lines创建失败  **When** 事务回滚  **Then** entry也不应存在（原子性）
2. **Given** 两个并发过账请求  **When** 更新同一账户余额  **Then** 最终余额等于正确值（无竞态条件）
3. **Given** 过账日记账后  **When** 查询试算表  **Then** 借方总额等于贷方总额

---

### User Story 4 - 实现优雅关闭机制 (Priority: P2)

作为运维工程师，我需要在部署或重启服务时确保所有请求都被正确处理，避免数据丢失。

**Why this priority**: 缺少优雅关闭可能导致正在处理的请求中断，造成数据不一致。

**Independent Test**:
- 在请求处理中发送SIGTERM信号
- 验证现有请求完成后再关闭
- 检查资源是否正确释放

**Acceptance Scenarios**:

1. **Given** 服务正在处理请求  **When** 接收到SIGTERM信号  **Then** 等待请求完成后再关闭
2. **Given** gRPC服务器正在运行  **When** 关闭信号触发  **Then** 调用GracefulStop并等待连接关闭
3. **Given** 多个并发连接  **When** 优雅关闭启动  **Then** 所有连接在超时前完成或断开

---

### Edge Cases

- **SQL注入变种攻击**: 如何处理Unicode编码、注释绕过、大小写混合等攻击向量？
- **网络分区场景**: 当ClickHouse或PostgreSQL连接中断时，如何确保数据一致性？
- **高并发写入**: 当每秒有1000+并发请求时，如何防止竞态条件和死锁？
- **Token刷新期间**: 当JWT令牌在请求处理期间过期时，如何处理？
- **部分服务故障**: 当某个微服务不可用时，如何优雅降级而不是完全失败？

---

## Requirements *(mandatory)*

### Functional Requirements

#### 安全加固 (Security)

- **FR-001**: 系统**必须**使用参数化查询替代所有`fmt.Sprintf`构建的SQL查询，防止SQL注入攻击
- **FR-002**: 系统**必须**为所有gRPC服务添加认证拦截器，拒绝未认证的请求
- **FR-003**: 系统**必须**实施JWT令牌验证，包括签名验证、过期检查和颁发者验证
- **FR-004**: 系统**必须**移除所有配置文件中的硬编码密钥，改为从环境变量或密钥管理服务读取
- **FR-005**: 系统**必须**限制CORS允许的源，不允许通配符`*`在生产环境使用
- **FR-006**: 系统**必须**添加速率限制中间件，防止暴力破解和DDoS攻击
- **FR-007**: 系统**必须**实施安全的密码策略，包括bcrypt成本因子配置和最大长度验证
- **FR-008**: 系统**必须**从日志中移除敏感信息（JWT令牌、API密钥、密码）

#### 数据一致性 (Data Consistency)

- **FR-009**: 系统**必须**为日记账创建实现事务支持，确保entry和lines原子性创建
- **FR-010**: 系统**必须**修复账户余额更新的竞态条件，使用乐观锁或数据库级别的原子更新
- **FR-011**: 系统**必须**添加账户状态验证，禁止向CLOSED或INACTIVE账户过账
- **FR-012**: 系统**必须**确保ClickHouse查询使用`FINAL`关键字获取最新数据版本

#### 可靠性 (Reliability)

- **FR-013**: 系统**必须**实现gRPC和HTTP服务器的优雅关闭机制
- **FR-014**: 系统**必须**为所有数据库连接配置连接池（MaxOpenConns, MaxIdleConns, ConnMaxLifetime）
- **FR-015**: 系统**必须**为所有HTTP客户端配置适当的超时（连接超时、读取超时、写入超时）
- **FR-016**: 系统**必须**修复所有被忽略的错误（`_ = function()`模式）
- **FR-017**: 系统**必须**添加安全的类型断言，避免panic，使用`value, ok :=`模式
- **FR-018**: 系统**必须**移除或修复所有在生产代码中的`panic`调用

#### 认证与授权 (AuthN/AuthZ)

- **FR-019**: 系统**必须**实施统一的租户隔离检查，每个查询必须包含tenant_id过滤
- **FR-020**: 系统**必须**拒绝缺少tenantID的GraphQL请求，返回401错误
- **FR-021**: 系统**必须**修复API Key处理，实施真正的密钥查找而不是直接使用作为tenantID
- **FR-022**: 系统**必须**添加Token撤销机制，支持JWT黑名单

### Key Entities

- **SecurityInterceptor**: gRPC拦截器，负责JWT验证和租户上下文注入
- **ParameterizedQuery**: 数据库查询构建器，使用预编译语句防止SQL注入
- **TransactionManager**: 事务管理器，协调ClickHouse和PostgreSQL的事务
- **GracefulShutdown**: 优雅关闭协调器，管理HTTP和gRPC服务器的有序关闭
- **RateLimiter**: 速率限制器，基于令牌桶算法实现请求限流
- **AuditLogger**: 审计日志记录器，记录所有安全相关事件

---

## Success Criteria *(mandatory)*

### Measurable Outcomes

#### 安全性指标 (Security Metrics)

- **SC-001**: 所有P0级别安全漏洞被修复并通过渗透测试验证
- **SC-002**: SQL注入测试通过率100%（使用自动化工具如SQLMap测试）
- **SC-003**: 未认证的gRPC请求拦截率100%，所有服务都实施了认证拦截器
- **SC-004**: 配置文件中零硬编码密钥，所有敏感配置从环境变量读取
- **SC-005**: 敏感信息泄露测试通过，日志中不包含JWT令牌、密码或API密钥

#### 数据一致性指标 (Data Consistency Metrics)

- **SC-006**: 并发过账测试通过率100%，账户余额计算准确无误
- **SC-007**: 事务完整性测试通过，部分失败的日记账创建不会留下孤儿记录
- **SC-008**: 试算表平衡性验证100%通过，借方总额始终等于贷方总额
- **SC-009**: 租户隔离验证通过，租户A无法访问租户B的任何数据

#### 可靠性指标 (Reliability Metrics)

- **SC-010**: 优雅关闭测试通过，SIGTERM信号后现有请求在30秒内完成
- **SC-011**: 数据库连接池配置正确，无连接泄漏（通过监控验证）
- **SC-012**: 错误处理覆盖率100%，没有被忽略的错误（通过代码扫描验证）
- **SC-013**: 服务启动时间增加不超过20%（由于新增的安全检查）

#### 性能指标 (Performance Metrics)

- **SC-014**: 参数化查询性能不低于原始查询（误差范围±5%）
- **SC-015**: gRPC认证开销小于10ms每请求
- **SC-016**: 速率限制对正常用户影响为零（定义正常用户为每分钟<100请求）

---

## Assumptions & Dependencies

### Assumptions

1. **环境变量配置**: 假设生产环境已配置必要的环境变量（JWT_SECRET、DB_PASSWORD等）
2. **ClickHouse事务支持**: 假设使用支持轻量级事务的ClickHouse版本（22.8+）
3. **gRPC拦截器链**: 假设可以修改所有服务的gRPC服务器初始化代码
4. **数据库权限**: 假设有足够权限修改数据库连接池配置

### Dependencies

1. **外部服务**: 依赖identity_service提供JWT验证服务
2. **基础设施**: 依赖Redis用于速率限制和JWT黑名单
3. **配置管理**: 建议使用HashiCorp Vault或AWS Secrets Manager管理密钥
4. **监控**: 依赖Prometheus/Grafana监控连接池和错误率

---

## Implementation Phases

### Phase 1: Critical Security Fixes (Week 1)
- [ ] FR-001: 修复SQL注入漏洞
- [ ] FR-002: 添加gRPC认证拦截器
- [ ] FR-004: 移除硬编码密钥
- [ ] FR-005: 限制CORS源

### Phase 2: Data Consistency (Week 2)
- [ ] FR-009: 实现事务支持
- [ ] FR-010: 修复竞态条件
- [ ] FR-011: 添加账户状态验证

### Phase 3: Reliability Improvements (Week 3)
- [ ] FR-013: 实现优雅关闭
- [ ] FR-014: 配置连接池
- [ ] FR-016: 修复被忽略的错误
- [ ] FR-017: 修复类型断言

### Phase 4: Hardening & Monitoring (Week 4)
- [ ] FR-006: 添加速率限制
- [ ] FR-007: 强化密码策略
- [ ] FR-008: 清理敏感日志
- [ ] FR-022: 实现Token撤销

---

## Testing Strategy

### Security Testing
1. **静态分析**: 使用gosec扫描Go代码中的安全问题
2. **SQL注入测试**: 使用SQLMap自动化测试所有API端点
3. **认证绕过测试**: 尝试不带令牌访问受保护的gRPC方法
4. **配置审计**: 验证配置文件中没有硬编码密钥

### 集成测试
1. **事务一致性**: 模拟部分失败场景验证回滚
2. **并发测试**: 使用100+并发线程测试余额更新
3. **优雅关闭**: 在负载测试中发送SIGTERM验证行为
4. **多租户隔离**: 验证跨租户数据访问被拒绝

### 性能测试
1. **延迟测试**: 测量认证拦截器引入的开销
2. **吞吐量测试**: 确保速率限制不影响正常流量
3. **连接池测试**: 监控高负载下的连接使用情况

---

## Risks & Mitigation

| Risk | Impact | Likelihood | Mitigation |
|------|--------|------------|------------|
| 事务实现引入性能瓶颈 | High | Medium | 使用异步批处理，监控性能指标 |
| 认证拦截器破坏现有客户端 | High | High | 提供迁移指南，逐步强制执行 |
| 配置更改导致服务启动失败 | Medium | Medium | 添加配置验证，优雅降级 |
| ClickHouse事务不支持 | High | Low | 使用应用层补偿事务模式 |
| 并发修复引入死锁 | Medium | Medium | 严格的代码审查，压力测试 |

---

## Notes

- 本修复工作涉及7个微服务，需要协调部署
- 建议在 staging 环境进行完整的回归测试
- 生产部署应采用金丝雀发布策略
- 保留完整的回滚计划

