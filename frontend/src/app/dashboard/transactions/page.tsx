'use client';

import {
  Alert,
  Button,
  Card,
  DatePicker,
  Form,
  Grid,
  Input,
  InputNumber,
  List,
  Modal,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import { CheckOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useEffect, useMemo, useState } from 'react';
import { useRouter } from 'next/navigation';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import { categoryApi, getActionErrorMessage, journalApi, transactionApi } from '@/lib/api';
import type {
  Account,
  Category,
  CategoryType,
  Transaction,
  TransactionStatus,
  TransactionType,
} from '@/types';
import { useAuthStore } from '@/stores/auth';
import { useCurrencyConversion } from '@/hooks/useCurrencyConversion';
import { buildCurrencyOptions, formatDualAmount, formatMoney, normalizeCurrency } from '@/lib/currency';

const { Title, Text } = Typography;
const { useBreakpoint } = Grid;

type CreateSupportedTransactionType = 'EXPENSE' | 'INCOME' | 'TRANSFER';

interface TransferMetadata {
  source_account_id?: string;
  destination_account_id?: string;
  from_account_id?: string;
  to_account_id?: string;
  from_account_label?: string;
  to_account_label?: string;
}

interface TransactionItem {
  key: string;
  id: string;
  type: TransactionType;
  category: string;
  category_id?: string;
  journal_entry_id?: string;
  amount: number;
  currency: string;
  source_amount?: number;
  source_currency?: string;
  destination_amount?: number;
  destination_currency?: string;
  occurred_at: string;
  description: string;
  status: TransactionStatus;
  source_account_id?: string;
  source_account_label?: string;
  destination_account_id?: string;
  destination_account_label?: string;
  account_summary?: string;
}

interface TransactionFormValues {
  type: CreateSupportedTransactionType;
  category?: string;
  from_account_id?: string;
  to_account_id?: string;
  amount: number;
  currency: string;
  settlement_amount?: number;
  destination_amount?: number;
  date: dayjs.Dayjs;
  description?: string;
}

const CREATE_OPTIONS: { label: string; value: TransactionType; disabled?: boolean }[] = [
  { label: 'Expense', value: 'EXPENSE' },
  { label: 'Income', value: 'INCOME' },
  { label: 'Transfer', value: 'TRANSFER' },
  { label: 'AA Split (Read-only)', value: 'AA_SPLIT', disabled: true },
  { label: 'Exchange (Read-only)', value: 'EXCHANGE', disabled: true },
  { label: 'Repayment (Read-only)', value: 'REPAYMENT', disabled: true },
];

function parseTransferMetadata(metadata?: string): TransferMetadata | undefined {
  if (!metadata || metadata.trim() === '') {
    return undefined;
  }

  try {
    const parsed = JSON.parse(metadata);
    if (typeof parsed !== 'object' || parsed === null) {
      return undefined;
    }

    const normalizeString = (value: unknown) =>
      typeof value === 'string' && value.trim() ? value.trim() : undefined;

    return {
      source_account_id: normalizeString((parsed as Record<string, unknown>).source_account_id),
      destination_account_id: normalizeString((parsed as Record<string, unknown>).destination_account_id),
      from_account_id: normalizeString((parsed as Record<string, unknown>).from_account_id),
      to_account_id: normalizeString((parsed as Record<string, unknown>).to_account_id),
      from_account_label: normalizeString((parsed as Record<string, unknown>).from_account_label),
      to_account_label: normalizeString((parsed as Record<string, unknown>).to_account_label),
    };
  } catch {
    return undefined;
  }
}

function resolveAccountLabel(
  accountID: string | undefined,
  labelFromMetadata: string | undefined,
  accountLabelByID: Map<string, string>
) {
  if (labelFromMetadata) {
    return labelFromMetadata;
  }
  if (accountID) {
    return accountLabelByID.get(accountID);
  }
  return undefined;
}

function buildAccountSummary(sourceAccountLabel?: string, destinationAccountLabel?: string): string | undefined {
  if (sourceAccountLabel && destinationAccountLabel) {
    return `${sourceAccountLabel} -> ${destinationAccountLabel}`;
  }
  if (sourceAccountLabel) {
    return `From ${sourceAccountLabel}`;
  }
  if (destinationAccountLabel) {
    return `To ${destinationAccountLabel}`;
  }
  return undefined;
}

function buildTransactionItem(
  tx: Transaction,
  categoryMap: Map<string, string>,
  accountLabelByID: Map<string, string>
): TransactionItem {
  const metadata = parseTransferMetadata(tx.metadata);
  const sourceAccountID =
    tx.source_account_id || metadata?.source_account_id || metadata?.from_account_id;
  const destinationAccountID =
    tx.destination_account_id || metadata?.destination_account_id || metadata?.to_account_id;

  const sourceAccountLabel = resolveAccountLabel(
    sourceAccountID,
    metadata?.from_account_label || tx.legs?.[0]?.from_party?.name,
    accountLabelByID
  );
  const destinationAccountLabel = resolveAccountLabel(
    destinationAccountID,
    metadata?.to_account_label || tx.legs?.[0]?.to_party?.name,
    accountLabelByID
  );

  return {
    key: tx.id,
    id: tx.id,
    type: tx.type,
    category: tx.category_id ? categoryMap.get(tx.category_id) || 'Other' : '',
    category_id: tx.category_id,
    journal_entry_id: tx.journal_entry_id,
    amount: tx.amount,
    currency: tx.currency,
    source_amount: tx.source_amount,
    source_currency: tx.source_currency,
    destination_amount: tx.destination_amount,
    destination_currency: tx.destination_currency,
    occurred_at: tx.occurred_at || tx.created_at,
    description: tx.description,
    status: tx.status,
    source_account_id: sourceAccountID,
    source_account_label: sourceAccountLabel,
    destination_account_id: destinationAccountID,
    destination_account_label: destinationAccountLabel,
    account_summary: buildAccountSummary(sourceAccountLabel, destinationAccountLabel),
  };
}

function buildTransactionItems(
  transactions: Transaction[],
  categories: Category[],
  accountLabelByID: Map<string, string>
): TransactionItem[] {
  const categoryMap = new Map(categories.map((category) => [category.id, category.name]));
  return transactions.map((transaction) =>
    buildTransactionItem(transaction, categoryMap, accountLabelByID)
  );
}

function getStatusColor(status: TransactionStatus) {
  if (status === 'COMPLETED') {
    return 'green';
  }
  if (status === 'PENDING') {
    return 'orange';
  }
  return 'red';
}

function getAmountColor(type: TransactionType) {
  if (type === 'INCOME') {
    return '#3f8600';
  }
  if (type === 'EXPENSE') {
    return '#cf1322';
  }
  return '#1f1f1f';
}

function getAmountPrefix(type: TransactionType) {
  if (type === 'INCOME') {
    return '+';
  }
  if (type === 'EXPENSE') {
    return '-';
  }
  return '';
}

function getRequiredCategoryType(type: TransactionType): CategoryType | undefined {
  if (type === 'EXPENSE' || type === 'INCOME') {
    return type;
  }
  return undefined;
}

function getPostingLabel(record: TransactionItem): string {
  if (record.status !== 'COMPLETED') {
    return 'Pending business document';
  }
  if (record.type === 'TRANSFER') {
    return 'Completed and auto-posted (balance sheet only)';
  }
  if (record.journal_entry_id) {
    return 'Completed and auto-posted';
  }
  return 'Completed without auto-post';
}

function formatTransactionPrimaryAmount(record: TransactionItem, preferredCurrency: string, convertedAmount?: number): string {
  if (record.type === 'TRANSFER' && record.source_amount && record.source_currency) {
    return formatDualAmount(
      record.source_amount,
      record.source_currency,
      preferredCurrency,
      convertedAmount
    );
  }

  return formatDualAmount(record.amount, record.currency, preferredCurrency, convertedAmount);
}

function formatTransactionCounterAmount(record: TransactionItem): string | undefined {
  if (record.type === 'TRANSFER') {
    if (!record.destination_amount || !record.destination_currency) {
      return undefined;
    }
    if (
      record.source_amount
      && record.source_currency
      && record.destination_amount === record.source_amount
      && record.destination_currency === record.source_currency
    ) {
      return undefined;
    }

    return `To ${formatMoney(record.destination_amount, record.destination_currency)}`;
  }

  if (record.type === 'EXPENSE' && record.source_amount && record.source_currency) {
    if (record.source_amount === record.amount && record.source_currency === record.currency) {
      return undefined;
    }
    return `Settlement ${formatMoney(record.source_amount, record.source_currency)}`;
  }

  if (record.type === 'INCOME' && record.destination_amount && record.destination_currency) {
    if (record.destination_amount === record.amount && record.destination_currency === record.currency) {
      return undefined;
    }
    return `Settlement ${formatMoney(record.destination_amount, record.destination_currency)}`;
  }

  return undefined;
}

export default function TransactionsPage() {
  const router = useRouter();
  const screens = useBreakpoint();
  const isMobile = !screens.md;
  const { user } = useAuthStore();
  const [transactions, setTransactions] = useState<TransactionItem[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [submitLoading, setSubmitLoading] = useState(false);
  const [rowActionId, setRowActionId] = useState<string | null>(null);
  const [currencyManuallyChanged, setCurrencyManuallyChanged] = useState(false);
  const [typeFilter, setTypeFilter] = useState<TransactionType | undefined>();
  const [categoryFilter, setCategoryFilter] = useState<string | undefined>();
  const [currencyFilter, setCurrencyFilter] = useState<string | undefined>();
  const [statusFilter, setStatusFilter] = useState<TransactionStatus | undefined>();
  const [form] = Form.useForm<TransactionFormValues>();
  const preferredCurrency = normalizeCurrency(user?.preferred_currency);
  const watchedType = Form.useWatch('type', form) || 'EXPENSE';
  const watchedCurrency = normalizeCurrency(Form.useWatch('currency', form) || preferredCurrency);
  const watchedSourceAccountID = Form.useWatch('from_account_id', form);
  const watchedDestinationAccountID = Form.useWatch('to_account_id', form);
  const watchedAmount = Number(Form.useWatch('amount', form) || 0);
  const watchedDestinationAmount = Number(Form.useWatch('destination_amount', form) || 0);
  const isTransferType = watchedType === 'TRANSFER';
  const requiresCategory = watchedType === 'EXPENSE' || watchedType === 'INCOME';
  const requiresSourceAccount = watchedType === 'EXPENSE' || watchedType === 'TRANSFER';
  const requiresDestinationAccount = watchedType === 'INCOME' || watchedType === 'TRANSFER';
  const accountLabelByID = useMemo(
    () =>
      new Map(
        accounts.map((account) => [account.id, `${account.code} · ${account.name}`])
      ),
    [accounts]
  );

  useEffect(() => {
    if (typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('create') === '1') {
      setModalOpen(true);
      router.replace('/dashboard/transactions');
    }
  }, [router]);

  useEffect(() => {
    if (!user?.tenant_id) {
      return;
    }

    const fetchData = async () => {
      try {
        setLoading(true);
        await journalApi.ensureTenantReady(user);

        const [txResponse, categoryList, accountList] = await Promise.all([
          transactionApi.list({ page: 1, page_size: 100 }),
          categoryApi.list().catch(() => []),
          journalApi.listAccounts().catch(() => []),
        ]);

        setCategories(categoryList);
        const sortedAccounts = accountList.sort((left, right) => left.code.localeCompare(right.code));
        setAccounts(sortedAccounts);

        const accountLabels = new Map(sortedAccounts.map((account) => [account.id, `${account.code} · ${account.name}`]));
        setTransactions(buildTransactionItems(txResponse.transactions, categoryList, accountLabels));
      } catch (error) {
        console.error('Failed to fetch transactions:', error);
        message.error('Failed to load transactions');
      } finally {
        setLoading(false);
      }
    };

    void fetchData();
  }, [user]);

  const supportedCategoryType = getRequiredCategoryType(watchedType);
  const categoryOptions = useMemo(
    () =>
      categories
        .filter((category) => !supportedCategoryType || category.type === supportedCategoryType)
        .map((category) => ({
          value: category.id,
          label: category.name,
        })),
    [categories, supportedCategoryType]
  );

  const activeAccounts = useMemo(
    () => accounts.filter((account) => account.status === 'ACTIVE'),
    [accounts]
  );

  const transactionCurrencyOptions = useMemo(
    () => buildCurrencyOptions(activeAccounts.map((account) => account.currency), [preferredCurrency]),
    [activeAccounts, preferredCurrency]
  );
  const defaultTransactionCurrency =
    transactionCurrencyOptions.find((option) => option.value === preferredCurrency)?.value
    || transactionCurrencyOptions[0]?.value
    || preferredCurrency;

  const accountOptions = useMemo(
    () =>
      activeAccounts.map((account) => ({
        value: account.id,
        label: `${account.code} · ${account.name} (${normalizeCurrency(account.currency)})`,
      })),
    [activeAccounts]
  );

  const activeAccountByID = useMemo(
    () => new Map(activeAccounts.map((account) => [account.id, account])),
    [activeAccounts]
  );

  const selectedSourceAccount = watchedSourceAccountID ? activeAccountByID.get(watchedSourceAccountID) : undefined;
  const selectedDestinationAccount = watchedDestinationAccountID ? activeAccountByID.get(watchedDestinationAccountID) : undefined;
  const sourceAccountCurrency = normalizeCurrency(selectedSourceAccount?.currency || watchedCurrency);
  const destinationAccountCurrency = normalizeCurrency(selectedDestinationAccount?.currency || watchedCurrency);
  const requiresSettlementOverride =
    (watchedType === 'EXPENSE' && !!selectedSourceAccount && sourceAccountCurrency !== watchedCurrency)
    || (watchedType === 'INCOME' && !!selectedDestinationAccount && destinationAccountCurrency !== watchedCurrency);
  const isCrossCurrencyTransfer =
    isTransferType
    && !!selectedSourceAccount
    && !!selectedDestinationAccount
    && sourceAccountCurrency !== destinationAccountCurrency;

  useEffect(() => {
    setCurrencyManuallyChanged(false);
  }, [watchedType]);

  useEffect(() => {
    if (isTransferType || currencyManuallyChanged) {
      return;
    }

    const inferredCurrency =
      watchedType === 'EXPENSE'
        ? (selectedSourceAccount ? normalizeCurrency(selectedSourceAccount.currency) : undefined)
        : watchedType === 'INCOME'
          ? (selectedDestinationAccount ? normalizeCurrency(selectedDestinationAccount.currency) : undefined)
          : undefined;

    if (!inferredCurrency || watchedCurrency === inferredCurrency) {
      return;
    }

    if (!transactionCurrencyOptions.some((option) => option.value === inferredCurrency)) {
      return;
    }

    form.setFieldValue('currency', inferredCurrency);
  }, [
    currencyManuallyChanged,
    form,
    isTransferType,
    selectedDestinationAccount,
    selectedSourceAccount,
    watchedCurrency,
    watchedType,
    transactionCurrencyOptions,
  ]);

  useEffect(() => {
    if (!requiresCategory) {
      if (form.getFieldValue('category')) {
        form.setFieldValue('category', undefined);
      }
      return;
    }

    const selectedCategory = form.getFieldValue('category');
    if (selectedCategory && !categoryOptions.some((option) => option.value === selectedCategory)) {
      form.setFieldValue('category', undefined);
    }
  }, [categoryOptions, form, requiresCategory]);

  useEffect(() => {
    const selectedFrom = form.getFieldValue('from_account_id');
    if (
      (!requiresSourceAccount && selectedFrom)
      || (selectedFrom && !accountOptions.some((option) => option.value === selectedFrom))
    ) {
      form.setFieldValue('from_account_id', undefined);
    }

    const selectedTo = form.getFieldValue('to_account_id');
    if (
      (!requiresDestinationAccount && selectedTo)
      || (selectedTo && !accountOptions.some((option) => option.value === selectedTo))
    ) {
      form.setFieldValue('to_account_id', undefined);
    }
  }, [accountOptions, form, requiresDestinationAccount, requiresSourceAccount]);

  useEffect(() => {
    if (isTransferType) {
      if (selectedSourceAccount && watchedCurrency !== sourceAccountCurrency) {
        form.setFieldValue('currency', sourceAccountCurrency);
      }
      if (!isCrossCurrencyTransfer) {
        if (watchedAmount > 0 && watchedDestinationAmount !== watchedAmount) {
          form.setFieldValue('destination_amount', watchedAmount);
        }
      } else if (!form.getFieldValue('destination_amount') && watchedAmount > 0) {
        form.setFieldValue('destination_amount', watchedAmount);
      }
      if (form.getFieldValue('settlement_amount')) {
        form.setFieldValue('settlement_amount', undefined);
      }
      return;
    }

    if (form.getFieldValue('destination_amount')) {
      form.setFieldValue('destination_amount', undefined);
    }

    if (!requiresSettlementOverride && form.getFieldValue('settlement_amount')) {
      form.setFieldValue('settlement_amount', undefined);
    }
  }, [
    form,
    isCrossCurrencyTransfer,
    isTransferType,
    requiresSettlementOverride,
    selectedSourceAccount,
    sourceAccountCurrency,
    watchedAmount,
    watchedCurrency,
    watchedDestinationAmount,
  ]);

  const handleDelete = async (id: string) => {
    try {
      setRowActionId(id);
      await transactionApi.delete(id);
      setTransactions((current) => current.filter((transaction) => transaction.key !== id));
      message.success('Transaction deleted');
    } catch (error) {
      console.error('Failed to delete transaction:', error);
      message.error(getActionErrorMessage(error, 'Failed to delete transaction') || 'Failed to delete transaction');
    } finally {
      setRowActionId(null);
    }
  };

  const handleComplete = async (id: string) => {
    try {
      setRowActionId(id);
      const completedTransaction = await transactionApi.complete(id);
      const categoryMap = new Map(categories.map((category) => [category.id, category.name]));
      setTransactions((current) =>
        current.map((transaction) =>
          transaction.id === id
            ? buildTransactionItem(completedTransaction, categoryMap, accountLabelByID)
            : transaction
        )
      );
      if (completedTransaction.journal_entry_id) {
        message.success('Transaction completed and posted to journal');
        message.info('This completed transaction now affects reports and the ledger.');
      } else if (completedTransaction.type === 'TRANSFER') {
        message.success('Transfer completed');
        message.info('TRANSFER completion uses transfer auto-post semantics for account movement.');
      } else {
        message.success('Transaction completed');
        message.info('This completed transaction has no automatic journal posting in this flow.');
      }
    } catch (error) {
      console.error('Failed to complete transaction:', error);
      message.error(getActionErrorMessage(error, 'Failed to complete transaction') || 'Failed to complete transaction');
    } finally {
      setRowActionId(null);
    }
  };

  const handleSubmit = async (values: TransactionFormValues) => {
    try {
      setSubmitLoading(true);
      const occurredAt = values.date.format('YYYY-MM-DD');
      let createdTransaction: Transaction;

      const sourceAccount = values.from_account_id
        ? activeAccounts.find((account) => account.id === values.from_account_id)
        : undefined;
      const destinationAccount = values.to_account_id
        ? activeAccounts.find((account) => account.id === values.to_account_id)
        : undefined;

      if (values.type === 'TRANSFER') {
        if (!sourceAccount || !destinationAccount || sourceAccount.id === destinationAccount.id) {
          throw new Error('Please select two different accounts for transfer');
        }

        const sourceCurrency = normalizeCurrency(sourceAccount.currency);
        const destinationCurrency = normalizeCurrency(destinationAccount.currency);
        const destinationAmount = sourceCurrency === destinationCurrency
          ? values.amount
          : Number(values.destination_amount || 0);
        if (sourceCurrency !== destinationCurrency && destinationAmount <= 0) {
          throw new Error('Please enter the destination amount for cross-currency transfers');
        }

        const fromLabel = `${sourceAccount.code} · ${sourceAccount.name}`;
        const toLabel = `${destinationAccount.code} · ${destinationAccount.name}`;
        const description = values.description?.trim() || `Transfer ${fromLabel} -> ${toLabel}`;
        const transferDraft = await transactionApi.create({
          type: 'TRANSFER',
          description,
          amount: values.amount,
          currency: sourceCurrency,
          source_amount: values.amount,
          source_currency: sourceCurrency,
          destination_amount: destinationAmount,
          destination_currency: destinationCurrency,
          source_account_id: sourceAccount.id,
          destination_account_id: destinationAccount.id,
          occurred_at: occurredAt,
          metadata: JSON.stringify({
            source_account_id: sourceAccount.id,
            destination_account_id: destinationAccount.id,
            from_account_id: sourceAccount.id,
            to_account_id: destinationAccount.id,
            from_account_label: fromLabel,
            to_account_label: toLabel,
            source_amount: String(values.amount),
            source_currency: sourceCurrency,
            destination_amount: String(destinationAmount),
            destination_currency: destinationCurrency,
          }),
        } as unknown as Partial<Transaction>);

        createdTransaction =
          transferDraft.status === 'PENDING'
            ? await transactionApi.complete(transferDraft.id)
            : transferDraft;
      } else {
        const metadataPayload: Record<string, string | undefined> = {};
        const currency = normalizeCurrency(values.currency);
        if (sourceAccount) {
          metadataPayload.source_account_id = sourceAccount.id;
          metadataPayload.from_account_id = sourceAccount.id;
          metadataPayload.from_account_label = `${sourceAccount.code} · ${sourceAccount.name}`;
        }
        if (destinationAccount) {
          metadataPayload.destination_account_id = destinationAccount.id;
          metadataPayload.to_account_id = destinationAccount.id;
          metadataPayload.to_account_label = `${destinationAccount.code} · ${destinationAccount.name}`;
        }

        if (values.type === 'EXPENSE' && sourceAccount && sourceAccountCurrency !== currency) {
          metadataPayload.source_amount = String(values.settlement_amount || '');
          metadataPayload.source_currency = normalizeCurrency(sourceAccount.currency);
        }
        if (values.type === 'INCOME' && destinationAccount && destinationAccountCurrency !== currency) {
          metadataPayload.destination_amount = String(values.settlement_amount || '');
          metadataPayload.destination_currency = normalizeCurrency(destinationAccount.currency);
        }

        createdTransaction = await transactionApi.create({
          type: values.type,
          description: values.description?.trim() || '',
          amount: values.amount,
          category_id: values.category,
          currency,
          occurred_at: occurredAt,
          source_account_id: sourceAccount?.id,
          destination_account_id: destinationAccount?.id,
          source_amount:
            values.type === 'EXPENSE' && sourceAccount && sourceAccountCurrency !== currency
              ? Number(values.settlement_amount || 0)
              : undefined,
          source_currency:
            values.type === 'EXPENSE' && sourceAccount && sourceAccountCurrency !== currency
              ? normalizeCurrency(sourceAccount.currency)
              : undefined,
          destination_amount:
            values.type === 'INCOME' && destinationAccount && destinationAccountCurrency !== currency
              ? Number(values.settlement_amount || 0)
              : undefined,
          destination_currency:
            values.type === 'INCOME' && destinationAccount && destinationAccountCurrency !== currency
              ? normalizeCurrency(destinationAccount.currency)
              : undefined,
          metadata: Object.keys(metadataPayload).length ? JSON.stringify(metadataPayload) : undefined,
        });
      }

      const categoryMap = new Map(categories.map((category) => [category.id, category.name]));
      const nextTransaction = buildTransactionItem(createdTransaction, categoryMap, accountLabelByID);

      setTransactions((current) => [nextTransaction, ...current]);
      setModalOpen(false);
      form.resetFields();
      form.setFieldsValue({
        date: dayjs(),
        type: 'EXPENSE',
        currency: defaultTransactionCurrency,
      });
      setCurrencyManuallyChanged(false);

      if (createdTransaction.type === 'TRANSFER') {
        message.success('Transfer created and completed');
        message.info('Transfer entries are created and completed in one step with transfer auto-post semantics.');
      } else {
        message.success('Transaction created. Complete it to sync reports and journal posting.');
      }
    } catch (error) {
      console.error('Failed to create transaction:', error);
      message.error(getActionErrorMessage(error, 'Failed to create transaction') || 'Failed to create transaction');
    } finally {
      setSubmitLoading(false);
    }
  };

  const conversionItems = useMemo(
    () =>
      transactions.map((transaction) => ({
        id: transaction.id,
        amount: transaction.source_amount || transaction.amount,
        currency: transaction.source_currency || transaction.currency || preferredCurrency,
      })),
    [preferredCurrency, transactions]
  );

  const { convertedMap, error: conversionError, lastUpdated, refresh } = useCurrencyConversion(
    conversionItems,
    preferredCurrency
  );

  const containsReadOnlyTypes = transactions.some((transaction) => !['EXPENSE', 'INCOME', 'TRANSFER'].includes(transaction.type));

  const currencyOptions = useMemo(
    () => buildCurrencyOptions(
      transactions.flatMap((transaction) => [transaction.currency, transaction.destination_currency]),
      [preferredCurrency]
    ),
    [preferredCurrency, transactions]
  );

  const filteredTransactions = useMemo(
    () =>
      transactions.filter((transaction) => {
        if (typeFilter && transaction.type !== typeFilter) {
          return false;
        }
        if (categoryFilter && transaction.category_id !== categoryFilter) {
          return false;
        }
        if (currencyFilter && normalizeCurrency(transaction.currency) !== currencyFilter) {
          return false;
        }
        if (statusFilter && transaction.status !== statusFilter) {
          return false;
        }
        return true;
      }),
    [categoryFilter, currencyFilter, statusFilter, transactions, typeFilter]
  );

  const columns: ColumnsType<TransactionItem> = [
    {
      title: 'Date',
      dataIndex: 'occurred_at',
      key: 'occurred_at',
      render: (value: string) => dayjs(value).format('MMM D, YYYY'),
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
      render: (value: string) => value || 'Untitled transaction',
    },
    {
      title: 'Type',
      dataIndex: 'type',
      key: 'type',
      render: (value: TransactionType) => <Tag>{value}</Tag>,
    },
    {
      title: 'Category',
      dataIndex: 'category',
      key: 'category',
      render: (category: string) => (category ? <Tag>{category}</Tag> : '-'),
    },
    {
      title: 'Accounts',
      key: 'accounts',
      render: (_: unknown, record: TransactionItem) => record.account_summary || '-',
    },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number, record: TransactionItem) => (
        <Space direction="vertical" size={0}>
          <Text style={{ color: getAmountColor(record.type), margin: 0 }}>
            {getAmountPrefix(record.type)}
            {formatTransactionPrimaryAmount(record, preferredCurrency, convertedMap[record.id]?.converted)}
          </Text>
          {formatTransactionCounterAmount(record) ? (
            <Text type="secondary">{formatTransactionCounterAmount(record)}</Text>
          ) : null}
        </Space>
      ),
    },
    {
      title: 'Currency',
      dataIndex: 'currency',
      key: 'currency',
      render: (_: string, record: TransactionItem) => (
        <Space size={[4, 4]} wrap>
          {record.type === 'TRANSFER' ? (
            <>
              <Tag>{`From ${normalizeCurrency(record.source_currency || record.currency)}`}</Tag>
              {record.destination_currency ? (
                <Tag color="blue">{`To ${normalizeCurrency(record.destination_currency)}`}</Tag>
              ) : null}
            </>
          ) : (
            <>
              <Tag>{normalizeCurrency(record.currency)}</Tag>
              {record.type === 'EXPENSE' && record.source_currency && record.source_currency !== record.currency ? (
                <Tag color="blue">{`Settle ${normalizeCurrency(record.source_currency)}`}</Tag>
              ) : null}
              {record.type === 'INCOME' && record.destination_currency && record.destination_currency !== record.currency ? (
                <Tag color="blue">{`Settle ${normalizeCurrency(record.destination_currency)}`}</Tag>
              ) : null}
            </>
          )}
        </Space>
      ),
    },
    {
      title: 'Lifecycle',
      dataIndex: 'status',
      key: 'status',
      render: (_: TransactionStatus, record: TransactionItem) => (
        <div>
          <Space size={[0, 8]} wrap>
            <Tag color={getStatusColor(record.status)}>{record.status}</Tag>
            <Tag color={record.journal_entry_id ? 'blue' : 'default'}>{getPostingLabel(record)}</Tag>
            {record.journal_entry_id ? <Tag color="blue">JOURNAL POSTED</Tag> : null}
          </Space>
          {record.type === 'TRANSFER' ? (
            <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
              Completed on create with transfer auto-post semantics
            </Text>
          ) : null}
        </div>
      ),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: unknown, record: TransactionItem) => (
        <Space>
          {record.status === 'PENDING' ? (
            <Button
              type="text"
              icon={<CheckOutlined />}
              size="small"
              loading={rowActionId === record.id}
              onClick={() => void handleComplete(record.id)}
            >
              Complete
            </Button>
          ) : (
            <Text type="secondary">Locked</Text>
          )}
          {record.status === 'PENDING' ? (
            <Popconfirm
              title="Cancel pending transaction?"
              description="Only pending business documents can be cancelled from this page."
              okText="Delete"
              cancelText="Cancel"
              onConfirm={() => void handleDelete(record.id)}
            >
              <Button
                type="text"
                danger
                icon={<DeleteOutlined />}
                size="small"
                loading={rowActionId === record.id}
              >
                Delete
              </Button>
            </Popconfirm>
          ) : null}
        </Space>
      ),
    },
  ];

  return (
    <div style={{ minWidth: 0 }}>
      <div
        style={{
          display: 'flex',
          flexDirection: isMobile ? 'column' : 'row',
          justifyContent: 'space-between',
          alignItems: isMobile ? 'stretch' : 'center',
          gap: 12,
          marginBottom: 24,
        }}
      >
        <div style={{ minWidth: 0 }}>
          <Title level={isMobile ? 4 : 3} style={{ margin: 0 }}>
            Transactions
          </Title>
          <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
            Transactions are business documents. Expense and income entries use categories plus explicit settlement accounts, then stay pending until you complete them. Transfer entries move funds directly between accounts and skip income/expense analytics.
          </Text>
        </div>

        <Space direction={isMobile ? 'vertical' : 'horizontal'} size={8} style={{ width: isMobile ? '100%' : undefined }}>
          <Button block={isMobile} onClick={() => void refresh()}>
            Refresh Rates
          </Button>
          <Button
            block={isMobile}
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setCurrencyManuallyChanged(false);
              setModalOpen(true);
            }}
          >
            Add Transaction
          </Button>
        </Space>
      </div>

      {conversionError ? (
        <Alert
          type="warning"
          showIcon
          message="Exchange conversion unavailable. Showing original amounts."
          style={{ marginBottom: 16 }}
        />
      ) : null}

      {lastUpdated ? (
        <Text type="secondary" style={{ display: 'block', marginBottom: 12 }}>
          Rates updated: {dayjs(lastUpdated).format('YYYY-MM-DD HH:mm:ss')}
        </Text>
      ) : null}

      <Alert
        type="info"
        showIcon
        message="Pending transactions stay out of reports and ledger until you complete them."
        description="Each base transaction type auto-balances two ledger accounts. Expense and income stay pending until completion; transfer is created and completed in one step. Cross-currency cases can keep different source/destination amounts and both values remain visible in this UI."
        style={{ marginBottom: 16 }}
      />

      <Alert
        type="info"
        showIcon
        message="Transfer entries create and post themselves immediately."
        description="Transfer entries are created and completed in one step. Use this page for operating transactions first, then finish pending items to refresh reports and the ledger."
        style={{ marginBottom: 16 }}
      />

      {containsReadOnlyTypes ? (
        <Alert
          type="warning"
          showIcon
          message="Some transaction types are currently read-only in the UI."
          description="AA_SPLIT, EXCHANGE, and REPAYMENT documents can be reviewed here, but this screen only creates EXPENSE, INCOME, and TRANSFER documents."
          style={{ marginBottom: 16 }}
        />
      ) : null}

      <Card style={{ marginBottom: 16 }}>
        <Space direction={isMobile ? 'vertical' : 'horizontal'} size={8} wrap style={{ width: '100%' }}>
          <Select
            allowClear
            placeholder="Filter by type"
            value={typeFilter}
            onChange={(value) => setTypeFilter(value)}
            options={CREATE_OPTIONS.map((option) => ({
              label: option.label.replace(' (Read-only)', ''),
              value: option.value,
            }))}
            style={{ minWidth: 180 }}
          />
          <Select
            allowClear
            placeholder="Filter by category"
            value={categoryFilter}
            onChange={(value) => setCategoryFilter(value)}
            options={categories.map((category) => ({ label: category.name, value: category.id }))}
            style={{ minWidth: 220 }}
          />
          <Select
            allowClear
            placeholder="Filter by currency"
            value={currencyFilter}
            onChange={(value) => setCurrencyFilter(value)}
            options={currencyOptions}
            style={{ minWidth: 160 }}
          />
          <Select
            allowClear
            placeholder="Filter by status"
            value={statusFilter}
            onChange={(value) => setStatusFilter(value)}
            options={[
              { label: 'Pending', value: 'PENDING' },
              { label: 'Completed', value: 'COMPLETED' },
              { label: 'Cancelled', value: 'CANCELLED' },
            ]}
            style={{ minWidth: 160 }}
          />
          <Button
            onClick={() => {
              setTypeFilter(undefined);
              setCategoryFilter(undefined);
              setCurrencyFilter(undefined);
              setStatusFilter(undefined);
            }}
          >
            Clear Filters
          </Button>
          <Text type="secondary">
            {filteredTransactions.length} / {transactions.length} transactions
          </Text>
        </Space>
      </Card>

      <Card styles={{ body: { padding: isMobile ? 16 : 24 } }}>
        {isMobile ? (
          loading ? (
            <List
              dataSource={[1, 2, 3]}
              renderItem={(item) => (
                <List.Item key={item} style={{ paddingInline: 0 }}>
                  <Card size="small" style={{ width: '100%' }} loading />
                </List.Item>
              )}
            />
          ) : filteredTransactions.length > 0 ? (
            <List
              dataSource={filteredTransactions}
              split={false}
              renderItem={(transaction) => (
                <List.Item style={{ paddingInline: 0, paddingTop: 0, paddingBottom: 12, border: 'none' }}>
                  <Card size="small" style={{ width: '100%', borderRadius: 16 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 }}>
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <Space size={[8, 8]} wrap style={{ marginBottom: 10 }}>
                          <Tag color={getStatusColor(transaction.status)}>{transaction.status}</Tag>
                          <Tag>{transaction.type}</Tag>
                          {transaction.category ? <Tag>{transaction.category}</Tag> : null}
                          {transaction.account_summary ? <Tag color="geekblue">{transaction.account_summary}</Tag> : null}
                          {transaction.journal_entry_id ? <Tag color="blue">JOURNAL POSTED</Tag> : null}
                        </Space>

                        <Text strong style={{ display: 'block', fontSize: 15, lineHeight: 1.4, wordBreak: 'break-word' }}>
                          {transaction.description || 'Untitled transaction'}
                        </Text>
                        <Text type="secondary" style={{ display: 'block', marginTop: 6 }}>
                          {dayjs(transaction.occurred_at).format('MMM D, YYYY')}
                        </Text>
                        <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
                          {getPostingLabel(transaction)}
                        </Text>
                        {transaction.type === 'TRANSFER' ? (
                          <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
                            Completed on create with transfer auto-post semantics
                          </Text>
                        ) : null}
                        {transaction.account_summary ? (
                          <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
                            Accounts: {transaction.account_summary}
                          </Text>
                        ) : null}
                        <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
                          Currency: {normalizeCurrency(transaction.currency)}
                          {transaction.type === 'EXPENSE' && transaction.source_currency && transaction.source_currency !== transaction.currency
                            ? ` | Settle ${normalizeCurrency(transaction.source_currency)}`
                            : ''}
                          {transaction.type === 'INCOME' && transaction.destination_currency && transaction.destination_currency !== transaction.currency
                            ? ` | Settle ${normalizeCurrency(transaction.destination_currency)}`
                            : ''}
                          {transaction.type === 'TRANSFER' && transaction.destination_currency
                            ? ` -> ${normalizeCurrency(transaction.destination_currency)}`
                            : ''}
                        </Text>
                      </div>

                      <Text
                        strong
                        style={{
                          color: getAmountColor(transaction.type),
                          whiteSpace: 'nowrap',
                          textAlign: 'right',
                        }}
                      >
                        {getAmountPrefix(transaction.type)}
                        {formatTransactionPrimaryAmount(transaction, preferredCurrency, convertedMap[transaction.id]?.converted)}
                      </Text>
                    </div>

                    {formatTransactionCounterAmount(transaction) ? (
                      <Text type="secondary" style={{ display: 'block', marginTop: 8, textAlign: 'right' }}>
                        {formatTransactionCounterAmount(transaction)}
                      </Text>
                    ) : null}

                    <Space direction="vertical" size={8} style={{ width: '100%', marginTop: 16 }}>
                      {transaction.status === 'PENDING' ? (
                        <Button
                          type="default"
                          icon={<CheckOutlined />}
                          block
                          loading={rowActionId === transaction.id}
                          onClick={() => void handleComplete(transaction.id)}
                        >
                          Complete
                        </Button>
                      ) : null}

                      {transaction.status === 'PENDING' ? (
                        <Popconfirm
                          title="Cancel pending transaction?"
                          description="Only pending business documents can be cancelled from this page."
                          okText="Delete"
                          cancelText="Cancel"
                          onConfirm={() => void handleDelete(transaction.id)}
                        >
                          <Button
                            danger
                            icon={<DeleteOutlined />}
                            block
                            loading={rowActionId === transaction.id}
                          >
                            Delete
                          </Button>
                        </Popconfirm>
                      ) : null}
                    </Space>
                  </Card>
                </List.Item>
              )}
            />
          ) : (
            <div style={{ textAlign: 'center', paddingBlock: 12 }}>
              <Text type="secondary">
                {transactions.length > 0 ? 'No transactions match current filters.' : 'No transactions yet'}
              </Text>
            </div>
          )
        ) : (
          <Table
            columns={columns}
            dataSource={filteredTransactions}
            loading={loading}
            pagination={{ pageSize: 10 }}
            rowKey="id"
            locale={{ emptyText: transactions.length > 0 ? 'No transactions match current filters.' : 'No transactions yet' }}
            scroll={{ x: 960 }}
          />
        )}
      </Card>

      <Modal
        title="Add Transaction"
        open={modalOpen}
        onCancel={() => {
          setModalOpen(false);
          form.resetFields();
          setCurrencyManuallyChanged(false);
        }}
        footer={null}
        width={isMobile ? 'calc(100vw - 24px)' : 560}
        styles={{ body: { padding: isMobile ? 16 : 24 } }}
      >
        <Alert
          type="info"
          showIcon
          message="Quick create supports EXPENSE, INCOME, and TRANSFER."
          description="Expense and income use category + settlement account. Transfer uses source + destination account. Transfer entries are created and completed in one step, and all three types auto-balance account postings."
          style={{ marginBottom: 16 }}
        />

        <Form
          form={form}
          layout="vertical"
          initialValues={{ date: dayjs(), type: 'EXPENSE', currency: defaultTransactionCurrency }}
          onFinish={(values) => void handleSubmit(values)}
        >
          <Form.Item name="type" label="Type" rules={[{ required: true }]}>
            <Select placeholder="Select type" options={CREATE_OPTIONS} />
          </Form.Item>

          {requiresCategory ? (
            <>
              <Form.Item
                name="category"
                label="Category"
                rules={[{ required: true, message: 'Please select a category' }]}
                extra={supportedCategoryType ? `Showing ${supportedCategoryType.toLowerCase()} categories only.` : undefined}
              >
                <Select placeholder="Select category" options={categoryOptions} />
              </Form.Item>

              {categoryOptions.length === 0 ? (
                <Alert
                  type="warning"
                  showIcon
                  message="No matching categories are available."
                  description="Create a category with the same business type before saving this transaction."
                  style={{ marginBottom: 16 }}
                />
              ) : null}
            </>
          ) : null}

          {requiresSourceAccount ? (
            <Form.Item
              name="from_account_id"
              label={isTransferType ? 'From Account' : 'Spend From Account'}
              rules={[{ required: true, message: 'Please select a source account' }]}
            >
              <Select showSearch placeholder="Select source account" options={accountOptions} optionFilterProp="label" />
            </Form.Item>
          ) : null}

          {requiresDestinationAccount ? (
            <Form.Item
              name="to_account_id"
              label={isTransferType ? 'To Account' : 'Deposit To Account'}
              dependencies={['from_account_id']}
              rules={[
                { required: true, message: 'Please select a destination account' },
                ({ getFieldValue }) => ({
                  validator(_, value: string | undefined) {
                    const fromAccountID = getFieldValue('from_account_id');
                    if (!isTransferType || !value || !fromAccountID || value !== fromAccountID) {
                      return Promise.resolve();
                    }
                    return Promise.reject(new Error('Destination account must be different from source account'));
                  },
                }),
              ]}
            >
              <Select showSearch placeholder="Select destination account" options={accountOptions} optionFilterProp="label" />
            </Form.Item>
          ) : null}

          {(requiresSourceAccount || requiresDestinationAccount) && accountOptions.length === 0 ? (
            <Alert
              type="warning"
              showIcon
              message="No active accounts are available."
              description="Create or activate accounts on the Accounts page before saving transactions."
              style={{ marginBottom: 16 }}
            />
          ) : null}

          {isTransferType && accountOptions.length < 2 ? (
            <Alert
              type="warning"
              showIcon
              message="At least two active accounts are required for TRANSFER."
              description="Create or activate more accounts on the Accounts page before creating transfer transactions."
              style={{ marginBottom: 16 }}
            />
          ) : null}

          {!isTransferType && transactionCurrencyOptions.length === 0 ? (
            <Alert
              type="warning"
              showIcon
              message="No account currencies are available."
              description="Create at least one active account before creating expense or income transactions."
              style={{ marginBottom: 16 }}
            />
          ) : null}

          {isTransferType ? (
            <>
              <Form.Item name="amount" label={`From Amount${selectedSourceAccount ? ` (${sourceAccountCurrency})` : ''}`} rules={[{ required: true }]}>
                <InputNumber min={0.01} precision={2} style={{ width: '100%' }} prefix={selectedSourceAccount ? sourceAccountCurrency : 'SRC'} />
              </Form.Item>

              <Form.Item
                name="destination_amount"
                label={`To Amount${selectedDestinationAccount ? ` (${destinationAccountCurrency})` : ''}`}
                rules={[
                  { required: true, message: 'Please enter the destination amount' },
                  ({ getFieldValue }) => ({
                    validator(_, value: number | undefined) {
                      const fromAccountID = getFieldValue('from_account_id');
                      const toAccountID = getFieldValue('to_account_id');
                      if (!fromAccountID || !toAccountID || !selectedSourceAccount || !selectedDestinationAccount) {
                        return Promise.resolve();
                      }
                      if (sourceAccountCurrency === destinationAccountCurrency && Number(value || 0) !== Number(getFieldValue('amount') || 0)) {
                        return Promise.reject(new Error('Same-currency transfers must use identical source and destination amounts'));
                      }
                      return Promise.resolve();
                    },
                  }),
                ]}
              >
                <InputNumber
                  min={0.01}
                  precision={2}
                  style={{ width: '100%' }}
                  prefix={selectedDestinationAccount ? destinationAccountCurrency : 'DST'}
                  disabled={!!selectedSourceAccount && !!selectedDestinationAccount && sourceAccountCurrency === destinationAccountCurrency}
                />
              </Form.Item>

              {selectedSourceAccount && selectedDestinationAccount ? (
                <Alert
                  type={isCrossCurrencyTransfer ? 'info' : 'success'}
                  showIcon
                  message={
                    isCrossCurrencyTransfer
                      ? `Cross-currency transfer: ${sourceAccountCurrency} -> ${destinationAccountCurrency}`
                      : `Same-currency transfer: ${sourceAccountCurrency}`
                  }
                  description={
                    isCrossCurrencyTransfer
                      ? 'Submitting this transfer will create paired FX journal entries with clearing accounts so both account balances stay consistent.'
                      : 'Submitting this transfer will create one balanced journal entry between the two selected accounts.'
                  }
                  style={{ marginBottom: 16 }}
                />
              ) : null}
            </>
          ) : (
            <>
              <Form.Item name="amount" label="Transaction Amount" rules={[{ required: true }]}>
                <InputNumber min={0.01} precision={2} style={{ width: '100%' }} prefix={watchedCurrency} />
              </Form.Item>

              <Form.Item
                name="currency"
                label="Transaction Currency"
                rules={[{ required: true, message: 'Please select a transaction currency' }]}
              >
                <Select
                  showSearch
                  placeholder="Select transaction currency"
                  options={transactionCurrencyOptions}
                  optionFilterProp="label"
                  onChange={() => setCurrencyManuallyChanged(true)}
                />
              </Form.Item>

              {requiresSettlementOverride ? (
                <Form.Item
                  name="settlement_amount"
                  label={`Settlement Amount (${watchedType === 'EXPENSE' ? sourceAccountCurrency : destinationAccountCurrency})`}
                  rules={[{ required: true, message: 'Please enter the settlement amount used by the selected account' }]}
                  extra="This amount will be used for journal posting while the transaction amount remains your business/reporting amount."
                >
                  <InputNumber
                    min={0.01}
                    precision={2}
                    style={{ width: '100%' }}
                    prefix={watchedType === 'EXPENSE' ? sourceAccountCurrency : destinationAccountCurrency}
                  />
                </Form.Item>
              ) : null}
              {requiresSettlementOverride ? (
                <Alert
                  type="info"
                  showIcon
                  message="Cross-currency settlement detected"
                  description={`Business amount stays in ${watchedCurrency}, while settlement amount posts in ${watchedType === 'EXPENSE' ? sourceAccountCurrency : destinationAccountCurrency}.`}
                  style={{ marginBottom: 16 }}
                />
              ) : null}
            </>
          )}

          <Form.Item name="date" label="Business Date" rules={[{ required: true }]}>
            <DatePicker style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item name="description" label="Description">
            <Input.TextArea rows={2} />
          </Form.Item>

          <Alert
            type="info"
            showIcon
            message="This modal creates business documents, not manual journal entries."
            description="Use the Journal page for direct ledger adjustments. This page creates operating transactions first, then eligible ones can be completed and auto-posted."
            style={{ marginBottom: 16 }}
          />

          <Form.Item style={{ marginBottom: 0 }}>
            <Space direction={isMobile ? 'vertical' : 'horizontal'} style={{ width: '100%', justifyContent: 'flex-end' }}>
              <Button block={isMobile} onClick={() => setModalOpen(false)}>
                Cancel
              </Button>
              <Button
                block={isMobile}
                type="primary"
                htmlType="submit"
                loading={submitLoading}
                disabled={
                  (requiresCategory && categoryOptions.length === 0)
                  || ((requiresSourceAccount || requiresDestinationAccount) && accountOptions.length === 0)
                  || (isTransferType && accountOptions.length < 2)
                  || (!isTransferType && transactionCurrencyOptions.length === 0)
                }
              >
                Submit
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
