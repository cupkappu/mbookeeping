import axios from 'axios';
import { message } from 'antd';
import type {
  AAReport,
  Account,
  AccountStatus,
  AccountSummary,
  AccountType,
  BalanceSummary,
  ByCategoryReport,
  Category,
  CategorySummary,
  CategoryType,
  CreateAccountInput,
  CreateJournalEntryInput,
  DebtInfo,
  EntryStatus,
  JournalEntry,
  JournalLine,
  LineDirection,
  MonthlyStatsItem,
  MonthlyStatsResponse,
  SummaryReport,
  Transaction,
  TransactionLeg,
  TransactionListResponse,
  TransactionStatus,
  TransactionType,
  TrendComparison,
  TrendReport,
  TrialBalanceItem,
  UpdateAccountInput,
  User,
} from '@/types';
import { normalizeCurrency, toDecimalNumber } from '@/lib/currency';
import { clearClientSession } from '@/lib/session';

const API_BASE = '';
const readyJournalTenants = new Set<string>();

const api = axios.create({
  baseURL: API_BASE,
  headers: {
    'Content-Type': 'application/json',
  },
  timeout: 30000,
});

type JsonRecord = Record<string, unknown>;

function isRecord(value: unknown): value is JsonRecord {
  return typeof value === 'object' && value !== null;
}

function asString(value: unknown, fallback = ''): string {
  if (typeof value === 'string') {
    return value;
  }
  if (typeof value === 'number' && Number.isFinite(value)) {
    return String(value);
  }
  return fallback;
}

function asOptionalString(value: unknown): string | undefined {
  const normalized = asString(value).trim();
  return normalized ? normalized : undefined;
}

function asOptionalDecimalNumber(value: unknown): number | undefined {
  if (value === null || value === undefined || value === '') {
    return undefined;
  }

  const parsed = toDecimalNumber(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function normalizeTransactionType(value: unknown): TransactionType {
  const candidate = asString(value).toUpperCase();
  if (
    candidate === 'EXPENSE'
    || candidate === 'INCOME'
    || candidate === 'TRANSFER'
    || candidate === 'AA_SPLIT'
    || candidate === 'EXCHANGE'
    || candidate === 'REPAYMENT'
  ) {
    return candidate;
  }
  return 'EXPENSE';
}

function normalizeTransactionStatus(value: unknown): TransactionStatus {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'PENDING' || candidate === 'COMPLETED' || candidate === 'CANCELLED') {
    return candidate;
  }
  return 'PENDING';
}

function normalizeCategoryType(value: unknown): CategoryType {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'EXPENSE' || candidate === 'INCOME' || candidate === 'TRANSFER') {
    return candidate;
  }
  return 'EXPENSE';
}

function normalizeAccountType(value: unknown): AccountType {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'ASSET' || candidate === 'LIABILITY' || candidate === 'EQUITY' || candidate === 'INCOME' || candidate === 'EXPENSE') {
    return candidate;
  }
  return 'ASSET';
}

function normalizeAccountStatus(value: unknown): AccountStatus {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'ACTIVE' || candidate === 'INACTIVE' || candidate === 'CLOSED') {
    return candidate;
  }
  return 'ACTIVE';
}

function normalizeEntryStatus(value: unknown): EntryStatus {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'DRAFT' || candidate === 'POSTED' || candidate === 'VOIDED') {
    return candidate;
  }
  return 'DRAFT';
}

function normalizeLineDirection(value: unknown): LineDirection {
  const candidate = asString(value).toUpperCase();
  if (candidate === 'DEBIT' || candidate === 'CREDIT') {
    return candidate;
  }
  return 'DEBIT';
}

function normalizeTransactionParty(value: unknown): TransactionLeg['from_party'] {
  const record = isRecord(value) ? value : {};

  return {
    type: asString(record.type).toUpperCase() || 'EXTERNAL',
    user_id: asOptionalString(record.userId ?? record.user_id),
    name: asOptionalString(record.name),
  };
}

