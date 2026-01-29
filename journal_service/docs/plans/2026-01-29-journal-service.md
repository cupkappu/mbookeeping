# 复式记账服务 (Journal Service) 实现计划

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 构建一个多账户、多货币、复式记账、多租户的后端服务，支持精准记账、货币/商品隔离、多租户分隔。

**Architecture:**
- Go + gqlgen (GraphQL) + ClickHouse
- 层级架构：API → Service → Repository
- 多租户数据隔离：所有查询强制 tenant_id 过滤
- 复式记账核心约束：借贷平衡校验

**Tech Stack:**
- Language: Go 1.21+
- GraphQL: gqlgen (代码生成)
- Database: ClickHouse (clickhouse-go v2 driver)
- Auth: JWT + API Key
- Config: YAML
- Test: standard `testing` + testify

---

## 项目初始化

### Task 1: 初始化 Go Module 和目录结构

**Files:**
- Create: `go.mod`
- Create: `Makefile`
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Create: `configs/config.yaml`
- Create: `configs/config_test.yaml`
- Create: `README.md`

**Step 1: 创建项目根目录和 go.mod**

```bash
cd /Users/kifuko/dev/mbookeeping/journal_service
go mod init github.com/mbookeeping/journal_service
```

**Step 2: 编写 Makefile**

```makefile
.PHONY: init deps test lint run build

init:
	go mod tidy
	go install github.com/99designs/gqlgen@latest
	go install github.com/presslabs/controller-util/cmd/schemapasta@latest

deps:
	go mod tidy
	go get github.com/99designs/gqlgen@latest

test:
	go test ./... -v -cover

lint:
	golangci-lint run ./...

run:
	go run ./cmd/server/main.go

build:
	go build -o bin/server ./cmd/server
```

**Step 3: 创建配置文件**

```yaml
# configs/config.yaml
app:
  host: "0.0.0.0"
  port: 8080
  env: "development"

clickhouse:
  host: "localhost"
  port: 9000
  database: "journal_service"
  username: "default"
  password: ""
  dial_timeout: 10s
  max_open_conns: 25
  max_idle_conns: 5

auth:
  jwt_secret: "your-jwt-secret-key"
  api_key_header: "X-API-Key"
```

**Step 4: 编写配置加载代码**

```go
// internal/config/config.go
package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App        AppConfig        `yaml:"app"`
	ClickHouse ClickHouseConfig `yaml:"clickhouse"`
	Auth       AuthConfig       `yaml:"auth"`
}

type AppConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
}

type ClickHouseConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Database     string        `yaml:"database"`
	Username     string        `yaml:"username"`
	Password     string        `yaml:"password"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	MaxOpenConns int           `yaml:"max_open_conns"`
	MaxIdleConns int           `yaml:"max_idle_conns"`
}

