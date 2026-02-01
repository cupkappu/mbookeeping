# Agent P0-2: Context 类型断言修复计划

## 1. 问题分析

### 1.1 问题行具体代码和影响

| 行号 | 代码 | 影响描述 |
|------|------|----------|
| 34 | `tenantID := r.Context().Value("tenant_id").(uuid.UUID)` | `GetSummaryReport` 处理器，如果 context 中无 tenant_id 会 panic |
| 52 | `tenantID := r.Context().Value("tenant_id").(uuid.UUID)` | `GetAAReport` 处理器，如果 context 中无 tenant_id 会 panic |
| 70 | `tenantID := r.Context().Value("tenant_id").(uuid.UUID)` | `GetTrendReport` 处理器，如果 context 中无 tenant_id 会 panic |
| 95 | `tenantID := r.Context().Value("tenant_id").(uuid.UUID)` | `GetByCategoryReport` 处理器，如果 context 中无 tenant_id 会 panic |

### 1.2 可能导致 panic 的场景

**场景 1: Context 中没有设置 tenant_id**
- 中间件未正确设置 tenant_id 到 context
- 直接调用 API 端点（未经过认证中间件）
- 单元测试中未 mock context

**场景 2: Context 中 tenant_id 类型不匹配**
- 其他中间件错误地将不同类型存入 "tenant_id" key
- 遗留代码或重构遗漏导致的类型不一致

**场景 3: 并发条件竞争**
- Context 被多个请求共享（错误配置）
- 中间件中 context 覆盖

### 1.3 风险评估

| 风险等级 | 场景 | 影响范围 |
|----------|------|----------|
| 🔴 **P0** | 直接请求 API 端点无认证头 | 所有 GET 报告端点崩溃 |
| 🔴 **P0** | 中间件配置错误或缺失 | 整个 report_service 不可用 |
| 🟠 **P1** | 类型断言错误 | 返回 500 错误，影响用户体验 |
| 🟡 **P2** | 单元测试覆盖不足 | 无法捕获潜在 panic |

**业务影响**: 
- 所有报告端点不可用（HTTP 500）
- 用户无法查看任何财务报表
- 可能泄露内部错误信息

## 2. 修复方案

### 2.1 辅助函数设计

```go
// 辅助函数 1: getTenantIDFromContext
func getTenantIDFromContext(ctx context.Context) (uuid.UUID, error) {
    val := ctx.Value("tenant_id")
    if val == nil {
        return uuid.Nil, fmt.Errorf("tenant_id not found in context")
    }
    
    id, ok := val.(uuid.UUID)
    if !ok {
        return uuid.Nil, fmt.Errorf("tenant_id has invalid type: expected uuid.UUID, got %T", val)
    }
    
    if id == uuid.Nil {
        return uuid.Nil, fmt.Errorf("tenant_id is empty UUID")
    }
    
    return id, nil
}

// 辅助函数 2: getUserIDFromContext (预留，未来可能需要)
func getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
    val := ctx.Value("user_id")
    if val == nil {
        return uuid.Nil, fmt.Errorf("user_id not found in context")
    }
    
    id, ok := val.(uuid.UUID)
    if !ok {
        return uuid.Nil, fmt.Errorf("user_id has invalid type: expected uuid.UUID, got %T", val)
    }
    
    if id == uuid.Nil {
        return uuid.Nil, fmt.Errorf("user_id is empty UUID")
    }
    
    return id, nil
}
```

### 2.2 错误处理策略

**策略: 快速失败，返回结构化错误**

```go
// 统一的错误响应格式
type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

// 在 handler 中使用
tenantID, err := getTenantIDFromContext(r.Context())
if err != nil {
    h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
    h.writeErrorWithCode(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid authentication")
    return
}
```

### 2.3 统一的返回错误格式