function normalizeTransactionLeg(value: unknown): TransactionLeg {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    transaction_id: asString(record.transaction_id),
    from_party: normalizeTransactionParty(record.fromParty ?? record.from_party),
    to_party: normalizeTransactionParty(record.toParty ?? record.to_party),
    amount: toDecimalNumber(record.amount),
    currency: normalizeCurrency(asString(record.currency)),
    direction: asString(record.direction).toUpperCase(),
    status: asString(record.status).toUpperCase(),
    created_at: asString(record.createdAt ?? record.created_at),
  };
}

function parseTransactionMetadata(metadata: unknown): JsonRecord | undefined {
  if (typeof metadata !== 'string' || metadata.trim() === '') {
    return undefined;
  }

  try {
    const parsed = JSON.parse(metadata);
    return isRecord(parsed) ? parsed : undefined;
  } catch {
    return undefined;
  }
}

function extractJournalEntryId(metadata: unknown): string | undefined {
  return asOptionalString(parseTransactionMetadata(metadata)?.journal_entry_id);
}

function extractCategoryID(metadata: unknown): string | undefined {
  return asOptionalString(parseTransactionMetadata(metadata)?.category_id);
}

function extractTransactionAccountID(metadata: unknown, ...keys: string[]): string | undefined {
  const parsed = parseTransactionMetadata(metadata);
  if (!parsed) {
    return undefined;
  }

  for (const key of keys) {
    const value = asOptionalString(parsed[key]);
    if (value) {
      return value;
    }
  }

  return undefined;
}

function extractTransactionAmount(metadata: unknown, ...keys: string[]): number | undefined {
  const parsed = parseTransactionMetadata(metadata);
  if (!parsed) {
    return undefined;
  }

  for (const key of keys) {
    const rawValue = parsed[key];
    if (rawValue === undefined || rawValue === null || rawValue === '') {
      continue;
    }

    return toDecimalNumber(rawValue);
  }

  return undefined;
}

function extractTransactionCurrency(metadata: unknown, ...keys: string[]): string | undefined {
  const parsed = parseTransactionMetadata(metadata);
  if (!parsed) {
    return undefined;
  }

  for (const key of keys) {
    const value = asOptionalString(parsed[key]);
    if (value) {
      return normalizeCurrency(value);
    }
  }

  return undefined;
}

function normalizeTransaction(value: unknown): Transaction {
  const record = isRecord(value) ? value : {};
  const metadata = asOptionalString(record.metadata);
  const legs = Array.isArray(record.legs) ? record.legs.map(normalizeTransactionLeg) : undefined;
  const primaryLeg = legs?.[0];
  const txType = normalizeTransactionType(record.type);
  const amount = toDecimalNumber(record.amount ?? primaryLeg?.amount);
  const currency = normalizeCurrency(asString(record.currency || primaryLeg?.currency));
  const sourceAmountFromRecord = asOptionalDecimalNumber(record.source_amount ?? record.sourceAmount);
  const sourceCurrencyFromRecord = asOptionalString(record.source_currency ?? record.sourceCurrency);
  const destinationAmountFromRecord = asOptionalDecimalNumber(record.destination_amount ?? record.destinationAmount);
  const destinationCurrencyFromRecord = asOptionalString(record.destination_currency ?? record.destinationCurrency);
  const sourceAmountFromMetadata = extractTransactionAmount(metadata, 'source_amount');
  const sourceCurrencyFromMetadata = extractTransactionCurrency(metadata, 'source_currency');
  const destinationAmountFromMetadata = extractTransactionAmount(metadata, 'destination_amount');
  const destinationCurrencyFromMetadata = extractTransactionCurrency(metadata, 'destination_currency');
  const normalizedSourceCurrency = sourceCurrencyFromRecord
    ? normalizeCurrency(sourceCurrencyFromRecord)
    : sourceCurrencyFromMetadata;
  const normalizedDestinationCurrency = destinationCurrencyFromRecord
    ? normalizeCurrency(destinationCurrencyFromRecord)
    : destinationCurrencyFromMetadata;

  return {
    id: asString(record.id),
    tenant_id: asString(record.tenant_id),
    user_id: asString(record.user_id),
    type: txType,
    description: asString(record.description),
    status: normalizeTransactionStatus(record.status),
    category_id: asOptionalString(record.category_id) ?? extractCategoryID(metadata),
    source_account_id:
      asOptionalString(record.source_account_id ?? record.sourceAccountId)
      ?? extractTransactionAccountID(metadata, 'source_account_id', 'from_account_id'),
    destination_account_id:
      asOptionalString(record.destination_account_id ?? record.destinationAccountId)
      ?? extractTransactionAccountID(metadata, 'destination_account_id', 'to_account_id'),
    metadata,
    journal_entry_id: asOptionalString(record.journal_entry_id) ?? extractJournalEntryId(metadata),
    amount,
    currency,
    source_amount: sourceAmountFromRecord ?? sourceAmountFromMetadata ?? (txType === 'TRANSFER' ? amount : undefined),
    source_currency: normalizedSourceCurrency ?? (txType === 'TRANSFER' ? currency : undefined),
    destination_amount:
      destinationAmountFromRecord
      ?? destinationAmountFromMetadata
      ?? ((txType === 'INCOME' || txType === 'TRANSFER') ? amount : undefined),
    destination_currency:
      normalizedDestinationCurrency
      ?? ((txType === 'INCOME' || txType === 'TRANSFER') ? currency : undefined),
    occurred_at: asOptionalString(record.occurred_at ?? record.occurredAt ?? record.date),
    completed_at: asOptionalString(record.completed_at ?? record.completedAt),
    created_at: asString(record.created_at),
    updated_at: asOptionalString(record.updated_at ?? record.updatedAt),
    legs,
  };
}