type AuthConfig struct {
	JWTSecret      string `yaml:"jwt_secret"`
	APIKeyHeader   string `yaml:"api_key_header"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
```

**Step 5: 编写 main.go**

```go
// cmd/server/main.go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/mbookeeping/journal_service/internal/config"
)

func main() {
	cfgPath := "configs/config.yaml"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		cfgPath = envPath
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Starting server on %s:%d", cfg.App.Host, cfg.App.Port)
	log.Printf("Config loaded: env=%s, clickhouse=%s:%d", cfg.App.Env, cfg.ClickHouse.Host, cfg.ClickHouse.Port)

	// TODO: 初始化 GraphQL server
	_ = cfg

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Journal Service - OK"))
	})

	log.Fatal(http.ListenAndServe(cfg.App.Host+":"+string(rune(cfg.App.Port)), nil))
}
```

**Step 6: 运行检查**

```bash
go mod tidy
go build ./...
```

---

## Task 2: 定义数据模型 (Models)

**Files:**
- Create: `internal/models/tenant.go`
- Create: `internal/models/account.go`
- Create: `internal/models/journal.go`
- Create: `internal/models/types.go`
- Create: `internal/models/models_test.go`

**Step 1: 定义类型枚举**

```go
// internal/models/types.go
package models

type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeIncome    AccountType = "INCOME"
	AccountTypeExpense   AccountType = "EXPENSE"
)

func (t AccountType) IsValid() bool {
	switch t {
	case AccountTypeAsset, AccountTypeLiability, AccountTypeEquity,
		AccountTypeIncome, AccountTypeExpense:
		return true
	}
	return false
}

type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusInactive AccountStatus = "INACTIVE"
	AccountStatusClosed   AccountStatus = "CLOSED"
)

type EntryStatus string

const (
	EntryStatusDraft   EntryStatus = "DRAFT"
	EntryStatusPosted  EntryStatus = "POSTED"
	EntryStatusVoided  EntryStatus = "VOIDED"
)

type LineDirection string

const (
	LineDirectionDebit  LineDirection = "DEBIT"
	LineDirectionCredit LineDirection = "CREDIT"
)
```

**Step 2: 定义 Account 模型**

```go
// internal/models/account.go
package models

import (
	"time"
)

type Account struct {
	ID        string        `json:"id" ch:"id"`
	TenantID  string        `json:"tenantId" ch:"tenant_id"`
	Code      string        `json:"code" ch:"code"`
	Name      string        `json:"name" ch:"name"`
	Type      AccountType   `json:"type" ch:"type"`
	Currency  string        `json:"currency" ch:"currency"`
	Balance   float64       `json:"balance" ch:"balance"`
	Status    AccountStatus `json:"status" ch:"status"`
	CreatedAt time.Time     `json:"createdAt" ch:"created_at"`
	UpdatedAt time.Time     `json:"updatedAt" ch:"updated_at"`
}
```

**Step 3: 定义 Journal Entry 和 Line 模型**

```go
// internal/models/journal.go
package models

import (
	"time"
)

type JournalEntry struct {
	ID          string      `json:"id" ch:"id"`
	TenantID    string      `json:"tenantId" ch:"tenant_id"`
	Date        time.Time   `json:"date" ch:"date"`
	Description string      `json:"description" ch:"description"`
	Status      EntryStatus `json:"status" ch:"status"`
	CreatedAt   time.Time   `json:"createdAt" ch:"created_at"`
	UpdatedAt   time.Time   `json:"updatedAt" ch:"updated_at"`
}

type JournalLine struct {
	ID        string        `json:"id" ch:"id"`
	EntryID   string        `json:"entryId" ch:"entry_id"`
	AccountID string        `json:"accountId" ch:"account_id"`
	Direction LineDirection `json:"direction" ch:"direction"`
	Amount    float64       `json:"amount" ch:"amount"`
	Currency  string        `json:"currency" ch:"currency"`
	CreatedAt time.Time     `json:"createdAt" ch:"created_at"`
}
```

**Step 4: 定义 Tenant 模型**

```go
// internal/models/tenant.go
package models

import "time"

type Tenant struct {
	ID        string    `json:"id" ch:"id"`
	Name      string    `json:"name" ch:"name"`
	CreatedAt time.Time `json:"createdAt" ch:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" ch:"updated_at"`
}
```

**Step 5: 运行测试**

```bash
go test ./internal/models/... -v
```

---

## Task 3: ClickHouse Repository 层

**Files:**
- Create: `internal/repository/clickhouse.go`
- Create: `internal/repository/account.go`
- Create: `internal/repository/journal.go`
- Create: `internal/repository/tenant.go`
- Create: `internal/repository/repository_test.go`

**Step 1: ClickHouse 连接管理**

```go
// internal/repository/clickhouse.go
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/clickhouse/clickhouse-go/v2"
	"github.com/mbookeeping/journal_service/internal/config"
)

type ClickHouseRepo struct {
	db        clickhouse.Conn
	tenantID  string
}

func NewClickHouseRepo(cfg *config.ClickHouseConfig, tenantID string) (*ClickHouseRepo, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout: cfg.DialTimeout,
		Settings: clickhouse.Settings{
			"max_open_conns": cfg.MaxOpenConns,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to clickhouse: %w", err)
	}

	if err := conn.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping clickhouse: %w", err)
	}

	return &ClickHouseRepo{
		db:       conn,
		tenantID: tenantID,
	}, nil
}

func (r *ClickHouseRepo) Close() error {
	return r.db.Close()
}

func (r *ClickHouseRepo) DB() clickhouse.Conn {
	return r.db
}

func (r *ClickHouseRepo) TenantID() string {
	return r.tenantID
}

// Exec 执行 SQL（用于 migrations）
func (r *ClickHouseRepo) Exec(ctx context.Context, query string, args ...interface{}) error {
	_, err := r.db.Exec(ctx, query, args...)
	return err
}

// CreateDatabase 创建数据库
func (r *ClickHouseRepo) CreateDatabase(ctx context.Context, dbName string) error {
	return r.db.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName))
}
```

**Step 2: 账户 Repository**

```go
// internal/repository/account.go
package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/clickhouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
)

type AccountRepository struct {
	repo *ClickHouseRepo
}

func NewAccountRepository(repo *ClickHouseRepo) *AccountRepository {
	return &AccountRepository{repo: repo}
}

