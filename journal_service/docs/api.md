# Journal Service API Reference

> Version: 1.0.0
> Last Updated: 2026-01-29
> Framework: gqlgen (Go)

## Overview

A multi-tenant, multi-currency, double-entry bookkeeping service designed for personal financial analysis. The system provides precise accounting, currency/commodity isolation, and strict tenant data separation.

### Core Features

- **Double-Entry Accounting**: Every transaction must balance (debits = credits)
- **Multi-Currency Support**: Each entry uses a single currency (no currency mixing within an entry)
- **Multi-Tenancy**: Complete data isolation between tenants
- **Account Types**: ASSET, LIABILITY, EQUITY, INCOME, EXPENSE

### Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.21+ |
| GraphQL | gqlgen |
| Database | ClickHouse |
| Authentication | JWT + API Key |

### Base URLs

| Environment | URL |
|-------------|-----|
| Development | `http://localhost:8080/graphql` |
| Playground | `http://localhost:8080/` (dev only) |

---

## Authentication

All API requests require authentication. Two methods are supported:

### Method 1: Bearer Token (JWT)

```http
Authorization: Bearer <your-jwt-token>
```

The JWT token must contain the `tenant_id` in its claims.

### Method 2: API Key

```http
X-API-Key: <your-api-key>
```

---

## Quick Start

### 1. Create an Account

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{
    "query": "mutation { createAccount(input: { code: \"1001\", name: \"Cash\", type: ASSET, currency: \"USD\" }) { id code name balance } }"
  }'
```

### 2. Create a Journal Entry

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{
    "query": "mutation { createJournalEntry(input: { date: \"2026-01-29\", description: \"Received payment\", lines: [{ accountId: \"<account-id>\", direction: DEBIT, amount: \"1000.00\", currency: \"USD\" }, { accountId: \"<account-id>\", direction: CREDIT, amount: \"1000.00\", currency: \"USD\" }] }) { id status drTotal crTotal } }"
  }'
```