function normalizeCategory(value: unknown): Category {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    tenant_id: asString(record.tenant_id),
    parent_id: asOptionalString(record.parent_id),
    name: asString(record.name),
    type: normalizeCategoryType(record.type),
    sort: toDecimalNumber(record.sort),
    icon: asString(record.icon),
    is_system: Boolean(record.is_system),
    created_at: asString(record.created_at),
    updated_at: asString(record.updated_at),
    children: Array.isArray(record.children) ? record.children.map(normalizeCategory) : undefined,
  };
}

function normalizeCategorySummary(value: unknown): CategorySummary {
  const record = isRecord(value) ? value : {};

  return {
    category: asString(record.category, 'Other'),
    amount: toDecimalNumber(record.amount),
    type: asString(record.type).toUpperCase() || 'EXPENSE',
  };
}

function normalizeAccount(value: unknown): Account {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    tenant_id: asString(record.tenantId ?? record.tenant_id),
    code: asString(record.code),
    name: asString(record.name),
    type: normalizeAccountType(record.type),
    currency: normalizeCurrency(asString(record.currency)),
    balance: toDecimalNumber(record.balance),
    status: normalizeAccountStatus(record.status),
    created_at: asOptionalString(record.createdAt ?? record.created_at),
    updated_at: asOptionalString(record.updatedAt ?? record.updated_at),
  };
}

function normalizeJournalLine(value: unknown): JournalLine {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    entry_id: asString(record.entryId ?? record.entry_id),
    account_id: asString(record.accountId ?? record.account_id),
    account: isRecord(record.account) ? normalizeAccount(record.account) : undefined,
    direction: normalizeLineDirection(record.direction),
    amount: toDecimalNumber(record.amount),
    currency: normalizeCurrency(asString(record.currency)),
    created_at: asOptionalString(record.createdAt ?? record.created_at),
  };
}

function normalizeJournalEntry(value: unknown): JournalEntry {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    tenant_id: asString(record.tenantId ?? record.tenant_id),
    date: asString(record.date),
    description: asOptionalString(record.description),
    status: normalizeEntryStatus(record.status),
    lines: Array.isArray(record.lines) ? record.lines.map(normalizeJournalLine) : [],
    dr_total: toDecimalNumber(record.drTotal ?? record.dr_total),
    cr_total: toDecimalNumber(record.crTotal ?? record.cr_total),
    created_at: asOptionalString(record.createdAt ?? record.created_at),
    updated_at: asOptionalString(record.updatedAt ?? record.updated_at),
  };
}

function shouldHydrateJournalEntryLines(entry: JournalEntry): boolean {
  return entry.lines.length === 0 && (entry.dr_total !== 0 || entry.cr_total !== 0);
}

