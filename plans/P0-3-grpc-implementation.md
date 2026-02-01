# Agent P0-3 gRPC 实现详细计划

## 一、文档概述

本文档为 mbookeeping 项目中 5 个 gRPC 服务的 33 个方法实现提供完整的详细计划。根据代码库探索结果，所有 gRPC 方法当前均已实现，本文旨在作为实现参考、验证指南和维护文档使用。

| 属性 | 值 |
|------|-----|
| 服务数量 | 5 |
| 方法总数 | 33 |
| 实现状态 | 100% 已实现 |
| Go 语言版本 | 1.21+ |
| gRPC 框架 | google.golang.org/grpc |
| REST 框架 | chi/v5 |

## 二、总体策略

### 2.1 推荐实现顺序

| 顺序 | 服务 | 方法数 | 复杂度 | 预估工时 | 前置依赖 |
|------|------|--------|--------|----------|----------|
| 1 | rate_service | 3 | 低 | 2-3h | 无 |
| 2 | identity_service | 5 | 低 | 3-4h | 无 |
| 3 | social_service | 9 | 中 | 4-5h | identity_service |
| 4 | transaction_service | 11 | 中高 | 6-8h | identity, rate |
| 5 | journal_service | 5 | 高 | 5-6h | transaction, identity |

### 2.2 服务依赖关系

identity_service 作为基础认证服务，被所有其他服务依赖。social_service 需要用户身份验证。transaction_service 需要身份验证和汇率服务。journal_service 需要交易服务和汇率服务。

### 2.3 时间估算汇总

| 服务 | 方法数 | 预估工时 | 实际状态 | 备注 |
|------|--------|----------|----------|------|
| rate_service | 3 | 2-3h | 已实现 | Redis缓存、Provider模式 |
| identity_service | 5 | 3-4h | 已实现 | JWT认证、bcrypt加密 |
| social_service | 9 | 4-5h | 已实现 | 好友关系、分组管理 |
| transaction_service | 11 | 6-8h | 已实现 | AA分账、交易管理 |
| journal_service | 5 | 5-6h | 已实现 | ClickHouse、复式记账 |
| **合计** | **33** | **20-26h** | **100%** | - |

## 三、各服务实现计划

### 3.1 rate_service

**服务信息**: gRPC端口 50051，REST端口 8080，数据库 Redis

**方法清单**:

| # | 方法名 | 请求类型 | 响应类型 | 复杂度 | 依赖 |
|---|--------|----------|----------|--------|------|
| 1 | GetRate | GetRateRequest | Rate | 低 | Redis, Provider |
| 2 | GetRateBatch | GetRateBatchRequest | GetRateBatchResponse | 中 | Redis, Provider |
| 3 | Convert | ConvertRequest | ConvertResponse | 中高 | Redis, Graph Path |

**预期修改文件**: server.go (实现3个gRPC方法), rate_service.go (批量查询), main.go (注册gRPC server)

**验证方法**: `cd rate_service && make test && docker-compose -f docker-compose.dev.yaml up -d && cd rate_service && make run`

### 3.2 identity_service

**服务信息**: gRPC端口 50052，REST端口 8080，数据库 PostgreSQL

**方法清单**:

| # | 方法名 | 请求类型 | 响应类型 | 复杂度 | 依赖 |
|---|--------|----------|----------|--------|------|
| 1 | Register | RegisterRequest | RegisterResponse | 低 | UserRepository, bcrypt |
| 2 | Login | LoginRequest | LoginResponse | 低 | UserRepository, JWT |
| 3 | ValidateToken | ValidateTokenRequest | ValidateTokenResponse | 低 | JWTService |
| 4 | GetUserByID | GetUserByIDRequest | GetUserByIDResponse | 低 | UserRepository |
| 5 | GetUserByEmail | GetUserByEmailRequest | GetUserByEmailResponse | 低 | UserRepository |

**服务层依赖**: UserRepository (用户CRUD), TenantRepository (租户管理), JWTService (令牌生成验证), PasswordHasher (bcrypt加密) - 全部已存在

### 3.3 transaction_service

**服务信息**: gRPC端口 50053，REST端口 8080，数据库 PostgreSQL

**方法清单**:

| # | 方法名 | 请求类型 | 响应类型 | 复杂度 | 依赖 |
|---|--------|----------|----------|--------|------|
| 1 | CreateTransaction | CreateTransactionRequest | CreateTransactionResponse | 中 | TransactionService |
| 2 | GetTransaction | GetTransactionRequest | GetTransactionResponse | 低 | TransactionService |
| 3 | ListTransactions | ListTransactionsRequest | ListTransactionsResponse | 低 | TransactionService |
| 4 | CompleteTransaction | CompleteTransactionRequest | CompleteTransactionResponse | 中 | TransactionService |
| 5 | CancelTransaction | CancelTransactionRequest | CancelTransactionResponse | 低 | TransactionService |
| 6 | GetUserBalance | GetUserBalanceRequest | GetUserBalanceResponse | 低 | TransactionService |
| 7 | CreateExpense | CreateExpenseRequest | CreateExpenseResponse | 中 | TransactionService |
| 8 | CreateIncome | CreateIncomeRequest | CreateIncomeResponse | 中 | TransactionService |
| 9 | CreateTransfer | CreateTransferRequest | CreateTransferResponse | 中 | TransactionService |
| 10 | CreateAASplit | CreateAASplitRequest | CreateAASplitResponse | 高 | TransactionService, AA算法 |
| 11 | CreateRepayment | CreateRepaymentRequest | CreateRepaymentResponse | 中 | TransactionService |

