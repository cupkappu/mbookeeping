# Agent P2: 代码质量改进详细计划

**创建日期:** 2026-02-01  
**任务类型:** 代码质量修复  
**状态:** 规划阶段

---

## 1. 概述

本计划针对三个代码质量问题：
- 测试中的 `t.Skip()` 移除
- HTTP 资源未正确关闭
- TRASH 目录清理

---

## 2. 3.1 t.Skip() 移除计划

### 2.1 问题总览

| 文件 | 跳过行数 | 跳过原因 |
|------|----------|----------|
| `rate_service/tests/e2e/main_test.go` | 319, 397 | 服务器启动失败 |
| `rate_service/tests/e2e/cache_test.go` | 22, 62 | 服务器未运行 |
| `journal_service/tests/e2e/account_test.go` | 62 | 重复代码检查未实现 |

### 2.2 详细分析与修复策略

#### 2.2.1 rate_service/tests/e2e/main_test.go

**问题分析:**
- 行 319: `t.Skip("Server start failure")`
- 行 397: `t.Skip("Server start failure")`

**根因分析:**
需要先阅读该文件了解服务器启动逻辑，判断是测试环境问题还是代码问题。

**修复策略:** 优先修复服务器启动问题

**具体修复步骤:**
1. 阅读 `main_test.go` 文件
2. 分析服务器启动失败的具体原因
3. 修复启动逻辑或测试前置条件
4. 移除 `t.Skip()` 调用
5. 验证测试可以正常执行

**时间估算:** 2-3 小时

---

#### 2.2.2 rate_service/tests/e2e/cache_test.go

**问题分析:**
- 行 22: `t.Skip("Server not running")`
- 行 62: `t.Skip("Server not running")`

**根因分析:**
该测试依赖于外部 Redis 服务器或测试服务器。检查是否需要：
- 启动测试服务器
- 使用 mock 替代
- 修复服务器配置

**修复策略:** 根据实际情况选择方案

**具体修复步骤:**
1. 阅读 `cache_test.go` 文件
2. 确定依赖的服务类型（Redis/其他）
3. 检查 docker-compose 配置
4. 修复服务依赖或使用 mock
5. 移除 `t.Skip()` 调用
6. 验证测试通过

**时间估算:** 1.5-2 小时

---

#### 2.2.3 journal_service/tests/e2e/account_test.go

**问题分析:**
- 行 62: `t.Skip("Duplicate code check not implemented")`

**根因分析:**
这是一个功能未实现导致的跳过。需要评估该功能的重要性：
- 如果是核心功能，需要实现
- 如果是辅助功能，可以转换为 TODO 注释

**修复策略:** 转换为 TODO 注释而非跳过测试

**具体修复步骤:**
1. 阅读 `account_test.go` 文件
2. 理解重复代码检查的业务需求
3. 将 `t.Skip()` 替换为详细 TODO 注释
4. 记录该功能待实现
5. 保持测试结构但跳过执行

**时间估算:** 0.5 小时

---

### 2.3 t.Skip() 修复决策矩阵

| 问题 | 优先级 | 策略 | 原因 |
|------|--------|------|------|
| main_test.go 服务器启动 | 高 | 修复问题 | 核心基础设施问题 |
| cache_test.go 服务器依赖 | 中 | 修复/使用 mock | 测试环境问题 |
| account_test.go 功能未实现 | 低 | 转换为 TODO | 功能需求不明确 |

---

## 3. 3.2 资源关闭修复计划

### 3.1 问题总览

| 文件 | 问题行 | HTTP 响应体 |
|------|--------|-------------|
| `rate_service/internal/provider/cryptocompare.go` | 155, 182 | 未关闭 |
| `rate_service/internal/provider/frankfurter.go` | 155 | 未关闭 |

### 3.2 详细修复方案

#### 3.2.1 cryptocompare.go 修复

**文件位置:** `rate_service/internal/provider/cryptocompare.go`

**问题行 155:**
```go
// 当前代码 (示例)
resp, err := http.Get(url)
data, err := io.ReadAll(resp.Body)
// 缺少: resp.Body.Close()
```

**修复代码:**
```go
resp, err := http.Get(url)
if err != nil {
    return nil, err
}
defer resp.Body.Close()  // 添加资源关闭
data, err := io.ReadAll(resp.Body)
```

**问题行 182:** 同上模式，使用 `defer resp.Body.Close()`

**统一资源管理模式:**
```go
func (p *CryptocompareProvider) FetchRate(from, to string) (*Rate, error) {
    url := p.buildURL(from, to)
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()  // 统一模式

    // 后续处理...
}
```

**时间估算:** 0.5 小时

---

#### 3.2.2 frankfurter.go 修复

**文件位置:** `rate_service/internal/provider/frankfurter.go`

**问题行 155:**
与 cryptocompare.go 相同模式

**修复代码:**
```go
resp, err := http.Get(url)
if err != nil {
    return nil, err
}
defer resp.Body.Close()  // 添加资源关闭
```

**时间估算:** 0.5 小时

---

### 3.3 统一资源管理规范

**Go HTTP 资源管理最佳实践:**

```go
// 标准模式
resp, err := http.Do(req)
if err != nil {
    return err
}
defer resp.Body.Close()

// 或使用 golang.org/x/net/html/charset 的方式
func fetchWithTimeout(url string) ([]byte, error) {
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
    }

    return io.ReadAll(resp.Body)
}
```

---

## 4. 3.3 TRASH 清理计划

### 4.1 问题总览