function normalizeTrialBalanceItem(value: unknown): TrialBalanceItem {
  const record = isRecord(value) ? value : {};

  return {
    account_id: asString(record.accountId ?? record.account_id),
    account_code: asString(record.accountCode ?? record.account_code),
    account_name: asString(record.accountName ?? record.account_name),
    account_type: normalizeAccountType(record.accountType ?? record.account_type),
    dr_balance: toDecimalNumber(record.drBalance ?? record.dr_balance),
    cr_balance: toDecimalNumber(record.crBalance ?? record.cr_balance),
    net_balance: toDecimalNumber(record.netBalance ?? record.net_balance),
  };
}

function normalizeAccountSummary(value: unknown): AccountSummary {
  const record = isRecord(value) ? value : {};
  const convertedSummaryValue = record.convertedSummary ?? record.converted_summary;
  const convertedSummaryRecord: JsonRecord | undefined = isRecord(convertedSummaryValue)
    ? convertedSummaryValue
    : undefined;

  return {
    total_assets: toDecimalNumber(record.totalAssets ?? record.total_assets),
    total_liabilities: toDecimalNumber(record.totalLiabilities ?? record.total_liabilities),
    total_equity: toDecimalNumber(record.totalEquity ?? record.total_equity),
    currency: normalizeCurrency(asString(record.currency)),
    converted_summary: convertedSummaryRecord
      ? {
          total_assets: toDecimalNumber(convertedSummaryRecord.totalAssets ?? convertedSummaryRecord.total_assets),
          total_liabilities: toDecimalNumber(convertedSummaryRecord.totalLiabilities ?? convertedSummaryRecord.total_liabilities),
          total_equity: toDecimalNumber(convertedSummaryRecord.totalEquity ?? convertedSummaryRecord.total_equity),
          currency: normalizeCurrency(asString(convertedSummaryRecord.currency)),
        }
      : undefined,
  };
}

function normalizeBalanceSummary(value: unknown): BalanceSummary {
  const record = isRecord(value) ? value : {};

  return {
    total: toDecimalNumber(record.total),
    income: toDecimalNumber(record.income),
    expense: toDecimalNumber(record.expense),
    pending: toDecimalNumber(record.pending),
  };
}

function normalizeMonthlyStatsItem(value: unknown): MonthlyStatsItem {
  const record = isRecord(value) ? value : {};

  return {
    month: asString(record.month),
    income: toDecimalNumber(record.income),
    expense: toDecimalNumber(record.expense),
    net: toDecimalNumber(record.net),
  };
}

function normalizeSummaryReport(value: unknown): SummaryReport {
  const record = isRecord(value) ? value : {};
  const byCategory = Array.isArray(record.by_category) ? record.by_category.map(normalizeCategorySummary) : [];

  return {
    period: asString(record.period),
    currency: normalizeCurrency(asString(record.currency)),
    income: toDecimalNumber(record.income),
    expense: toDecimalNumber(record.expense),
    balance: toDecimalNumber(record.balance),
    by_category: byCategory,
  };
}

function normalizeDebtInfo(value: unknown): DebtInfo {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    type: asString(record.type).toUpperCase() || 'RECEIVABLE',
    from_user: asString(record.from_user),
    to_user: asString(record.to_user),
    amount: toDecimalNumber(record.amount),
    currency: normalizeCurrency(asString(record.currency)),
    category: asString(record.category),
    status: asString(record.status, 'PENDING').toUpperCase(),
    created_at: asString(record.created_at),
  };
}

function normalizeAAReport(value: unknown): AAReport {
  const record = isRecord(value) ? value : {};
  const summary = isRecord(record.aa_summary) ? record.aa_summary : {};

  return {
    period: asString(record.period),
    aa_summary: {
      total_aa_expense: toDecimalNumber(summary.total_aa_expense),
      total_aa_income: toDecimalNumber(summary.total_aa_income),
      net_balance: toDecimalNumber(summary.net_balance),
    },
    pending_debts: Array.isArray(record.pending_debts) ? record.pending_debts.map(normalizeDebtInfo) : [],
    pending_payments: Array.isArray(record.pending_payments) ? record.pending_payments.map(normalizeDebtInfo) : [],
  };
}

function normalizeTrendComparison(value: unknown): TrendComparison {
  const record = isRecord(value) ? value : {};

  return {
    period: asString(record.period),
    income: toDecimalNumber(record.income),
    expense: toDecimalNumber(record.expense),
    balance: toDecimalNumber(record.balance),
    income_change: toDecimalNumber(record.income_change),
    expense_change: toDecimalNumber(record.expense_change),
    balance_change: toDecimalNumber(record.balance_change),
  };
}

