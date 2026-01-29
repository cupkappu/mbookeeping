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