func (r *AccountRepository) tableName() string {
	return fmt.Sprintf("tenants_%s.accounts", r.repo.TenantID())
}

func (r *AccountRepository) Create(ctx context.Context, acc *models.Account) error {
	if acc.ID == "" {
		acc.ID = uuid.New().String()
	}
	acc.TenantID = r.repo.TenantID()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.tableName())

	return r.repo.DB().Exec(ctx, query,
		acc.ID,
		acc.TenantID,
		acc.Code,
		acc.Name,
		string(acc.Type),
		acc.Currency,
		acc.Balance,
		string(acc.Status),
		acc.CreatedAt,
		acc.UpdatedAt,
	)
}

func (r *AccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s
		WHERE id = ? AND tenant_id = ?
	`, r.tableName())

	var acc models.Account
	var tType, status string

	err := r.repo.DB().QueryRow(ctx, query, id, r.repo.TenantID()).Scan(
		&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
		&tType, &acc.Currency, &acc.Balance, &status,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err == clickhouse.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	acc.Type = models.AccountType(tType)
	acc.Status = models.AccountStatus(status)
	return &acc, nil
}

func (r *AccountRepository) List(ctx context.Context, filter AccountFilter) ([]*models.Account, error) {
	var conditions []string
	var args []interface{}

	conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.repo.TenantID()))

	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = '%s'", filter.Type))
	}
	if filter.Currency != "" {
		conditions = append(conditions, fmt.Sprintf("currency = '%s'", filter.Currency))
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = '%s'", filter.Status))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s
		%s
		ORDER BY code
	`, r.tableName(), whereClause)

	rows, err := r.repo.DB().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var acc models.Account
		var tType, status string
		if err := rows.Scan(
			&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
			&tType, &acc.Currency, &acc.Balance, &status,
			&acc.CreatedAt, &acc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		acc.Type = models.AccountType(tType)
		acc.Status = models.AccountStatus(status)
		accounts = append(accounts, &acc)
	}

	return accounts, rows.Err()
}

type AccountFilter struct {
	Type     string
	Currency string
	Status   string
}
```

**Step 3: 凭证 Repository**

```go
// internal/repository/journal.go
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
)

type JournalEntryRepository struct {
	repo *ClickHouseRepo
}

func NewJournalEntryRepository(repo *ClickHouseRepo) *JournalEntryRepository {
	return &JournalEntryRepository{repo: repo}
}

func (r *JournalEntryRepository) entriesTable() string {
	return fmt.Sprintf("tenants_%s.journal_entries", r.repo.TenantID())
}

func (r *JournalEntryRepository) linesTable() string {
	return fmt.Sprintf("tenants_%s.journal_lines", r.repo.TenantID())
}

func (r *JournalEntryRepository) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	entry.TenantID = r.repo.TenantID()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, date, description, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, r.entriesTable())

	return r.repo.DB().Exec(ctx, query,
		entry.ID,
		entry.TenantID,
		entry.Date,
		entry.Description,
		string(entry.Status),
		entry.CreatedAt,
		entry.UpdatedAt,
	)
}

func (r *JournalEntryRepository) CreateLine(ctx context.Context, line *models.JournalLine) error {
	if line.ID == "" {
		line.ID = uuid.New().String()
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (id, entry_id, account_id, direction, amount, currency, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, r.linesTable())

	return r.repo.DB().Exec(ctx, query,
		line.ID,
		line.EntryID,
		line.AccountID,
		string(line.Direction),
		line.Amount,
		line.Currency,
		line.CreatedAt,
	)
}

func (r *JournalEntryRepository) GetByID(ctx context.Context, id string) (*models.JournalEntry, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, created_at, updated_at
		FROM %s
		WHERE id = ? AND tenant_id = ?
	`, r.entriesTable())

	var entry models.JournalEntry
	var status string

	err := r.repo.DB().QueryRow(ctx, query, id, r.repo.TenantID()).Scan(
		&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
		&status, &entry.CreatedAt, &entry.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	entry.Status = models.EntryStatus(status)
	return &entry, nil
}

func (r *JournalEntryRepository) List(ctx context.Context, filter JournalEntryFilter) ([]*models.JournalEntry, error) {
	var conditions []string
	conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.repo.TenantID()))

	if !filter.From.IsZero() {
		conditions = append(conditions, fmt.Sprintf("date >= '%s'", filter.From.Format(time.RFC3339)))
	}
	if !filter.To.IsZero() {
		conditions = append(conditions, fmt.Sprintf("date <= '%s'", filter.To.Format(time.RFC3339)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, created_at, updated_at
		FROM %s
		%s
		ORDER BY date DESC, created_at DESC
	`, r.entriesTable(), whereClause)

	rows, err := r.repo.DB().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*models.JournalEntry
	for rows.Next() {
		var entry models.JournalEntry
		var status string
		if err := rows.Scan(
			&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
			&status, &entry.CreatedAt, &entry.UpdatedAt,
		); err != nil {
			return nil, err
		}
		entry.Status = models.EntryStatus(status)
		entries = append(entries, &entry)
	}

	return entries, rows.Err()
}

