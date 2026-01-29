  # 租户管理
  type Tenant {
    id: ID!
    name: String!
    createdAt: Time!
  }

  # 账户体系
  type Account {
    id: ID!
    code: String!           # 科目编码 (如 1001, 6001)
    name: String!
    type: AccountType!
    currency: String!
    balance: Decimal!       # 当前余额
    status: AccountStatus!
  }

  enum AccountType {
    ASSET
    LIABILITY
    EQUITY
    INCOME
    EXPENSE
  }

  # 记账凭证
  type JournalEntry {
    id: ID!
    date: Date!
    description: String
    status: EntryStatus!
    lines: [JournalLine!]!
    drTotal: Decimal!
    crTotal: Decimal!
  }

  type JournalLine {
    id: ID!
    accountId: ID!
    account: Account!
    direction: Direction!   # DEBIT | CREDIT
    amount: Decimal!
    currency: String!
  }

  # 核心 API
  type Query {
    # 账户相关
    accounts(type: AccountType, currency: String): [Account!]!
    account(id: ID!): Account

    # 账本查询
    journalEntries(
      from: Date
      to: Date
      accountId: ID
    ): [JournalEntry!]!
    journalEntry(id: ID!): JournalEntry

    # 试算平衡表
    trialBalance(date: Date!): [TrialBalanceItem!]!
  }

  type Mutation {
    # 账户管理
    createAccount(input: CreateAccountInput!): Account!
    updateAccount(id: ID!, input: UpdateAccountInput!): Account!

    # 记账
    createJournalEntry(input: CreateJournalEntryInput!): JournalEntry!
    postJournalEntry(id: ID!): JournalEntry!
  }
