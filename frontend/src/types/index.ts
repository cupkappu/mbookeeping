// Transaction types
export type TransactionType = 'EXPENSE' | 'INCOME' | 'TRANSFER' | 'AA_SPLIT';
export type TransactionStatus = 'PENDING' | 'COMPLETED' | 'CANCELLED';

export interface Transaction {
  id: string;
  tenant_id: string;
  user_id: string;
  type: TransactionType;
  description: string;
  status: TransactionStatus;
  category_id?: string;
  amount: number;
  currency: string;
  created_at: string;
  legs?: TransactionLeg[];
}

export interface TransactionLeg {
  id: string;
  transaction_id: string;
  from_account: string;
  to_account: string;
  amount: number;
  direction: string;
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
  created_at: string;
}

// Account types
export type AccountType = 'ASSET' | 'LIABILITY' | 'INCOME' | 'EXPENSE';
export type AccountStatus = 'ACTIVE' | 'INACTIVE';

export interface Account {
  id: string;
  tenant_id: string;
  code: string;
  name: string;
  type: AccountType;
  currency: string;
  balance: number;
  status: AccountStatus;
}

// User types
export interface User {
  id: string;
  tenant_id: string;
  email: string;
  name: string;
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