function normalizeTrendReport(value: unknown): TrendReport {
  if (Array.isArray(value)) {
    return {
      period: '',
      comparisons: value.map(normalizeTrendComparison),
    };
  }

  const record = isRecord(value) ? value : {};

  return {
    period: asString(record.period),
    comparisons: Array.isArray(record.comparisons) ? record.comparisons.map(normalizeTrendComparison) : [],
  };
}

function normalizeByCategoryReport(value: unknown): ByCategoryReport {
  const record = isRecord(value) ? value : {};

  return {
    period: asString(record.period),
    type: asOptionalString(record.type),
    categories: Array.isArray(record.categories) ? record.categories.map(normalizeCategorySummary) : [],
    total_amount: toDecimalNumber(record.total_amount),
  };
}

function normalizeUser(value: unknown): User {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    tenant_id: asString(record.tenant_id),
    email: asString(record.email),
    name: asOptionalString(record.name),
    preferred_currency: normalizeCurrency(asOptionalString(record.preferred_currency)),
    avatar: asOptionalString(record.avatar),
    role: asString(record.role, 'user'),
    created_at: asString(record.created_at),
  };
}

function normalizeTenantRef(value: unknown): { id: string; name: string } {
  const record = isRecord(value) ? value : {};

  return {
    id: asString(record.id),
    name: asString(record.name),
  };
}

function buildJournalTenantName(user: Pick<User, 'tenant_id' | 'email' | 'name'>): string {
  const preferredName = asOptionalString(user.name);
  if (preferredName) {
    return preferredName;
  }

  const email = asOptionalString(user.email);
  if (email) {
    return email;
  }

  return `Tenant ${user.tenant_id.slice(0, 8)}`;
}

api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  },
  (error) => Promise.reject(error)
);

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (typeof window !== 'undefined') {
      if (error.response?.status === 401) {
        clearClientSession();
        message.error('Session expired. Please login again.');
        window.location.href = '/login';
      } else if (error.code === 'ECONNABORTED') {
        message.error('Request timeout. Please try again.');
      } else if (!error.response) {
        message.error('Network error. Please check your connection.');
      } else {
        message.error(error.response?.data?.error || 'An error occurred');
      }
    }
    return Promise.reject(error);
  }
);

async function journalRequest<TData = JsonRecord>(query: string, variables?: Record<string, unknown>): Promise<TData> {
  const { data } = await api.post('/api/journal/graphql', { query, variables });
  const record = isRecord(data) ? data : {};
  const errors = Array.isArray(record.errors) ? record.errors.filter(isRecord) : [];

  if (errors.length > 0) {
    throw new Error(asString(errors[0].message, 'Accounting request failed'));
  }

  if (!isRecord(record.data)) {
    throw new Error('Accounting request failed');
  }

  return record.data as TData;
}

export function getActionErrorMessage(error: unknown, fallback: string): string | null {
  if (axios.isAxiosError(error)) {
    if (error.response?.status === 401 || error.code === 'ECONNABORTED' || !error.response) {
      return null;
    }

    const responseError = asOptionalString(error.response?.data?.error);
    return responseError || fallback;
  }

  if (error instanceof Error) {
    const errorMessage = error.message.trim();
    return errorMessage || fallback;
  }

  return fallback;
}

async function fetchJournalEntryById(id: string): Promise<JournalEntry> {
  const data = await journalRequest<{ journalEntry?: unknown }>(
    `
      query GetJournalEntry($id: ID!) {
        journalEntry(id: $id) {
          id
          tenantId
          date
          description
          status
          drTotal
          crTotal
          createdAt
          updatedAt
          lines {
            id
            entryId
            accountId
            direction
            amount
            currency
            createdAt
            account {
              id
              tenantId
              code
              name
              type
              currency
              balance
              status
              createdAt
              updatedAt
            }
          }
        }
      }
    `,
    { id }
  );

  return normalizeJournalEntry(data.journalEntry);
}