```go
// 扩展 writeError 方法
func (h *Handler) writeErrorWithCode(w http.ResponseWriter, status int, code, message string) {
    h.writeJSON(w, status, APIError{
        Code:    code,
        Message: message,
    })
}

// 预定义错误码
const (
    ErrCodeUnauthorized    = "UNAUTHORIZED"
    ErrCodeBadRequest      = "BAD_REQUEST"
    ErrCodeInternalError   = "INTERNAL_ERROR"
    ErrCodeNotFound        = "NOT_FOUND"
)
```

## 3. 实现步骤

### 步骤 1: 创建辅助函数
- [ ] 在 `handler.go` 中添加 `getTenantIDFromContext` 和 `getUserIDFromContext` 函数
- [ ] 添加 `APIError` 结构体和 `writeErrorWithCode` 方法
- [ ] 添加必要的 imports (`context`, `fmt`)

### 步骤 2: 更新所有调用点
- [ ] 更新第34行: `GetSummaryReport` - 使用 `getTenantIDFromContext` 并处理错误
- [ ] 更新第52行: `GetAAReport` - 使用 `getTenantIDFromContext` 并处理错误
- [ ] 更新第70行: `GetTrendReport` - 使用 `getTenantIDFromContext` 并处理错误
- [ ] 更新第95行: `GetByCategoryReport` - 使用 `getTenantIDFromContext` 并处理错误

### 步骤 3: 检查其他服务是否有类似问题
- [ ] 检查 `rate_service` 是否有相同问题
- [ ] 检查 `identity_service` 是否有相同问题
- [ ] 检查 `transaction_service` 是否有相同问题
- [ ] 检查 `social_service` 是否有相同问题
- [ ] 检查 `category_service` 是否有相同问题
- [ ] 检查 `journal_service` 是否有相同问题

### 步骤 4: 验证测试
- [ ] 编写单元测试验证辅助函数行为
- [ ] 测试 nil context value 场景
- [ ] 测试无效类型场景
- [ ] 测试有效 UUID 场景
- [ ] 运行现有测试确保无回归
- [ ] 手动测试 API 端点

## 4. 验证方法

### 4.1 测试用例设计

```go
// handler_test.go - 新增测试用例

func TestGetTenantIDFromContext(t *testing.T) {
    tests := []struct {
        name        string
        ctx         context.Context
        wantErr     bool
        wantUUID    uuid.UUID
        wantErrCode string
    }{
        {
            name:     "valid UUID",
            ctx:      context.WithValue(context.Background(), "tenant_id", uuid.New()),
            wantErr:  false,
            wantUUID: uuid.New(), // 会有不同，但验证不报错
        },
        {
            name:        "nil value",
            ctx:         context.Background(),
            wantErr:     true,
            wantErrCode: "tenant_id not found in context",
        },
        {
            name:        "wrong type - string",
            ctx:         context.WithValue(context.Background(), "tenant_id", "not-a-uuid"),
            wantErr:     true,
            wantErrCode: "invalid type",
        },
        {
            name:        "empty UUID",
            ctx:         context.WithValue(context.Background(), "tenant_id", uuid.Nil),
            wantErr:     true,
            wantErrCode: "tenant_id is empty UUID",
        },
        {
            name:        "wrong type - int",
            ctx:         context.WithValue(context.Background(), "tenant_id", 123),
            wantErr:     true,
            wantErrCode: "invalid type",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            id, err := getTenantIDFromContext(tt.ctx)
            if (err != nil) != tt.wantErr {
                t.Errorf("getTenantIDFromContext() error = %v, wantErr %v", err, tt.wantErr)
            }
            if !tt.wantErr && id == uuid.Nil {
                t.Error("getTenantIDFromContext() returned nil UUID on valid context")
            }
        })
    }
}
```

### 4.2 如何运行测试

