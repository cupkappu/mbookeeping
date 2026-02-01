# P1-3: 缺失 E2E 测试添加计划

## 1. 当前测试状态

| 服务 | 单元测试 | E2E 测试 | 状态 |
|------|----------|----------|------|
| social_service | 1 | ❌ 缺失 | ⚠️ 需要添加 |
| category_service | 1 | ✅ 已有 | 完整 |
| report_service | 2 | ✅ 已有 | 完整 |

## 2. social_service E2E 测试计划

### 2.1 测试范围
- 好友添加/删除
- AA 分摊组创建
- AA 分摊成员管理

### 2.2 测试用例
| 用例 | 描述 | 依赖 |
|------|------|------|
| TestAddFriend | 添加好友 | PostgreSQL |
| TestListFriends | 列出好友列表 | PostgreSQL |
| TestRemoveFriend | 删除好友 | PostgreSQL |
| TestCreateAASplitGroup | 创建 AA 分摊组 | PostgreSQL |
| TestAddAASplitMember | 添加分摊成员 | PostgreSQL |

### 2.3 测试夹具设计
```go
func setupTest(t *testing.T) (*TestServer, func()) {
    // 启动测试 PostgreSQL
    // 创建测试用户
    // 返回清理函数
}
```

## 3. 实施步骤

| 步骤 | 服务 | 内容 | 时间 |
|------|------|------|------|
| 1 | social_service | 创建测试框架 | 1 小时 |
| 2 | social_service | 实现好友测试 | 2 小时 |
| 3 | social_service | 实现 AA 测试 | 2 小时 |
| 4 | 所有服务 | 运行验证 | 30 分钟 |

## 4. 时间估算

**social_service E2E: 5-6 小时**

## 5. 验证方法

```bash
cd social_service && make test-e2e
```