type JournalEntryFilter struct {
	From      time.Time
	To        time.Time
	AccountID string
}

func (r *JournalEntryRepository) GetLinesByEntryID(ctx context.Context, entryID string) ([]*models.JournalLine, error) {
	query := fmt.Sprintf(`
		SELECT id, entry_id, account_id, direction, amount, currency, created_at
		FROM %s
		WHERE entry_id = ?
		ORDER BY created_at
	`, r.linesTable())

	rows, err := r.repo.DB().Query(ctx, query, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []*models.JournalLine
	for rows.Next() {
		var line models.JournalLine
		var direction string
		if err := rows.Scan(
			&line.ID, &line.EntryID, &line.AccountID,
			&direction, &line.Amount, &line.Currency, &line.CreatedAt,
		); err != nil {
			return nil, err
		}
		line.Direction = models.LineDirection(direction)
		lines = append(lines, &line)
	}

	return lines, rows.Err()
}
```

**Step 4: 运行测试验证**

```bash
go build ./internal/repository/...
```

---

## Task 4: GraphQL Schema 定义

**Files:**
- Create: `internal/graphql/schema.graphqls`
- Create: `internal/graphql/resolver.go`
- Create: `internal/graphql/types_gen.go` (gqlgen 生成)

**Step 1: 定义完整 Schema**

```graphql
scalar Date
scalar Time
scalar Decimal

# 租户
type Tenant {
  id: ID!
  name: String!
  createdAt: Time!
}

# 账户类型
enum AccountType {
  ASSET
  LIABILITY
  EQUITY
  INCOME
  EXPENSE
}

# 账户状态
enum AccountStatus {
  ACTIVE
  INACTIVE
  CLOSED
}

# 账户
type Account {
  id: ID!
  tenantId: ID!
  code: String!
  name: String!
  type: AccountType!
  currency: String!
  balance: Decimal!
  status: AccountStatus!
  createdAt: Time!
  updatedAt: Time!
}

# 凭证状态
enum EntryStatus {
  DRAFT
  POSTED
  VOIDED
}

# 借贷方向
enum LineDirection {
  DEBIT
  CREDIT
}

# 分录
type JournalLine {
  id: ID!
  entryId: ID!
  accountId: ID!
  account: Account!
  direction: LineDirection!
  amount: Decimal!
  currency: String!
  createdAt: Time!
}

# 记账凭证
type JournalEntry {
  id: ID!
  tenantId: ID!
  date: Date!
  description: String
  status: EntryStatus!
  lines: [JournalLine!]!
  drTotal: Decimal!
  crTotal: Decimal!
  createdAt: Time!
  updatedAt: Time!
}

# 试算平衡表行
type TrialBalanceItem {
  accountId: ID!
  accountCode: String!
  accountName: String!
  accountType: AccountType!
  drBalance: Decimal!
  crBalance: Decimal!
  netBalance: Decimal!
}

# 输入类型
input CreateAccountInput {
  code: String!
  name: String!
  type: AccountType!
  currency: String!
}

input UpdateAccountInput {
  name: String
  status: AccountStatus
}

input JournalLineInput {
  accountId: ID!
  direction: LineDirection!
  amount: Decimal!
  currency: String!
}

input CreateJournalEntryInput {
  date: Date!
  description: String
  lines: [JournalLineInput!]!
}

# 查询
type Query {
  # 账户
  accounts(type: AccountType, currency: String, status: AccountStatus): [Account!]!
  account(id: ID!): Account

  # 凭证
  journalEntries(from: Date, to: Date, accountId: ID): [JournalEntry!]!
  journalEntry(id: ID!): JournalEntry

  # 试算平衡表
  trialBalance(date: Date!): [TrialBalanceItem!]!
}

# 变更
type Mutation {
  # 账户
  createAccount(input: CreateAccountInput!): Account!
  updateAccount(id: ID!, input: UpdateAccountInput!): Account!

  # 凭证
  createJournalEntry(input: CreateJournalEntryInput!): JournalEntry!
  postJournalEntry(id: ID!): JournalEntry!
}
```

**Step 2: gqlgen 配置**

```yaml
# gqlgen.yml
schema:
  - internal/graphql/schema.graphqls

exec:
  filename: internal/graphql/generated.go
  package: graphql

model:
  filename: internal/graphql/models_gen.go
  package: graphql

resolver:
  layout: follow-schema
  dir: internal/graphql
  package: graphql
  filename_template: "{name}.resolvers.go"

autobind: []

models:
  ID:
    model:
      - github.com/99designs/gqlgen/graphql.ID
  Int:
    model:
      - github.com/99designs/gqlgen/graphql.Int
  Date:
    model:
      - github.com/mbookeeping/journal_service/internal/graphql.ScalarDate
  Time:
    model:
      - github.com/99designs/gqlgen/graphql.Time
  Decimal:
    model:
      - github.com/mbookeeping/journal_service/internal/graphql.ScalarDecimal
```

**Step 3: 自定义 Scalar 实现**

```go
// internal/graphql/scalars.go
package graphql

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/shopspring/decimal"
)