**AA分账算法**: 采用均摊策略，总金额除以参与人数得到每人应付金额。需处理金额除不尽的情况，通常由付款人承担余数。

**预期修改文件**: transaction_server.go (实现11个gRPC方法), transaction_service.go (AA算法)

### 3.4 journal_service

**服务信息**: gRPC端口 - (主GraphQL)，REST端口 8080，数据库 ClickHouse

**方法清单**:

| # | 方法名 | 请求类型 | 响应类型 | 复杂度 | 依赖 |
|---|--------|----------|----------|--------|------|
| 1 | CreateJournalEntry | CreateJournalEntryRequest | CreateJournalEntryResponse | 高 | ClickHouse, 复式记账 |
| 2 | GetJournalEntry | GetJournalEntryRequest | GetJournalEntryResponse | 低 | ClickHouse |
| 3 | ListJournalEntries | ListJournalEntriesRequest | ListJournalEntriesResponse | 低 | ClickHouse |
| 4 | PostJournalEntry | PostJournalEntryRequest | PostJournalEntryResponse | 中 | ClickHouse |
| 5 | GetTrialBalance | GetTrialBalanceRequest | GetTrialBalanceResponse | 高 | ClickHouse |

**复式记账验证规则**: 所有日记账必须满足借贷平衡规则，借方总额等于贷方总额。验证公式: SUM(借方金额) - SUM(贷方金额) = 0。

### 3.5 social_service

**服务信息**: gRPC端口 50054，REST端口 8080，数据库 PostgreSQL

**方法清单**:

| # | 方法名 | 请求类型 | 响应类型 | 复杂度 | 依赖 |
|---|--------|----------|----------|--------|------|
| 1 | AddFriend | AddFriendRequest | AddFriendResponse | 低 | SocialService |
| 2 | AcceptFriend | AcceptFriendRequest | AcceptFriendResponse | 低 | SocialService |
| 3 | ListFriends | ListFriendsRequest | ListFriendsResponse | 低 | SocialService |
| 4 | RemoveFriend | RemoveFriendRequest | RemoveFriendResponse | 低 | SocialService |
| 5 | CreateAASplitGroup | CreateAASplitGroupRequest | CreateAASplitGroupResponse | 中 | SocialService |
| 6 | GetAASplitGroup | GetAASplitGroupRequest | GetAASplitGroupResponse | 低 | SocialService |
| 7 | ListAASplitGroups | ListAASplitGroupsRequest | ListAASplitGroupsResponse | 低 | SocialService |
| 8 | AddAASplitMember | AddAASplitMemberRequest | AddAASplitMemberResponse | 中 | SocialService |
| 9 | ListAASplitMembers | ListAASplitMembersRequest | ListAASplitMembersResponse | 低 | SocialService |

## 四、通用实现模板

### 4.1 标准 gRPC Handler 结构

Server 结构体嵌入 UnimplementedServer，接收 service 层实例和 logger。NewServer 函数进行依赖注入。

### 4.2 错误处理模式

参数验证失败返回 codes.InvalidArgument。业务逻辑错误返回 codes.Internal 或 codes.NotFound。认证错误返回 codes.Unauthenticated。

### 4.3 验证逻辑

在调用服务层前进行完整的参数验证，确保请求数据的完整性和合法性。

## 五、风险和依赖

### 5.1 服务间依赖风险

transaction_service 的 AA 分账功能依赖 social_service 的好友关系和分组功能。在集成测试时需要确保 social_service 正常运行。

### 5.2 可能遇到的阻塞

ClickHouse 连接配置和迁移脚本需要额外准备。AA 分账算法在处理边界情况时可能需要调整。

### 5.3 缓解措施

优先完成身份认证服务的实现，确保其他服务的集成测试可以正常进行。建立完整的测试环境，包括所有依赖服务。

## 六、验证清单

- 所有服务通过单元测试，覆盖率达到预期标准
- gRPC 方法列表完整，无 Unimplemented 返回
- 服务间调用集成测试通过
- 端到端业务场景验证通过

## 七、附录：方法签名速查

| 服务 | 方法数 | 端口 | 主要依赖 |
|------|--------|------|----------|
| rate_service | 3 | 50051 | Redis, Provider Interface |
| identity_service | 5 | 50052 | PostgreSQL, JWT, bcrypt |
| transaction_service | 11 | 50053 | PostgreSQL, AA Split |
| journal_service | 5 | - | ClickHouse, Double-entry |
| social_service | 9 | 50054 | PostgreSQL |

本文档版本: 1.0
最后更新: 2026-02-01