| 文件 | 路径 | 建议操作 |
|------|------|----------|
| `clickhouse-users.xml` | `journal_service/TRASH/` | 删除或移出版本控制 |
| `config_check_test.go` | `journal_service/TRASH/` | 删除 |
| `debug_test.go` | `journal_service/TRASH/` | 删除 |
| `coverage.out` | `journal_service/TRASH/` | 删除 |

### 4.2 详细清理决策

#### 4.2.1 clickhouse-users.xml

**当前状态:** 位于 TRASH 目录

**决策:** 删除

**理由:**
- 已在 TRASH 目录表示废弃
- 配置文件应从源码或配置管理获取
- 不应保留在版本控制中

**清理步骤:**
1. 确认文件内容不包含敏感信息
2. 删除文件: `rm journal_service/TRASH/clickhouse-users.xml`
3. 提交变更到版本控制

**时间估算:** 0.25 小时

---

#### 4.2.2 config_check_test.go

**当前状态:** 位于 TRASH 目录

**决策:** 删除

**理由:**
- 测试文件废弃
- 如需测试配置，应在主测试文件中实现
- TRASH 目录本身就是清理目标

**清理步骤:**
1. 确认无其他地方引用
2. 删除文件: `rm journal_service/TRASH/config_check_test.go`
3. 验证测试套件仍能正常运行

**时间估算:** 0.25 小时

---

#### 4.2.3 debug_test.go

**当前状态:** 位于 TRASH 目录

**决策:** 删除

**理由:**
- 调试代码不应进入版本控制
- 如需调试功能，应使用正式的调试工具或日志

**清理步骤:**
1. 确认无其他地方引用
2. 删除文件: `rm journal_service/TRASH/debug_test.go`
3. 验证测试套件仍能正常运行

**时间估算:** 0.25 小时

---

#### 4.2.4 coverage.out

**当前状态:** 位于 TRASH 目录

**决策:** 删除

**理由:**
- 覆盖率报告应由 CI/CD 自动生成
- 不应手动提交到版本控制
- 文件体积可能较大

**清理步骤:**
1. 删除文件: `rm journal_service/TRASH/coverage.out`
2. 添加 `.gitignore` 规则（如果尚未存在）

**时间估算:** 0.25 小时

---

### 4.3 清理后状态

**预期 TRASH 目录内容:**
```
journal_service/TRASH/
├── TRASH-FILES.md  (保留，说明目录用途)
```

**后续建议:**
- 考虑完全移除 TRASH 目录
- 或添加明确的清理策略文档

---

## 5. 验证方法

### 5.1 t.Skip() 移除验证

```bash
# 运行 rate_service 测试
cd rate_service && make test

# 运行 journal_service 测试
cd journal_service && make test

# 检查测试通过率
# 预期: 无 t.Skip() 导致的大量跳过
```

**成功标准:**
- 移除 t.Skip() 的测试能够正常执行
- 测试通过率 ≥ 90%

---

### 5.2 资源关闭验证

**代码审查:**
- 检查新代码是否包含 `defer resp.Body.Close()`
- 确认无资源泄漏模式

**静态分析:**
```bash
# 使用 go vet 检查资源泄漏
go vet ./rate_service/...
```

**成功标准:**
- 所有 HTTP 响应体正确关闭
- `go vet` 无警告

---

### 5.3 TRASH 清理验证

```bash
# 检查 TRASH 目录内容
ls -la journal_service/TRASH/

# 预期输出:
# total 8
# drwxr-xr-x   2 user  staff   64  date  .
# drwxr-xr-x   4 user  staff  256  date  ..
# -rw-r--r--  1 user  staff    0  date  TRASH-FILES.md
```

**成功标准:**
- TRASH 目录仅保留 TRASH-FILES.md
- 清理的文件已从版本控制中移除

---

## 6. 时间估算汇总

| 子任务 | 预估时间 | 优先级 |
|--------|----------|--------|
| main_test.go 修复 | 2-3 小时 | 高 |
| cache_test.go 修复 | 1.5-2 小时 | 中 |
| account_test.go 处理 | 0.5 小时 | 低 |
| cryptocompare.go 资源关闭 | 0.5 小时 | 高 |
| frankfurter.go 资源关闭 | 0.5 小时 | 高 |
| TRASH 文件清理 (4个) | 1 小时 | 中 |
| 验证与测试 | 1.5 小时 | - |

**总计预估时间:** 7.5-9 小时

**建议执行计划:**
- 第一天: t.Skip() 修复 (5-6 小时)
- 第二天: 资源关闭修复 + TRASH 清理 (2.5 小时)
- 验证与收尾: 1 小时

---

## 7. 风险与注意事项

### 7.1 潜在风险

1. **服务器启动问题** 可能需要基础设施变更
2. **cache_test.go** 可能需要 Docker 配置更新
3. **TRASH 文件** 可能被其他代码引用

### 7.2 缓解措施

1. 每个修复前先备份原文件
2. 分支开发，PR 审核后再合并
3. 保持测试套件始终可运行

### 7.3 回滚方案

```bash
# 回滚单个文件
git checkout HEAD -- path/to/file

# 回滚整个变更
git reset --hard HEAD^
```

---

## 8. 后续建议

1. **添加 CI 检查:** 在 CI 中禁止 `t.Skip()` 使用（除非有明确理由）
2. **资源管理 Lint:** 使用静态分析工具检测资源泄漏
3. **TRASH 目录策略:** 明确 TRASH 目录的维护策略或完全移除

---

**计划创建完成**