export const transactionApi = {
  list: async (params?: { page?: number; page_size?: number; type?: string }): Promise<TransactionListResponse> => {
    const { data } = await api.get('/api/transactions', { params });
    const record = isRecord(data) ? data : {};
    const transactions = Array.isArray(record.transactions) ? record.transactions.map(normalizeTransaction) : [];

    return {
      transactions,
      total: toDecimalNumber(record.total) || transactions.length,
    };
  },

  create: async (transaction: Partial<Transaction> & { date?: string }) => {
    const payload: Record<string, unknown> = {
      ...transaction,
      amount: transaction.amount === undefined ? undefined : toDecimalNumber(transaction.amount),
    };
    const { data } = await api.post('/api/transactions', payload);
    return normalizeTransaction(data);
  },

  getById: async (id: string) => {
    const { data } = await api.get(`/api/transactions/${id}`);
    return normalizeTransaction(data);
  },

  complete: async (id: string) => {
    const { data } = await api.put(`/api/transactions/${id}/complete`);
    return normalizeTransaction(data);
  },

  delete: async (id: string) => {
    const { data } = await api.delete(`/api/transactions/${id}`);
    return data;
  },

  getBalance: async (): Promise<BalanceSummary> => {
    const { data } = await api.get('/api/transactions/balance');
    return normalizeBalanceSummary(data);
  },

  getMonthlyStats: async (month: string): Promise<MonthlyStatsResponse> => {
    const { data } = await api.get('/api/transactions/monthly-stats', { params: { month } });
    const record = isRecord(data) ? data : {};

    return {
      stats: Array.isArray(record.stats) ? record.stats.map(normalizeMonthlyStatsItem) : [],
    };
  },
};

export const categoryApi = {
  list: async (params?: { type?: string }): Promise<Category[]> => {
    const { data } = await api.get('/api/categories', { params });
    return Array.isArray(data) ? data.map(normalizeCategory) : [];
  },

  listTree: async (): Promise<Category[]> => {
    const { data } = await api.get('/api/categories/tree');
    return Array.isArray(data) ? data.map(normalizeCategory) : [];
  },

  create: async (category: { name: string; type: string; parent_id?: string; icon?: string }) => {
    const { data } = await api.post('/api/categories', category);
    return normalizeCategory(data);
  },

  update: async (id: string, category: Partial<{ name: string; type: string; parent_id: string; icon: string }>) => {
    const { data } = await api.put(`/api/categories/${id}`, category);
    return normalizeCategory(data);
  },

  delete: async (id: string) => {
    const { data } = await api.delete(`/api/categories/${id}`);
    return data;
  },
};

export const reportApi = {
  getSummary: async (period: string): Promise<SummaryReport> => {
    const { data } = await api.get('/api/reports/summary', { params: { period } });
    return normalizeSummaryReport(data);
  },

  getAA: async (period: string): Promise<AAReport> => {
    const { data } = await api.get('/api/reports/aa', { params: { period } });
    return normalizeAAReport(data);
  },

  getByCategory: async (period: string, type?: string): Promise<ByCategoryReport> => {
    const { data } = await api.get('/api/reports/by-category', { params: { period, type } });
    return normalizeByCategoryReport(data);
  },

  getTrend: async (period: string, months?: number): Promise<TrendReport> => {
    const { data } = await api.get('/api/reports/trend', { params: { period, months } });
    return normalizeTrendReport(data);
  },
};

export const authApi = {
  login: async (email: string, password: string) => {
    const { data } = await api.post('/api/auth/login', { email, password });
    const record = isRecord(data) ? data : {};

    return {
      token: asString(record.token),
      user: normalizeUser(record.user),
    };
  },

  register: async (email: string, password: string) => {
    const { data } = await api.post('/api/auth/register', { email, password });
    const record = isRecord(data) ? data : {};

    return {
      token: asString(record.token),
      user: normalizeUser(record.user),
    };
  },

  getProfile: async () => {
    const { data } = await api.get('/api/auth/profile');
    return normalizeUser(data);
  },

  updateProfile: async (profile: { name?: string; email: string; preferred_currency?: string }) => {
    const { data } = await api.put('/api/auth/profile', profile);
    return normalizeUser(data);
  },

  changePassword: async (currentPassword: string, newPassword: string) => {
    const { data } = await api.post('/api/auth/change-password', { current_password: currentPassword, new_password: newPassword });
    return data;
  },
};