```bash
# 运行 report_service 测试
cd report_service
go test ./internal/api/rest/... -v

# 运行所有测试
cd report_service
make test

# 运行测试并显示覆盖率
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## 5. 时间估算

| 步骤 | 预估时间 | 说明 |
|------|----------|------|
| 创建辅助函数 | 15 分钟 | 编写 getTenantIDFromContext, getUserIDFromContext, 错误处理 |
| 更新调用点 | 10 分钟 | 4个调用点的错误处理更新 |
| 检查其他服务 | 30 分钟 | 6个服务 grep 搜索类似问题 |
| 编写测试 | 20 分钟 | 单元测试覆盖所有边界情况 |
| 验证测试 | 10 分钟 | 运行测试，手动验证 |
| **总计** | **1 小时 25 分钟** | 包含缓冲时间 |

## 6. 输出文件

### 6.1 具体要修改的文件列表

| 文件路径 | 修改类型 | 说明 |
|----------|----------|------|
| `report_service/internal/api/rest/handler.go` | 修改 | 添加辅助函数，更新调用点，添加错误处理 |
| `report_service/internal/api/rest/handler_test.go` | 新建 | 单元测试 |
| `rate_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |
| `identity_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |
| `transaction_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |
| `social_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |
| `category_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |
| `journal_service/internal/api/rest/handler.go` | 待检查 | 可能需要相同修复 |

### 6.2 预期修改后的 handler.go 代码片段

```go
// 在 import 部分添加
import (
    "context"
    "fmt"
    ...
)

// 在 Handler struct 定义之后添加辅助函数
func getTenantIDFromContext(ctx context.Context) (uuid.UUID, error) {
    val := ctx.Value("tenant_id")
    if val == nil {
        return uuid.Nil, fmt.Errorf("tenant_id not found in context")
    }
    
    id, ok := val.(uuid.UUID)
    if !ok {
        return uuid.Nil, fmt.Errorf("tenant_id has invalid type: expected uuid.UUID, got %T", val)
    }
    
    if id == uuid.Nil {
        return uuid.Nil, fmt.Errorf("tenant_id is empty UUID")
    }
    
    return id, nil
}

// APIError 结构体和 writeErrorWithCode 方法
type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

const (
    ErrCodeUnauthorized  = "UNAUTHORIZED"
    ErrCodeBadRequest    = "BAD_REQUEST"
    ErrCodeInternalError = "INTERNAL_ERROR"
)

func (h *Handler) writeErrorWithCode(w http.ResponseWriter, status int, code, message string) {
    h.writeJSON(w, status, APIError{Code: code, Message: message})
}

// 更新后的 GetSummaryReport 示例
func (h *Handler) GetSummaryReport(w http.ResponseWriter, r *http.Request) {
    tenantID, err := getTenantIDFromContext(r.Context())
    if err != nil {
        h.logger.Warn("context validation failed", zap.Error(err), zap.String("path", r.URL.Path))
        h.writeErrorWithCode(w, http.StatusUnauthorized, ErrCodeUnauthorized, "Missing or invalid authentication")
        return
    }
    
    period := r.URL.Query().Get("period")
    if period == "" {
        h.writeError(w, http.StatusBadRequest, "period is required")
        return
    }

    report, err := h.svc.GetSummaryReport(r.Context(), tenantID, period)
    if err != nil {
        h.logger.Error("failed to get summary report", zap.Error(err))
        h.writeError(w, http.StatusInternalServerError, err.Error())
        return
    }

    h.writeJSON(w, http.StatusOK, report)
}
```

## 7. 后续建议

1. **中间件增强**: 确保认证中间件始终设置 tenant_id 到 context
2. **集成测试**: 添加端到端测试验证完整请求流程
3. **文档**: 更新 API 文档说明认证要求和错误响应格式
4. **监控**: 添加 metrics 监控认证失败率
5. **统一模式**: 将此修复模式推广到所有服务

---

**创建时间**: 2026-02-01
**优先级**: P0
**负责人**: 待分配
**状态**: 待开始
