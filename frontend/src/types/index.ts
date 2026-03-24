// Transaction types
export type TransactionType = 'EXPENSE' | 'INCOME' | 'TRANSFER' | 'AA_SPLIT' | 'EXCHANGE' | 'REPAYMENT';
export type TransactionStatus = 'PENDING' | 'COMPLETED' | 'CANCELLED';

export interface TransactionParty {
  type: string;
  user_id?: string;
  name?: string;
}

export interface Transaction {
  id: string;
  tenant_id: string;
  user_id: string;
  type: TransactionType;
  description: string;
  status: TransactionStatus;
  category_id?: string;
  source_account_id?: string;
  destination_account_id?: string;
  metadata?: string;
  journal_entry_id?: string;
  amount: number;
  currency: string;
  source_amount?: number;
  source_currency?: string;
  destination_amount?: number;
  destination_currency?: string;
  occurred_at?: string;
  completed_at?: string;
  created_at: string;
  updated_at?: string;
  legs?: TransactionLeg[];
}

export interface TransactionLeg {
  id: string;
  transaction_id: string;
  from_party: TransactionParty;
  to_party: TransactionParty;
  amount: number;
  currency: string;
  direction: string;
  status: string;
  created_at: string;
}

export interface TransactionListResponse {
  transactions: Transaction[];
  total: number;
}

export interface BalanceSummary {
  total: number;
  income: number;
  expense: number;
  pending: number;
}

export interface MonthlyStatsItem {
  month: string;
  income: number;
  expense: number;
  net: number;
}

export interface MonthlyStatsResponse {
  stats: MonthlyStatsItem[];
}

// Category types
export type CategoryType = 'EXPENSE' | 'INCOME' | 'TRANSFER';

export interface Category {
  id: string;
  tenant_id: string;
  parent_id?: string;
  name: string;
  type: CategoryType;
  sort: number;
  icon: string;
  is_system: boolean;
  created_at: string;
  updated_at: string;
  children?: Category[];
}

// Report types
export interface SummaryReport {
  period: string;
  currency: string;
  income: number;
  expense: number;
  balance: number;
  by_category: CategorySummary[];
}

export interface CategorySummary {
  category: string;
  amount: number;
  type: string;
}

export interface ByCategoryReport {
  period: string;
  type?: string;
  categories: CategorySummary[];
  total_amount: number;
}

export interface AAReport {
  period: string;
  aa_summary: AASummary;
  pending_debts: DebtInfo[];
  pending_payments: DebtInfo[];
}

export interface AASummary {
  total_aa_expense: number;
  total_aa_income: number;
  net_balance: number;
}

export interface DebtInfo {
  id: string;
  type: string;
  from_user: string;
  to_user: string;
  amount: number;
  currency: string;
  category: string;
  status: string;
  created_at: string;
}

export interface TrendComparison {
  period: string;
  income: number;
  expense: number;
  balance: number;
  income_change: number;
  expense_change: number;
  balance_change: number;
}

export interface TrendReport {
  period: string;
  comparisons: TrendComparison[];
}

// Account types
export type AccountType = 'ASSET' | 'LIABILITY' | 'EQUITY' | 'INCOME' | 'EXPENSE';
export type AccountStatus = 'ACTIVE' | 'INACTIVE' | 'CLOSED';
export type EntryStatus = 'DRAFT' | 'POSTED' | 'VOIDED';
export type LineDirection = 'DEBIT' | 'CREDIT';

export interface Account {
  id: string;
  tenant_id: string;
  code: string;
  name: string;
  type: AccountType;
  currency: string;
  balance: number;
  status: AccountStatus;
  created_at?: string;
  updated_at?: string;
}

export interface ConvertedSummary {
  total_assets: number;
  total_liabilities: number;
  total_equity: number;
  currency: string;
}

export interface AccountSummary {
  total_assets: number;
  total_liabilities: number;
  total_equity: number;
  currency: string;
  converted_summary?: ConvertedSummary;
}

export interface JournalLine {
  id: string;
  entry_id: string;
  account_id: string;
  account?: Account;
  direction: LineDirection;
  amount: number;
  currency: string;
  created_at?: string;
}

export interface JournalEntry {
  id: string;
  tenant_id: string;
  date: string;
  description?: string;
  status: EntryStatus;
  lines: JournalLine[];
  dr_total: number;
  cr_total: number;
  created_at?: string;
  updated_at?: string;
}

export interface TrialBalanceItem {
  account_id: string;
  account_code: string;
  account_name: string;
  account_type: AccountType;
  dr_balance: number;
  cr_balance: number;
  net_balance: number;
}

export interface CreateAccountInput {
  code: string;
  name: string;
  type: AccountType;
  currency: string;
}

export interface UpdateAccountInput {
  name?: string;
  status?: AccountStatus;
}

export interface CreateJournalLineInput {
  account_id: string;
  direction: LineDirection;
  amount: number;
  currency: string;
}

export interface CreateJournalEntryInput {
  date: string;
  description?: string;
  lines: CreateJournalLineInput[];
}

// User types
export interface User {
  id: string;
  tenant_id: string;
  email: string;
  name?: string;
  preferred_currency?: string;
  avatar?: string;
  role: string;
  created_at: string;
}

// Auth types
export interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

// API response types
export interface ApiResponse<T> {
  data: T;
  success: boolean;
  error?: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}