### 3. Query Accounts

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{"query": "{ accounts { id code name balance } }"}'
```

---

## Schema

### Enums

#### AccountType

Account classification following standard accounting principles.

| Value | Description | Accounting Direction | Normal Balance |
|-------|-------------|---------------------|----------------|
| `ASSET` | Resources owned (cash, receivables) | 借方增加 / Debit increases | Debit |
| `LIABILITY` | Obligations owed (payables, loans) | 贷方增加 / Credit increases | Credit |
| `EQUITY` | Owner's claim (capital, retained earnings) | 贷方增加 / Credit increases | Credit |
| `INCOME` | Revenue earned from operations | 贷方增加 / Credit increases | Credit |
| `EXPENSE` | Costs incurred in operations | 借方增加 / Debit increases | Debit |

#### AccountStatus

| Value | Description | Chinese |
|-------|-------------|---------|
| `ACTIVE` | Account is active and can be used in transactions | 正常可用 |
| `INACTIVE` | Account is temporarily disabled | 暂停使用 |
| `CLOSED` | Account is permanently closed | 已关闭 |

#### EntryStatus

| Value | Description | Chinese |
|-------|-------------|---------|
| `DRAFT` | Entry is being edited, not yet finalized | 草稿 |
| `POSTED` | Entry is finalized and affects account balances | 已过账 |
| `VOIDED` | Entry is cancelled (original entry preserved) | 已作废 |

#### LineDirection

| Value | Description | Chinese | Accounting Effect |
|-------|-------------|---------|-------------------|
| `DEBIT` | Debit entry | 借方 | Assets +, Expenses +, Liab -, Income - |
| `CREDIT` | Credit entry | 贷方 | Assets -, Expenses -, Liab +, Income + |

---

### Object Types

#### Tenant

Represents a tenant (user or organization) in the multi-tenant system.

| Field | Type | Description |
|-------|------|-------------|
| `id` | ID! | Unique identifier |
| `name` | String! | Display name |
| `createdAt` | Time! | Creation timestamp |

#### Account

Represents a ledger account within a tenant's chart of accounts.

| Field | Type | Description |
|-------|------|-------------|
| `id` | ID! | Unique identifier (UUID) |
| `tenantId` | ID! | Tenant identifier |
| `code` | String! | Account code (e.g., '1001') |
| `name` | String! | Account name |
| `type` | AccountType! | Account classification |
| `currency` | String! | ISO 4217 currency code |
| `balance` | Decimal! | Current balance |
| `status` | AccountStatus! | Account status |
| `createdAt` | Time! | Creation timestamp |
| `updatedAt` | Time! | Last update timestamp |

#### JournalEntry

A complete double-entry transaction (voucher).

| Field | Type | Description |
|-------|------|-------------|
| `id` | ID! | Unique identifier (UUID) |
| `tenantId` | ID! | Tenant identifier |
| `date` | Date! | Transaction date |
| `description` | String | Transaction description |
| `status` | EntryStatus! | Current status |
| `lines` | [JournalLine!]! | Line items |
| `drTotal` | Decimal! | Total debit amount |
| `crTotal` | Decimal! | Total credit amount |
| `createdAt` | Time! | Creation timestamp |
| `updatedAt` | Time! | Last update timestamp |

#### JournalLine

A single line item within a journal entry.

| Field | Type | Description |
|-------|------|-------------|
| `id` | ID! | Unique identifier (UUID) |
| `entryId` | ID! | Parent entry ID |
| `accountId` | ID! | Target account ID |
| `account` | Account! | Resolved account |
| `direction` | LineDirection! | DEBIT or CREDIT |
| `amount` | Decimal! | Line amount |
| `currency` | String! | Currency code |
| `createdAt` | Time! | Creation timestamp |

#### TrialBalanceItem

A line item in the trial balance report.

| Field | Type | Description |
|-------|------|-------------|
| `accountId` | ID! | Account identifier |
| `accountCode` | String! | Account code |
| `accountName` | String! | Account name |
| `accountType` | AccountType! | Account type |
| `drBalance` | Decimal! | Total debit balance |
| `crBalance` | Decimal! | Total credit balance |
| `netBalance` | Decimal! | Net balance |

---

### Input Types

#### CreateAccountInput

```graphql
input CreateAccountInput {
  code: String!      # Account code (unique within tenant)
  name: String!      # Account name (2-100 chars)
  type: AccountType! # Account classification
  currency: String!  # ISO 4217 currency code
}
```

#### UpdateAccountInput

```graphql
input UpdateAccountInput {
  name: String          # New name (optional)
  status: AccountStatus # New status (optional)
}
```

#### JournalLineInput

```graphql
input JournalLineInput {
  accountId: ID!              # Target account ID
  direction: LineDirection!   # DEBIT or CREDIT
  amount: Decimal!            # Positive number
  currency: String!           # ISO 4217 currency code
}
```

#### CreateJournalEntryInput

```graphql
input CreateJournalEntryInput {
  date: Date!                      # Transaction date
  description: String              # Transaction memo
  lines: [JournalLineInput!]!      # Line items (min 2)
```

---

## Queries

All queries are scoped to the authenticated tenant.

### accounts

Retrieves a list of accounts with optional filters.

**Signature:**
```graphql
accounts(
  type: AccountType
  currency: String
  status: AccountStatus
): [Account!]!
```

**Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `type` | AccountType | No | - | Filter by account type |
| `currency` | String | No | - | Filter by currency code |
| `status` | AccountStatus | No | ACTIVE | Filter by status |

**Response:** Array of `Account` objects.

**Examples:**

```graphql
# Get all active asset accounts in USD
query GetAssetAccounts {
  accounts(type: ASSET, currency: "USD", status: ACTIVE) {
    id
    code
    name
    balance
  }
}
```

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ accounts(type: ASSET, currency: \"USD\") { id code name balance } }"
  }'
```

---

### account

Retrieves a single account by ID.

**Signature:**
```graphql
account(id: ID!): Account
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | ID! | Yes | Account ID (UUID) |

**Response:** Single `Account` object, or `null` if not found.

**Example:**
```graphql
query GetAccount {
  account(id: "550e8400-e29b-41d4-a716-446655440000") {
    id
    code
    name
    type
    currency
    balance
    createdAt
  }
}
```

---

### journalEntries

Retrieves journal entries with optional filters.

**Signature:**
```graphql
journalEntries(
  from: Date
  to: Date
  accountId: ID
): [JournalEntry!]!
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `from` | Date | No | Start date (inclusive) |
| `to` | Date | No | End date (inclusive) |
| `accountId` | ID | No | Filter by specific account |

**Response:** Array of `JournalEntry` objects, ordered by date (descending).

**Examples:**

```graphql
# Get entries for January 2026
query GetJanuaryEntries {
  journalEntries(from: "2026-01-01", to: "2026-01-31") {
    id
    date
    description
    status
    drTotal
    crTotal
    lines {
      accountId
      direction
      amount
    }
  }
}
```

```bash
# Get entries for date range
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "{ journalEntries(from: \"2026-01-01\", to: \"2026-01-31\") { id date description status } }"
  }'
```

---

### journalEntry

Retrieves a single journal entry by ID.

**Signature:**
```graphql
journalEntry(id: ID!): JournalEntry
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | ID! | Yes | Journal entry ID (UUID) |

**Response:** Single `JournalEntry` object with populated `lines`, or `null` if not found.

**Example:**
```graphql
query GetJournalEntry {
  journalEntry(id: "550e8400-e29b-41d4-a716-446655440000") {
    id
    date
    description
    status
    drTotal
    crTotal
    lines {
      id
      account {
        code
        name
      }
      direction
      amount
      currency
    }
  }
}
```

---

### trialBalance

Generates a trial balance report for a given date.

**Signature:**
```graphql
trialBalance(date: Date!): [TrialBalanceItem!]!
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `date` | Date! | Yes | As-of date for trial balance |

**Response:** Array of `TrialBalanceItem` objects showing all account balances.

**Example:**
```graphql
query GetTrialBalance {
  trialBalance(date: "2026-01-31") {
    accountId
    accountCode
    accountName
    accountType
    drBalance
    crBalance
    netBalance
  }
}
```

---

## Mutations

All mutations are scoped to the authenticated tenant.

### createAccount

Creates a new account in the chart of accounts.

**Signature:**
```graphql
createAccount(input: CreateAccountInput!): Account!
```

**Input Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `code` | String! | Yes | Account code (unique within tenant) |
| `name` | String! | Yes | Account name |
| `type` | AccountType! | Yes | Account classification |
| `currency` | String! | Yes | Currency code |

**Response:** The created `Account` object.

**Errors:**
- `ACCOUNT_CODE_REQUIRED`: Account code is empty
- `ACCOUNT_NAME_REQUIRED`: Account name is empty
- `INVALID_ACCOUNT_TYPE`: Account type is not valid

**Example:**
```graphql
mutation CreateAccount {
  createAccount(input: {
    code: "1201"
    name: "Accounts Receivable"
    type: ASSET
    currency: "USD"
  }) {
    id
    code
    name
    balance
  }
}
```

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{
    "query": "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name } }",
    "variables": {
      "input": {
        "code": "1201",
        "name": "Accounts Receivable",
        "type": "ASSET",
        "currency": "USD"
      }
    }
  }'
```

---

### updateAccount

Updates an existing account's name or status.

**Signature:**
```graphql
updateAccount(id: ID!, input: UpdateAccountInput!): Account!
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | ID! | Yes | Account ID to update |
| `input` | UpdateAccountInput! | Yes | Update parameters |

**Response:** The updated `Account` object.

**Notes:**
- Only `name` and `status` fields can be updated
- Cannot change `code`, `type`, or `currency` after creation

**Example:**
```graphql
mutation UpdateAccount {
  updateAccount(id: "550e8400-e29b-41d4-a716-446655440000", input: {
    status: INACTIVE
  }) {
    id
    name
    status
    updatedAt
  }
}
```

---

### createJournalEntry

Creates a new journal entry with line items.

**Signature:**
```graphql
createJournalEntry(input: CreateJournalEntryInput!): JournalEntry!
```

**Input Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `date` | Date! | Yes | Transaction date |
| `description` | String | No | Transaction memo |
| `lines` | [JournalLineInput!]! | Yes | Line items (min 2) |

**Validation Rules:**
1. At least 2 line items required
2. All line items must use the same currency
3. Total debits must equal total credits
4. All referenced accounts must exist and belong to the tenant

**Response:** The created `JournalEntry` object with status `DRAFT`.

**Errors:**
- `ENTRY_DATE_REQUIRED`: Date is not specified
- `ENTRY_REQUIRES_AT_LEAST_TWO_LINES`: Less than 2 line items
- `ACCOUNT_NOT_FOUND`: Referenced account does not exist
- `CURRENCY_MISMATCH`: Line items use different currencies
- `ENTRY_NOT_BALANCED`: Debits do not equal credits

**Example:**
```graphql
mutation CreateJournalEntry {
  createJournalEntry(input: {
    date: "2026-01-15"
    description: "Paid rent for January"
    lines: [
      {
        accountId: "acc-6001"
        direction: DEBIT
        amount: "2000.00"
        currency: "USD"
      },
      {
        accountId: "acc-1001"
        direction: CREDIT
        amount: "2000.00"
        currency: "USD"
      }
    ]
  }) {
    id
    date
    status
    drTotal
    crTotal
  }
}
```

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{
    "query": "mutation($input: CreateJournalEntryInput!) { createJournalEntry(input: $input) { id status drTotal crTotal } }",
    "variables": {
      "input": {
        "date": "2026-01-15",
        "description": "Paid rent for January",
        "lines": [
          { "accountId": "acc-6001", "direction": "DEBIT", "amount": "2000.00", "currency": "USD" },
          { "accountId": "acc-1001", "direction": "CREDIT", "amount": "2000.00", "currency": "USD" }
        ]
      }
    }
  }'
```

---

### postJournalEntry

Posts (finalizes) a journal entry.

**Signature:**
```graphql
postJournalEntry(id: ID!): JournalEntry!
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | ID! | Yes | Journal entry ID to post |

**Effects:**
- Changes status from `DRAFT` to `POSTED`
- Updates account balances
- Entry cannot be modified after posting

**Response:** The posted `JournalEntry` object with status `POSTED`.

**Errors:**
- `ENTRY_NOT_FOUND`: Entry does not exist
- `ENTRY_ALREADY_POSTED`: Entry is already posted
- `ENTRY_VOIDED`: Entry has been voided

**Example:**
```graphql
mutation PostJournalEntry {
  postJournalEntry(id: "550e8400-e29b-41d4-a716-446655440000") {
    id
    status
    updatedAt
  }
}
```

---

## Business Rules

### Double-Entry Principle

Every journal entry must follow the double-entry accounting principle:

1. **Minimum 2 lines**: Each entry must have at least one debit and one credit
2. **Balance requirement**: Total debits must equal total credits
3. **Single currency**: All line items in an entry must use the same currency

### Account Type Behavior

| Account Type | Normal Balance | Debit Effect | Credit Effect |
|--------------|----------------|--------------|---------------|
| ASSET | Debit | Increase | Decrease |
| LIABILITY | Credit | Decrease | Increase |
| EQUITY | Credit | Decrease | Increase |
| INCOME | Credit | Decrease | Increase |
| EXPENSE | Debit | Increase | Decrease |

### Entry Status Lifecycle

```
DRAFT -> POSTED
    |
    v
VOIDED (can only void DRAFT entries)
```

---

## Error Handling

### Error Format

GraphQL errors are returned in standard format:

```json
{
  "errors": [
    {
      "message": "debit and credit must balance",
      "locations": [{ "line": 2, "column": 3 }],
      "path": ["createJournalEntry"],
      "extensions": {
        "code": "ENTRY_NOT_BALANCED",
        "field": "lines"
      }
    }
  ]
}
```

### Error Codes

| Code | Description |
|------|-------------|
| `ACCOUNT_CODE_REQUIRED` | Account code is missing |
| `ACCOUNT_NAME_REQUIRED` | Account name is missing |
| `INVALID_ACCOUNT_TYPE` | Invalid account type value |
| `ENTRY_DATE_REQUIRED` | Entry date is missing |
| `ENTRY_REQUIRES_AT_LEAST_TWO_LINES` | Entry has fewer than 2 lines |
| `ACCOUNT_NOT_FOUND` | Referenced account does not exist |
| `CURRENCY_MISMATCH` | Line items use different currencies |
| `ENTRY_NOT_BALANCED` | Debits don't equal credits |
| `ENTRY_NOT_FOUND` | Entry does not exist |
| `ENTRY_ALREADY_POSTED` | Entry is already posted |
| `ENTRY_VOIDED` | Entry has been voided |
| `UNAUTHORIZED` | Authentication failed |
| `FORBIDDEN` | Access denied to requested resource |

---

## Scalars

### Date

ISO 8601 date format: `YYYY-MM-DD`

**Examples:**
- `"2026-01-15"`
- `"2026-12-31"`

### Time

ISO 8601 datetime format with timezone: RFC3339

**Examples:**
- `"2026-01-15T10:30:00Z"`
- `"2026-01-15T10:30:00+08:00"`

### Decimal

Arbitrary precision decimal number, serialized as string.

**Examples:**
- `"1000.00"`
- `"1234567890.1234"`
- `"0.0001"`

---

## HTTP Integration

### Endpoint

```
POST /graphql
```

### Content-Type

```http
Content-Type: application/json
```

### Request Body

```json
{
  "query": "query { accounts { id code name } }",
  "variables": {
    "type": "ASSET"
  },
  "operationName": null
}
```

### Complete Example

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-token>" \
  -d '{
    "query": "mutation CreateAccount($input: CreateAccountInput!) { createAccount(input: $input) { id code name } }",
    "variables": {
      "input": {
        "code": "1001",
        "name": "Cash",
        "type": "ASSET",
        "currency": "USD"
      }
    }
  }'
```

---

## Rate Limiting

Rate limits are applied per tenant. Default limits:

| Plan | Requests/Hour |
|------|---------------|
| Free | 1,000 |
| Pro | 10,000 |
| Enterprise | Unlimited |

---

## Versioning

This API follows semantic versioning:

- **Major**: Breaking changes
- **Minor**: New features (backward compatible)
- **Patch**: Bug fixes

Current version: `v1`

---

## Changelog

### v1.0.0 (2026-01-29)

- Initial release
- Account management (CRUD)
- Journal entry management with double-entry validation
- Trial balance report
- Multi-currency support
- Multi-tenancy with data isolation