func MarshalDate(t time.Time) graphql.Marshaler {
	return graphql.MarshalString(t.Format("2006-01-02"))
}

func UnmarshalDate(v interface{}) (time.Time, error) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, fmt.Errorf("Date must be a string")
	}
	return time.Parse("2006-01-02", s)
}

type ScalarDecimal struct {
	decimal.Decimal
}

func MarshalDecimal(d decimal.Decimal) graphql.Marshaler {
	return graphql.MarshalString(d.String())
}

func UnmarshalDecimal(v interface{}) (decimal.Decimal, error) {
	s, ok := v.(string)
	if !ok {
		return decimal.Zero, fmt.Errorf("Decimal must be a string")
	}
	return decimal.NewFromString(s)
}

func (d ScalarDecimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *ScalarDecimal) UnmarshalJSON(data []byte) error {
	s := string(data)
	s = strings.Trim(s, `"`)
	if s == "" || s == "null" {
		*d = ScalarDecimal{decimal.Zero}
		return nil
	}
	val, err := decimal.NewFromString(s)
	if err != nil {
		return err
	}
	*d = ScalarDecimal{val}
	return nil
}
```

---

## Task 5: Service 层

**Files:**
- Create: `internal/service/account.go`
- Create: `internal/service/journal.go`
- Create: `internal/service/service_test.go`

**Step 1: 账户 Service**

```go
// internal/service/account.go
package service

