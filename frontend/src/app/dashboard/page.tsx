'use client';

import { Alert, Button, Card, Col, Grid, List, Row, Skeleton, Space, Statistic, Table, Tag, Typography } from 'antd';
import { ArrowDownOutlined, ArrowUpOutlined, DollarOutlined, PlusOutlined } from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import { useEffect, useMemo, useState } from 'react';
import dayjs from 'dayjs';
import { categoryApi, reportApi, transactionApi } from '@/lib/api';
import type { BalanceSummary, CategorySummary, Transaction } from '@/types';
import { useAuthStore } from '@/stores/auth';
import { CategoryPieChart } from '@/components/charts/CategoryPieChart';
import { useCurrencyConversion } from '@/hooks/useCurrencyConversion';
import { formatDualAmount, normalizeCurrency } from '@/lib/currency';

const { Title, Text } = Typography;
const { useBreakpoint } = Grid;
const CREATE_TRANSACTION_PATH = '/dashboard/transactions?create=1';

interface RecentTransaction extends Transaction {
  category_name?: string;
}

export default function DashboardPage() {
  const router = useRouter();
  const screens = useBreakpoint();
  const isMobile = !screens.md;
  const { isAuthenticated, user } = useAuthStore();
  const [loading, setLoading] = useState(true);
  const [balance, setBalance] = useState<BalanceSummary>({ total: 0, income: 0, expense: 0, pending: 0 });
  const [transactions, setTransactions] = useState<RecentTransaction[]>([]);
  const [categoryData, setCategoryData] = useState<CategorySummary[]>([]);
  const [currency, setCurrency] = useState('HKD');
  const preferredCurrency = normalizeCurrency(user?.preferred_currency);

  useEffect(() => {
    if (!isAuthenticated) {
      return;
    }

    let cancelled = false;

    const fetchData = async () => {
      try {
        setLoading(true);

        const currentPeriod = dayjs().format('YYYY-MM');
        const [balanceData, txData, categories, categoryReport] = await Promise.all([
          transactionApi.getBalance(),
          transactionApi.list({ page: 1, page_size: 5 }),
          categoryApi.list().catch(() => []),
          reportApi.getByCategory(currentPeriod, 'EXPENSE').catch(() => null),
        ]);

        if (cancelled) {
          return;
        }

        const categoryMap = new Map(categories.map((category) => [category.id, category.name]));
        const txList = txData.transactions.map((tx) => ({
          ...tx,
          category_name: tx.category_id ? categoryMap.get(tx.category_id) || 'Other' : undefined,
        }));

        setBalance(balanceData);
        setTransactions(txList);

        if (txList.length > 0 && txList[0].currency) {
          setCurrency(txList[0].currency);
        }

        if (categoryReport?.categories.length) {
          setCategoryData(categoryReport.categories.filter((item) => item.type === 'EXPENSE'));
          return;
        }

        const categoryMapFromTransactions = new Map<string, number>();
        txList.forEach((tx) => {
          if (tx.type === 'EXPENSE') {
            const categoryName = tx.category_name || 'Other';
            categoryMapFromTransactions.set(categoryName, (categoryMapFromTransactions.get(categoryName) || 0) + tx.amount);
          }
        });

        setCategoryData(
          Array.from(categoryMapFromTransactions.entries()).map(([category, amount]) => ({
            category,
            amount,
            type: 'EXPENSE',
          }))
        );
      } catch (error) {
        console.error('Failed to fetch dashboard data:', error);
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    fetchData();

    return () => {
      cancelled = true;
    };
  }, [isAuthenticated]);

  const conversionItems = useMemo(() => {
    const list = [
      { id: 'balance_total', amount: balance.total, currency },
      { id: 'balance_income', amount: balance.income, currency },
      { id: 'balance_expense', amount: balance.expense, currency },
      { id: 'balance_pending', amount: balance.pending, currency },
    ];

    transactions.forEach((tx) => {
      list.push({
        id: tx.id,
        amount: tx.amount,
        currency: tx.currency || currency,
      });
    });

    return list;
  }, [balance.expense, balance.income, balance.pending, balance.total, currency, transactions]);

  const { convertedMap, error: conversionError, lastUpdated, refresh } = useCurrencyConversion(conversionItems, preferredCurrency);

  const columns = useMemo(
    () => [
      {
        title: 'Date',
        dataIndex: 'occurred_at',
        key: 'date',
        render: (_: string, record: RecentTransaction) => dayjs(record.occurred_at || record.created_at).format('MMM D'),
      },
      {
        title: 'Description',
        dataIndex: 'description',
        key: 'description',
      },
      {
        title: 'Category',
        dataIndex: 'category_name',
        key: 'category',
        render: (name?: string) => (name ? <Tag>{name}</Tag> : '-'),
      },
      {
        title: 'Amount',
        dataIndex: 'amount',
        key: 'amount',
        render: (amount: number, record: RecentTransaction) => (
          <Text type={record.type === 'INCOME' ? 'success' : record.type === 'EXPENSE' ? 'danger' : undefined}>
            {record.type === 'INCOME' ? '+' : record.type === 'EXPENSE' ? '-' : ''}
            {formatDualAmount(
              amount,
              record.currency || currency,
              preferredCurrency,
              convertedMap[record.id]?.converted
            )}
          </Text>
        ),
      },
    ],
    [convertedMap, currency, preferredCurrency]
  );

  const ledgerButtons = (
    <Space
      direction={isMobile ? 'vertical' : 'horizontal'}
      size={8}
      style={{ width: isMobile ? '100%' : undefined }}
      wrap={!isMobile}
    >
      <Button block={isMobile} size="small" onClick={() => router.push('/dashboard/accounts')}>
        Accounts
      </Button>
      <Button block={isMobile} size="small" onClick={() => router.push('/dashboard/journal')}>
        Journal
      </Button>
      <Button block={isMobile} size="small" onClick={() => router.push('/dashboard/trial-balance')}>
        Trial Balance
      </Button>
    </Space>
  );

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
            Dashboard
          </Title>
          <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
            Snapshot of balances, cashflow, and recent bookkeeping activity.
          </Text>
        </div>

        <Space direction={isMobile ? 'vertical' : 'horizontal'} size={8} style={{ width: isMobile ? '100%' : undefined }}>
          <Button block={isMobile} onClick={refresh}>
            Refresh Rates
          </Button>
          <Button block={isMobile} type="primary" icon={<PlusOutlined />} onClick={() => router.push(CREATE_TRANSACTION_PATH)}>
            Add Transaction
          </Button>
        </Space>
      </div>

      {conversionError ? (
        <Alert
          type="warning"
          showIcon
          message="Exchange rate conversion unavailable. Showing original amounts."
          style={{ marginBottom: 16 }}
        />
      ) : null}

      {lastUpdated ? (
        <Text type="secondary" style={{ marginBottom: 16, display: 'block' }}>
          Rates updated: {dayjs(lastUpdated).format('YYYY-MM-DD HH:mm:ss')}
        </Text>
      ) : null}

      <Alert
        type="info"
        showIcon
        message="Completing supported transactions now updates both reports and the ledger."
        description="Expense, income, AA split, and repayment transactions auto-post journal entries on completion. Use Accounts and Journal to review synced bookkeeping or add manual adjustments, then check Trial Balance."
        action={isMobile ? undefined : ledgerButtons}
        style={{ marginBottom: isMobile ? 12 : 16 }}
      />

      {isMobile ? <div style={{ marginBottom: 16 }}>{ledgerButtons}</div> : null}

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            {loading ? (
              <Skeleton active paragraph={false} />
            ) : (
              <>
                <Statistic
                  title="Total Balance"
                  value={formatDualAmount(balance.total, currency, preferredCurrency, convertedMap.balance_total?.converted)}
                  prefix={<DollarOutlined />}
                />
                <Text type="secondary" style={{ fontSize: 12 }}>
                  <ArrowUpOutlined style={{ color: '#52c41a' }} /> From last month
                </Text>
              </>
            )}
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            {loading ? (
              <Skeleton active paragraph={false} />
            ) : (
              <Statistic
                title="Monthly Income"
                value={formatDualAmount(balance.income, currency, preferredCurrency, convertedMap.balance_income?.converted)}
                prefix={<ArrowUpOutlined style={{ color: '#52c41a' }} />}
                valueStyle={{ color: '#3f8600' }}
              />
            )}
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            {loading ? (
              <Skeleton active paragraph={false} />
            ) : (
              <Statistic
                title="Monthly Expense"
                value={formatDualAmount(balance.expense, currency, preferredCurrency, convertedMap.balance_expense?.converted)}
                prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
                valueStyle={{ color: '#cf1322' }}
              />
            )}
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            {loading ? (
              <Skeleton active paragraph={false} />
            ) : (
              <Statistic
                title="Pending Debts"
                value={formatDualAmount(balance.pending, currency, preferredCurrency, convertedMap.balance_pending?.converted)}
                prefix={<DollarOutlined />}
              />
            )}
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={14}>
          <Card title="Recent Transactions" extra={<Button type="link" onClick={() => router.push('/dashboard/transactions')}>View All</Button>}>
            {loading ? (
              <Skeleton active paragraph={{ rows: 5 }} />
            ) : transactions.length > 0 ? (
              isMobile ? (
                <List
                  dataSource={transactions}
                  split
                  renderItem={(record) => (
                    <List.Item style={{ paddingInline: 0 }}>
                      <div style={{ width: '100%' }}>
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'flex-start',
                            gap: 12,
                          }}
                        >
                          <div style={{ minWidth: 0, flex: 1 }}>
                            <Text strong style={{ display: 'block', lineHeight: 1.35, wordBreak: 'break-word' }}>
                              {record.description || 'Untitled transaction'}
                            </Text>
                            <Space size={[8, 8]} wrap style={{ marginTop: 8 }}>
                              {record.category_name ? <Tag>{record.category_name}</Tag> : null}
                              <Text type="secondary">{dayjs(record.occurred_at || record.created_at).format('MMM D')}</Text>
                            </Space>
                          </div>
                          <Text
                            type={record.type === 'INCOME' ? 'success' : record.type === 'EXPENSE' ? 'danger' : undefined}
                            strong
                            style={{ whiteSpace: 'nowrap' }}
                          >
                            {record.type === 'INCOME' ? '+' : record.type === 'EXPENSE' ? '-' : ''}
                            {formatDualAmount(
                              record.amount,
                              record.currency || currency,
                              preferredCurrency,
                              convertedMap[record.id]?.converted
                            )}
                          </Text>
                        </div>
                      </div>
                    </List.Item>
                  )}
                />
              ) : (
                <Table
                  columns={columns}
                  dataSource={transactions}
                  pagination={false}
                  size="small"
                  rowKey="id"
                  scroll={{ x: 560 }}
                />
              )
            ) : (
              <div style={{ textAlign: 'center', padding: 24 }}>
                <Text type="secondary">No transactions yet</Text>
                <br />
                <Button type="primary" style={{ marginTop: 12 }} onClick={() => router.push(CREATE_TRANSACTION_PATH)}>
                  Add your first transaction
                </Button>
              </div>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <CategoryPieChart data={categoryData} loading={loading} title="Expense by Category" currency={currency} />
        </Col>
      </Row>
    </div>
  );
}