export const rateApi = {
  getRate: async (base: string, quote: string) => {
    const { data } = await api.get(`/api/rates/rate/${base}/${quote}`);
    return data;
  },

  getRatesBatch: async (pairs: [string, string][]) => {
    const { data } = await api.post('/api/rates/rates', { pairs });
    return data;
  },

  convert: async (from: string, to: string, amount: number) => {
    const { data } = await api.post('/api/rates/convert', { from, to, amount: toDecimalNumber(amount) });
    return data;
  },

  getSupportedPairs: async () => {
    const { data } = await api.get('/api/rates/pairs');
    const record = isRecord(data) ? data : {};
    const pairs = Array.isArray(record.pairs) ? record.pairs.map((pair) => asString(pair).trim()).filter(Boolean) : [];
    return pairs;
  },
};

export const journalApi = {
  ensureTenantReady: async (user?: Pick<User, 'tenant_id' | 'email' | 'name'> | null): Promise<void> => {
    const tenantID = asOptionalString(user?.tenant_id);
    if (!tenantID) {
      return;
    }
    const currentUser = user as Pick<User, 'tenant_id' | 'email' | 'name'>;

    if (readyJournalTenants.has(tenantID)) {
      return;
    }

    const tenantData = await journalRequest<{ tenants?: unknown[] }>(
      `
        query ListTenants {
          tenants {
            id
            name
          }
        }
      `
    );

    const tenants = Array.isArray(tenantData.tenants) ? tenantData.tenants.map(normalizeTenantRef) : [];
    if (!tenants.some((tenant) => tenant.id === tenantID)) {
      await journalRequest<{ createTenant?: unknown }>(
        `
          mutation BootstrapTenant($name: String!) {
            createTenant(name: $name) {
              id
            }
          }
        `,
        { name: buildJournalTenantName(currentUser) }
      );
    }

    readyJournalTenants.add(tenantID);
  },

  listAccounts: async (params?: {
    type?: AccountType;
    currency?: string;
    status?: AccountStatus;
    target_currency?: string;
  }): Promise<Account[]> => {
    const data = await journalRequest<{ accounts?: unknown[] }>(
      `
        query ListAccounts($type: AccountType, $currency: String, $status: AccountStatus, $targetCurrency: String) {
          accounts(type: $type, currency: $currency, status: $status, targetCurrency: $targetCurrency) {
            id
            tenantId
            code
            name
            type
            currency
            balance
            status
            createdAt
            updatedAt
          }
        }
      `,
      {
        type: params?.type,
        currency: params?.currency,
        status: params?.status,
        targetCurrency: params?.target_currency,
      }
    );

    return Array.isArray(data.accounts) ? data.accounts.map(normalizeAccount) : [];
  },

  getAccountSummary: async (targetCurrency?: string): Promise<AccountSummary> => {
    const data = await journalRequest<{ accountSummary?: unknown }>(
      `
        query GetAccountSummary($targetCurrency: String) {
          accountSummary(targetCurrency: $targetCurrency) {
            totalAssets
            totalLiabilities
            totalEquity
            currency
            convertedSummary(targetCurrency: $targetCurrency) {
              totalAssets
              totalLiabilities
              totalEquity
              currency
            }
          }
        }
      `,
      { targetCurrency: targetCurrency || undefined }
    );

    return normalizeAccountSummary(data.accountSummary);
  },

  createAccount: async (input: CreateAccountInput): Promise<Account> => {
    const data = await journalRequest<{ createAccount?: unknown }>(
      `
        mutation CreateAccount($input: CreateAccountInput!) {
          createAccount(input: $input) {
            id
            tenantId
            code
            name
            type
            currency
            balance
            status
            createdAt
            updatedAt
          }
        }
      `,
      {
        input: {
          code: input.code,
          name: input.name,
          type: input.type,
          currency: normalizeCurrency(input.currency),
        },
      }
    );

    return normalizeAccount(data.createAccount);
  },

  updateAccount: async (id: string, input: UpdateAccountInput): Promise<Account> => {
    const data = await journalRequest<{ updateAccount?: unknown }>(
      `
        mutation UpdateAccount($id: ID!, $input: UpdateAccountInput!) {
          updateAccount(id: $id, input: $input) {
            id
            tenantId
            code
            name
            type
            currency
            balance
            status
            createdAt
            updatedAt
          }
        }
      `,
      {
        id,
        input: {
          name: input.name,
          status: input.status,
        },
      }
    );

    return normalizeAccount(data.updateAccount);
  },

  listEntries: async (params?: { from?: string; to?: string; account_id?: string }): Promise<JournalEntry[]> => {
    const data = await journalRequest<{ journalEntries?: unknown[] }>(
      `
        query ListJournalEntries($from: Date, $to: Date, $accountId: ID) {
          journalEntries(from: $from, to: $to, accountId: $accountId) {
            id
            tenantId
            date
            description
            status
            drTotal
            crTotal
            createdAt
            updatedAt
            lines {
              id
              entryId
              accountId
              direction
              amount
              currency
              createdAt
              account {
                id
                tenantId
                code
                name
                type
                currency
                balance
                status
                createdAt
                updatedAt
              }
            }
          }
        }
      `,
      {
        from: params?.from,
        to: params?.to,
        accountId: params?.account_id,
      }
    );

    const entries = Array.isArray(data.journalEntries) ? data.journalEntries.map(normalizeJournalEntry) : [];
    const entriesNeedingHydration = entries.filter(shouldHydrateJournalEntryLines);

    if (entriesNeedingHydration.length === 0) {
      return entries;
    }

    const hydratedResults = await Promise.allSettled(
      entriesNeedingHydration.map((entry) => fetchJournalEntryById(entry.id))
    );
    const hydratedMap = new Map<string, JournalEntry>();

    hydratedResults.forEach((result) => {
      if (result.status === 'fulfilled') {
        hydratedMap.set(result.value.id, result.value);
      }
    });

    return entries.map((entry) => hydratedMap.get(entry.id) || entry);
  },

  getEntry: async (id: string): Promise<JournalEntry> => fetchJournalEntryById(id),

  createEntry: async (input: CreateJournalEntryInput): Promise<JournalEntry> => {
    const data = await journalRequest<{ createJournalEntry?: unknown }>(
      `
        mutation CreateJournalEntry($input: CreateJournalEntryInput!) {
          createJournalEntry(input: $input) {
            id
            tenantId
            date
            description
            status
            drTotal
            crTotal
            createdAt
            updatedAt
            lines {
              id
              entryId
              accountId
              direction
              amount
              currency
              createdAt
              account {
                id
                tenantId
                code
                name
                type
                currency
                balance
                status
                createdAt
                updatedAt
              }
            }
          }
        }
      `,
      {
        input: {
          date: input.date,
          description: input.description,
          lines: input.lines.map((line) => ({
            accountId: line.account_id,
            direction: line.direction,
            amount: toDecimalNumber(line.amount).toFixed(2),
            currency: normalizeCurrency(line.currency),
          })),
        },
      }
    );

    return normalizeJournalEntry(data.createJournalEntry);
  },

  postEntry: async (id: string): Promise<JournalEntry> => {
    const data = await journalRequest<{ postJournalEntry?: unknown }>(
      `
        mutation PostJournalEntry($id: ID!) {
          postJournalEntry(id: $id) {
            id
            tenantId
            date
            description
            status
            drTotal
            crTotal
            createdAt
            updatedAt
            lines {
              id
              entryId
              accountId
              direction
              amount
              currency
              createdAt
              account {
                id
                tenantId
                code
                name
                type
                currency
                balance
                status
                createdAt
                updatedAt
              }
            }
          }
        }
      `,
      { id }
    );

    return normalizeJournalEntry(data.postJournalEntry);
  },

  getTrialBalance: async (date: string): Promise<TrialBalanceItem[]> => {
    const data = await journalRequest<{ trialBalance?: unknown[] }>(
      `
        query GetTrialBalance($date: Date!) {
          trialBalance(date: $date) {
            accountId
            accountCode
            accountName
            accountType
            drBalance
            crBalance
            netBalance
          }
        }
      `,
      { date }
    );

    return Array.isArray(data.trialBalance) ? data.trialBalance.map(normalizeTrialBalanceItem) : [];
  },
};

export default api;