import (
	"context"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

type CreateAccountInput struct {
	Code     string
	Name     string
	Type     models.AccountType
	Currency string
}

func (s *AccountService) Create(ctx context.Context, tenantID string, input CreateAccountInput) (*models.Account, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()
	account := &models.Account{
		Code:      input.Code,
		Name:      input.Name,
		Type:      input.Type,
		Currency:  input.Currency,
		Balance:   0,
		Status:    models.AccountStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (i CreateAccountInput) Validate() error {
	if i.Code == "" {
		return ErrAccountCodeRequired
	}
	if i.Name == "" {
		return ErrAccountNameRequired
	}
	if !i.Type.IsValid() {
		return ErrInvalidAccountType
	}
	return nil
}

var (
	ErrAccountCodeRequired = &ValidationError{Field: "code", Message: "account code is required"}
	ErrAccountNameRequired = &ValidationError{Field: "name", Message: "account name is required"}
	ErrInvalidAccountType  = &ValidationError{Field: "type", Message: "invalid account type"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
```

**Step 2: 凭证 Service（含复式记账校验）**

```go
// internal/service/journal.go
package service

import (
	"context"
	"errors"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/repository"
	"github.com/shopspring/decimal"
)

type JournalEntryService struct {
	entryRepo *repository.JournalEntryRepository
	accountRepo *repository.AccountRepository
}

func NewJournalEntryService(entryRepo *repository.JournalEntryRepository, accountRepo *repository.AccountRepository) *JournalEntryService {
	return &JournalEntryService{
		entryRepo:   entryRepo,
		accountRepo: accountRepo,
	}
}

type CreateJournalEntryInput struct {
	Date        time.Time
	Description string
	Lines       []CreateJournalLineInput
}

type CreateJournalLineInput struct {
	AccountID string
	Direction models.LineDirection
	Amount    decimal.Decimal
	Currency  string
}

func (s *JournalEntryService) Create(ctx context.Context, tenantID string, input CreateJournalEntryInput) (*models.JournalEntry, error) {
	// 1. 验证输入
	if err := s.validateCreateInput(input); err != nil {
		return nil, err
	}

	// 2. 验证账户存在且属于当前租户
	if err := s.validateAccounts(ctx, input.Lines); err != nil {
		return nil, err
	}

	// 3. 验证货币一致性
	if err := s.validateCurrencyConsistency(input.Lines); err != nil {
		return nil, err
	}

	// 4. 验证借贷平衡
	if err := s.validateBalanced(input.Lines); err != nil {
		return nil, err
	}

	// 5. 创建凭证
	now := time.Now()
	entry := &models.JournalEntry{
		Date:        input.Date,
		Description: input.Description,
		Status:      models.EntryStatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.entryRepo.CreateEntry(ctx, entry); err != nil {
		return nil, err
	}

	// 6. 创建分录
	for _, lineInput := range input.Lines {
		line := &models.JournalLine{
			EntryID:   entry.ID,
			AccountID: lineInput.AccountID,
			Direction: lineInput.Direction,
			Amount:    lineInput.Amount.InexactFloat64(),
			Currency:  lineInput.Currency,
			CreatedAt: now,
		}
		if err := s.entryRepo.CreateLine(ctx, line); err != nil {
			return nil, err
		}
	}

	return entry, nil
}

func (s *JournalEntryService) validateCreateInput(input CreateJournalEntryInput) error {
	if input.Date.IsZero() {
		return ErrEntryDateRequired
	}
	if len(input.Lines) < 2 {
		return ErrEntryRequiresAtLeastTwoLines
	}
	return nil
}

func (s *JournalEntryService) validateAccounts(ctx context.Context, lines []CreateJournalLineInput) error {
	for _, line := range lines {
		acc, err := s.accountRepo.GetByID(ctx, line.AccountID)
		if err != nil {
			return err
		}
		if acc == nil {
			return ErrAccountNotFound
		}
	}
	return nil
}

func (s *JournalEntryService) validateCurrencyConsistency(lines []CreateJournalLineInput) error {
	if len(lines) == 0 {
		return nil
	}
	firstCurrency := lines[0].Currency
	for _, line := range lines[1:] {
		if line.Currency != firstCurrency {
			return ErrCurrencyMismatch
		}
	}
	return nil
}

func (s *JournalEntryService) validateBalanced(lines []CreateJournalLineInput) error {
	var drTotal, crTotal decimal.Decimal
	for _, line := range lines {
		amt := line.Amount
		if line.Direction == models.LineDirectionDebit {
			drTotal = drTotal.Add(amt)
		} else {
			crTotal = crTotal.Add(amt)
		}
	}
	if !drTotal.Equal(crTotal) {
		return ErrEntryNotBalanced
	}
	return nil
}

var (
	ErrEntryDateRequired          = &ValidationError{Field: "date", Message: "entry date is required"}
	ErrEntryRequiresAtLeastTwoLines = &ValidationError{Field: "lines", Message: "entry requires at least 2 lines"}
	ErrAccountNotFound            = &ValidationError{Field: "accountId", Message: "account not found"}
	ErrCurrencyMismatch           = &ValidationError{Field: "lines", Message: "all lines must use same currency"}
	ErrEntryNotBalanced           = &ValidationError{Field: "lines", Message: "debit and credit must balance"}
)
```

---

## Task 6: GraphQL Resolver 实现

**Files:**
- Modify: `internal/graphql/schema.resolvers.go`
- Create: `internal/graphql/middleware.go`

**Step 1: Resolver 实现**

```go
// internal/graphql/schema.resolvers.go
package graphql

import (
	"context"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/shopspring/decimal"
)

type Resolver struct {
	accountSvc *service.AccountService
	journalSvc *service.JournalEntryService
}

func NewResolver(accountSvc *service.AccountService, journalSvc *service.JournalEntryService) *Resolver {
	return &Resolver{
		accountSvc: accountSvc,
		journalSvc: journalSvc,
	}
}

type QueryResolver struct {
	*Resolver
}

type MutationResolver struct {
	*Resolver
}

func (r *Resolver) Query() QueryResolver {
	return QueryResolver{r}
}

func (r *Resolver) Mutation() MutationResolver {
	return MutationResolver{r}
}

func (r *QueryResolver) Accounts(ctx context.Context, typ *models.AccountType, currency *string, status *models.AccountStatus) ([]*models.Account, error) {
	filter := repository.AccountFilter{}
	if typ != nil {
		filter.Type = string(*typ)
	}
	if currency != nil {
		filter.Currency = *currency
	}
	if status != nil {
		filter.Status = string(*status)
	}
	return r.accountSvc.List(ctx, filter)
}

func (r *QueryResolver) JournalEntries(ctx context.Context, from *time.Time, to *time.Time, accountID *string) ([]*models.JournalEntry, error) {
	filter := repository.JournalEntryFilter{}
	if from != nil {
		filter.From = *from
	}
	if to != nil {
		filter.To = *to
	}
	if accountID != nil {
		filter.AccountID = *accountID
	}
	return r.journalSvc.List(ctx, filter)
}

func (r *MutationResolver) CreateAccount(ctx context.Context, input service.CreateAccountInput) (*models.Account, error) {
	tenantID := GetTenantID(ctx)
	return r.accountSvc.Create(ctx, tenantID, input)
}

func (r *MutationResolver) CreateJournalEntry(ctx context.Context, input service.CreateJournalEntryInput) (*models.JournalEntry, error) {
	tenantID := GetTenantID(ctx)
	return r.journalSvc.Create(ctx, tenantID, input)
}
```

**Step 2: 租户上下文中间件**

```go
// internal/graphql/middleware.go
package graphql

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const TenantIDKey contextKey = "tenantID"

func GetTenantID(ctx context.Context) string {
	if id := ctx.Value(TenantIDKey); id != nil {
		return id.(string)
	}
	return ""
}

// AuthMiddleware 从 JWT 或 API Key 提取租户信息
func AuthMiddleware(jwtSecret, apiKeyHeader string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// 优先从 JWT Authorization header 提取
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token := strings.TrimPrefix(authHeader, "Bearer ")
				tenantID, err := parseJWT(token, jwtSecret)
				if err == nil && tenantID != "" {
					ctx = context.WithValue(ctx, TenantIDKey, tenantID)
				}
			}

			// 如果 JWT 没有，尝试 API Key
			if tenantID := GetTenantID(ctx); tenantID == "" {
				apiKey := r.Header.Get(apiKeyHeader)
				if apiKey != "" {
					tenantID, err := lookupTenantByAPIKey(apiKey)
					if err == nil && tenantID != "" {
						ctx = context.WithValue(ctx, TenantIDKey, tenantID)
					}
				}
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseJWT(token, secret string) (string, error) {
	// 实现 JWT 解析逻辑
	// 返回 tenantID (可放在 claims 中)
	return "", nil
}

func lookupTenantByAPIKey(apiKey string) (string, error) {
	// 从数据库或缓存中查找 API Key 对应的租户
	return "", nil
}
```

---

## Task 7: 数据库初始化 (Migrations)

**Files:**
- Create: `migrations/001_init_schema.sql`
- Create: `cmd/migrate/main.go`

**Step 1: Migration SQL**

```sql
-- migrations/001_init_schema.sql

-- 创建数据库
CREATE DATABASE IF NOT EXISTS journal_service;

-- 为每个租户创建独立的 schema（ClickHouse 使用 Database 作为命名空间）
-- 这里使用前缀方案：tenants_{tenant_id}

-- 创建 tenants 管理表
CREATE TABLE IF NOT EXISTS journal_service.tenants (
    id String,
    name String,
    created_at DateTime,
    updated_at DateTime,
    PRIMARY KEY (id)
) ENGINE = ReplacingMergeTree(updated_at)
ORDER BY id;

-- 账户表模板（实际使用时替换 {tenant_id}）
CREATE TABLE IF NOT EXISTS journal_service.tenants_{tenant_id}.accounts (
    id String,
    tenant_id String,
    code String,
    name String,
    type String,
    currency String,
    balance Decimal(18, 4),
    status String,
    created_at DateTime,
    updated_at DateTime,
    PRIMARY KEY (id),
    INDEX idx_code (code) TYPE bloom_filter,
    INDEX idx_type (type) TYPE set(100)
) ENGINE = ReplacingMergeTree(updated_at)
ORDER BY (tenant_id, code);

-- 凭证表
CREATE TABLE IF NOT EXISTS journal_service.tenants_{tenant_id}.journal_entries (
    id String,
    tenant_id String,
    date Date,
    description String,
    status String,
    created_at DateTime,
    updated_at DateTime,
    PRIMARY KEY (id),
    INDEX idx_date (date) TYPE minmax,
    INDEX idx_status (status) TYPE set(3)
) ENGINE = ReplacingMergeTree(updated_at)
ORDER BY (tenant_id, date, id);

-- 分录表
CREATE TABLE IF NOT EXISTS journal_service.tenants_{tenant_id}.journal_lines (
    id String,
    entry_id String,
    account_id String,
    direction String,
    amount Decimal(18, 4),
    currency String,
    created_at DateTime,
    PRIMARY KEY (id),
    INDEX idx_entry (entry_id) TYPE bloom_filter,
    INDEX idx_account (account_id) TYPE bloom_filter
) ENGINE = ReplacingMergeTree(created_at)
ORDER BY (entry_id, account_id, direction);
```

**Step 2: Migration 工具**

```go
// cmd/migrate/main.go
package main

import (
	"context"
	"flag"
	"log"
	"strings"

	"github.com/clickhouse/clickhouse-go/v2"
	"github.com/mbookeeping/journal_service/internal/config"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	tenantID := flag.String("tenant", "", "tenant ID to create schema for")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.ClickHouse.Host, cfg.ClickHouse.Port)},
		Auth: clickhouse.Auth{
			Database: "journal_service",
			Username: cfg.ClickHouse.Username,
			Password: cfg.ClickHouse.Password,
		},
	})
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()

	if *tenantID == "" {
		// 创建 tenants 表
		if err := conn.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS journal_service.tenants (
				id String,
				name String,
				created_at DateTime,
				updated_at DateTime,
				PRIMARY KEY (id)
			) ENGINE = ReplacingMergeTree(updated_at)
			ORDER BY id
		`); err != nil {
			log.Fatalf("Failed to create tenants table: %v", err)
		}
		log.Println("Created tenants table")
	} else {
		// 为指定租户创建 schema
		dbName := fmt.Sprintf("tenants_%s", *tenantID)
		if err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", dbName)); err != nil {
			log.Fatalf("Failed to create tenant database: %v", err)
		}
		log.Printf("Created tenant database: %s", dbName)
	}
}
```

---

## Task 8: 集成测试

**Files:**
- Create: `tests/integration/api_test.go`
- Create: `tests/integration/journal_test.go`
- Create: `tests/mocks/repository.go`

**Step 1: Mock Repository**

```go
// tests/mocks/repository.go
package mocks

import (
	"context"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
)

type MockAccountRepository struct {
	accounts map[string]*models.Account
}

func NewMockAccountRepository() *MockAccountRepository {
	return &MockAccountRepository{
		accounts: make(map[string]*models.Account),
	}
}

func (m *MockAccountRepository) Create(ctx context.Context, acc *models.Account) error {
	m.accounts[acc.ID] = acc
	return nil
}

func (m *MockAccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	return m.accounts[id], nil
}
```

**Step 2: API 测试**

```go
// tests/integration/journal_test.go
package integration

import (
	"context"
	"testing"
	"time"

	"github.com/mbookeeping/journal_service/internal/models"
	"github.com/mbookeeping/journal_service/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJournalEntryService_Create_Balanced(t *testing.T) {
	ctx := context.Background()
	entrySvc := setupTestService(t)

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: "Test entry",
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
		},
	}

	entry, err := entrySvc.Create(ctx, "tenant-1", input)
	require.NoError(t, err)
	assert.NotEmpty(t, entry.ID)
	assert.Equal(t, models.EntryStatusDraft, entry.Status)
}

func TestJournalEntryService_Create_Unbalanced(t *testing.T) {
	ctx := context.Background()
	entrySvc := setupTestService(t)

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: "Unbalanced entry",
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(900), // 不平衡
				Currency:  "USD",
			},
		},
	}

	_, err := entrySvc.Create(ctx, "tenant-1", input)
	assert.ErrorIs(t, err, service.ErrEntryNotBalanced)
}

func TestJournalEntryService_Create_CurrencyMismatch(t *testing.T) {
	ctx := context.Background()
	entrySvc := setupTestService(t)

	input := service.CreateJournalEntryInput{
		Date:        time.Now(),
		Description: "Currency mismatch entry",
		Lines: []service.CreateJournalLineInput{
			{
				AccountID: "acc-1",
				Direction: models.LineDirectionDebit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "USD",
			},
			{
				AccountID: "acc-2",
				Direction: models.LineDirectionCredit,
				Amount:    decimal.NewFromFloat(1000),
				Currency:  "EUR", // 货币不一致
			},
		},
	}

	_, err := entrySvc.Create(ctx, "tenant-1", input)
	assert.ErrorIs(t, err, service.ErrCurrencyMismatch)
}
```

---

## 计划完成摘要

**执行顺序：**
1. Task 1: 项目初始化（Makefile, Config, Main）
2. Task 2: 数据模型定义
3. Task 3: ClickHouse Repository 层
4. Task 4: GraphQL Schema + gqlgen 配置
5. Task 5: Service 层（核心业务逻辑）
6. Task 6: GraphQL Resolver 实现
7. Task 7: 数据库 Migration 工具
8. Task 8: 集成测试

**总任务数：8 个**
**预计提交次数：8-10 次（按任务拆分）**

---

**Plan complete and saved to `docs/plans/2026-01-29-journal-service.md`.**

### Two execution options:

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

**Which approach?**
