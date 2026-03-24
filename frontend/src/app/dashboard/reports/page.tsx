'use client';

import { Alert, Button, Card, Col, Row, Segmented, Select, Skeleton, Space, Statistic, Table, Tabs, Tag, Typography } from 'antd';
import { ArrowDownOutlined, ArrowUpOutlined, DollarOutlined } from '@ant-design/icons';
import { useEffect, useMemo, useState } from 'react';
import { useRouter } from 'next/navigation';
import dayjs from 'dayjs';
import { reportApi } from '@/lib/api';
import type { AAReport, ByCategoryReport, DebtInfo, SummaryReport, TrendComparison } from '@/types';
import { useAuthStore } from '@/stores/auth';
import { useCurrencyConversion } from '@/hooks/useCurrencyConversion';
import { formatDualAmount, normalizeCurrency } from '@/lib/currency';

const { Title, Text } = Typography;

interface CategoryItem {
  key: string;
  category: string;
  amount: number;
  percentage: number;
}

interface TrendItem {
  key: string;
  period: string;
  income: number;
  expense: number;
  balance: number;
  change: number;
}

interface DebtRow extends DebtInfo {
  key: string;
}

export default function ReportsPage() {
  const router = useRouter();
  const { user } = useAuthStore();
  const preferredCurrency = normalizeCurrency(user?.preferred_currency);
  const monthOptions = useMemo(
    () =>
      Array.from({ length: 6 }, (_, index) => {
        const current = dayjs().subtract(index, 'month');
        return {
          value: current.format('YYYY-MM'),
          label: current.format('MMMM YYYY'),
        };
      }),
    []
  );

  const [period, setPeriod] = useState(monthOptions[0]?.value || dayjs().format('YYYY-MM'));
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [summaryData, setSummaryData] = useState<SummaryReport | null>(null);
  const [aaData, setAaData] = useState<AAReport | null>(null);
  const [categoryData, setCategoryData] = useState<CategoryItem[]>([]);
  const [trendData, setTrendData] = useState<TrendItem[]>([]);
  const [categoryType, setCategoryType] = useState<'EXPENSE' | 'INCOME'>('EXPENSE');

  useEffect(() => {
    let cancelled = false;

    const fetchReports = async () => {
      try {
        setLoading(true);
        setError(null);

        const trendStartPeriod = dayjs(`${period}-01`).subtract(5, 'month').format('YYYY-MM');
        const [summaryResult, aaResult, categoryResult, trendResult] = await Promise.allSettled([
          reportApi.getSummary(period),
          reportApi.getAA(period),
          reportApi.getByCategory(period, categoryType),
          reportApi.getTrend(trendStartPeriod, 6),
        ]);

        if (cancelled) {
          return;
        }

        const nextSummary = summaryResult.status === 'fulfilled' ? summaryResult.value : null;
        const nextAA = aaResult.status === 'fulfilled' ? aaResult.value : null;
        const nextCategory = categoryResult.status === 'fulfilled' ? categoryResult.value : null;
        const nextTrend = trendResult.status === 'fulfilled' ? trendResult.value : null;

        setSummaryData(nextSummary);
        setAaData(nextAA);

        const categoriesSource: ByCategoryReport | null = nextCategory;
        const totalCategoryAmount = categoriesSource?.total_amount || 0;
        const summaryFallbackTotal = categoryType === 'EXPENSE' ? nextSummary?.expense || 0 : nextSummary?.income || 0;
        const summaryFallbackCategories = nextSummary?.by_category || [];
        const effectiveTotal = totalCategoryAmount || summaryFallbackTotal || 1;
        const rawCategories =
          categoriesSource?.categories.length
            ? categoriesSource.categories
            : summaryFallbackCategories.filter((item) => item.type === categoryType);

        setCategoryData(
          rawCategories.map((item, index) => ({
            key: String(index + 1),
            category: item.category || 'Other',
            amount: item.amount,
            percentage: (item.amount / effectiveTotal) * 100,
          }))
        );

        setTrendData(
          (nextTrend?.comparisons || []).map((item: TrendComparison, index) => ({
            key: `${item.period}-${index + 1}`,
            period: item.period,
            income: item.income,
            expense: item.expense,
            balance: item.balance,
            change: item.balance_change,
          }))
        );

        if (
          summaryResult.status === 'rejected' ||
          aaResult.status === 'rejected' ||
          categoryResult.status === 'rejected' ||
          trendResult.status === 'rejected'
        ) {
          setError('Some report sections could not be loaded completely.');
        }
      } catch (fetchError) {
        console.error('Failed to load reports:', fetchError);
        if (!cancelled) {
          setError('Failed to load reports. Please try again.');
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };

    void fetchReports();

    return () => {
      cancelled = true;
    };
  }, [categoryType, period]);

  const pendingItems = useMemo<DebtRow[]>(
    () =>
      [...(aaData?.pending_debts || []), ...(aaData?.pending_payments || [])].map((debt, index) => ({
        ...debt,
        key: `${debt.id || 'debt'}-${index + 1}`,
      })),
    [aaData]
  );

  const summaryCurrency = normalizeCurrency(summaryData?.currency || pendingItems[0]?.currency || preferredCurrency);
  const conversionItems = useMemo(() => {
    const items: { id: string; amount: number; currency: string }[] = [];

    if (summaryData) {
      items.push(
        { id: 'summary_income', amount: summaryData.income, currency: summaryData.currency || 'HKD' },
        { id: 'summary_expense', amount: summaryData.expense, currency: summaryData.currency || 'HKD' },
        { id: 'summary_balance', amount: summaryData.balance, currency: summaryData.currency || 'HKD' }
      );
    }

    if (aaData) {
      items.push(
        { id: 'aa_income', amount: aaData.aa_summary.total_aa_income, currency: summaryCurrency },
        { id: 'aa_expense', amount: aaData.aa_summary.total_aa_expense, currency: summaryCurrency },
        { id: 'aa_balance', amount: aaData.aa_summary.net_balance, currency: summaryCurrency }
      );
    }

    categoryData.forEach((item) => {
      items.push({ id: `category_${item.key}`, amount: item.amount, currency: summaryCurrency });
    });

    trendData.forEach((item) => {
      items.push(
        { id: `trend_income_${item.key}`, amount: item.income, currency: summaryCurrency },
        { id: `trend_expense_${item.key}`, amount: item.expense, currency: summaryCurrency },
        { id: `trend_balance_${item.key}`, amount: item.balance, currency: summaryCurrency },
        { id: `trend_change_${item.key}`, amount: item.change, currency: summaryCurrency }
      );
    });

    pendingItems.forEach((item) => {
      items.push({ id: `debt_${item.key}`, amount: item.amount, currency: item.currency || summaryCurrency });
    });

    return items;
  }, [aaData, categoryData, pendingItems, summaryCurrency, summaryData, trendData]);

  const { convertedMap, error: conversionError, lastUpdated, refresh } = useCurrencyConversion(conversionItems, preferredCurrency);

  const categoryColumns = [
    { title: 'Category', dataIndex: 'category', key: 'category' },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number, record: CategoryItem) =>
        formatDualAmount(amount, summaryCurrency, preferredCurrency, convertedMap[`category_${record.key}`]?.converted),
    },
    {
      title: 'Percentage',
      dataIndex: 'percentage',
      key: 'percentage',
      render: (value: number) => `${value.toFixed(1)}%`,
    },
  ];

  const debtColumns = [
    {
      title: 'Type',
      key: 'type',
      render: (_: unknown, record: DebtRow) =>
        record.type === 'RECEIVABLE' ? <Tag color="green">Owed to You</Tag> : <Tag color="red">You Owe</Tag>,
    },
    { title: 'From', dataIndex: 'from_user', key: 'from_user' },
    { title: 'To', dataIndex: 'to_user', key: 'to_user' },
    {
      title: 'Amount',
      key: 'amount',
      render: (_: unknown, record: DebtRow) =>
        formatDualAmount(record.amount, record.currency, preferredCurrency, convertedMap[`debt_${record.key}`]?.converted),
    },
    { title: 'Category', dataIndex: 'category', key: 'category' },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => <Tag color={status === 'PAID' ? 'green' : 'orange'}>{status}</Tag>,
    },
    {
      title: 'Date',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (value: string) => (value ? dayjs(value).format('YYYY-MM-DD') : '-'),
    },
  ];

  const trendColumns = [
    {
      title: 'Period',
      dataIndex: 'period',
      key: 'period',
      render: (value: string) => dayjs(`${value}-01`).format('MMM YYYY'),
    },
    {
      title: 'Income',
      dataIndex: 'income',
      key: 'income',
      render: (value: number, record: TrendItem) =>
        formatDualAmount(value, summaryCurrency, preferredCurrency, convertedMap[`trend_income_${record.key}`]?.converted),
    },
    {
      title: 'Expense',
      dataIndex: 'expense',
      key: 'expense',
      render: (value: number, record: TrendItem) =>
        formatDualAmount(value, summaryCurrency, preferredCurrency, convertedMap[`trend_expense_${record.key}`]?.converted),
    },
    {
      title: 'Balance',
      dataIndex: 'balance',
      key: 'balance',
      render: (value: number, record: TrendItem) =>
        formatDualAmount(value, summaryCurrency, preferredCurrency, convertedMap[`trend_balance_${record.key}`]?.converted),
    },
    {
      title: 'Balance Change',
      dataIndex: 'change',
      key: 'change',
      render: (value: number, record: TrendItem) => (
        <Text type={value >= 0 ? 'success' : 'danger'}>
          {value >= 0 ? <ArrowUpOutlined /> : <ArrowDownOutlined />}{' '}
          {formatDualAmount(value, summaryCurrency, preferredCurrency, convertedMap[`trend_change_${record.key}`]?.converted)}
        </Text>
      ),
    },
  ];

  const tabItems = [
    {
      key: 'summary',
      label: 'Summary',
      children: (
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={8}>
            <Card>
              {summaryData ? (
                <Statistic
                  title="Monthly Income"
                  value={formatDualAmount(summaryData.income, summaryData.currency || 'HKD', preferredCurrency, convertedMap.summary_income?.converted)}
                  prefix={<ArrowUpOutlined style={{ color: '#3f8600' }} />}
                  valueStyle={{ color: '#3f8600' }}
                />
              ) : (
                <Skeleton active paragraph={{ rows: 2 }} />
              )}
            </Card>
          </Col>
          <Col xs={24} sm={8}>
            <Card>
              {summaryData ? (
                <Statistic
                  title="Monthly Expense"
                  value={formatDualAmount(summaryData.expense, summaryData.currency || 'HKD', preferredCurrency, convertedMap.summary_expense?.converted)}
                  prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
                  valueStyle={{ color: '#cf1322' }}
                />
              ) : (
                <Skeleton active paragraph={{ rows: 2 }} />
              )}
            </Card>
          </Col>
          <Col xs={24} sm={8}>
            <Card>
              {summaryData ? (
                <Statistic
                  title="Balance"
                  value={formatDualAmount(summaryData.balance, summaryData.currency || 'HKD', preferredCurrency, convertedMap.summary_balance?.converted)}
                  prefix={<DollarOutlined />}
                />
              ) : (
                <Skeleton active paragraph={{ rows: 2 }} />
              )}
            </Card>
          </Col>
          <Col xs={24}>
            <Card
              title={categoryType === 'EXPENSE' ? 'Expense by Category' : 'Income by Category'}
              extra={(
                <Segmented
                  value={categoryType}
                  onChange={(value) => setCategoryType(value as 'EXPENSE' | 'INCOME')}
                  options={[
                    { label: 'Expense', value: 'EXPENSE' },
                    { label: 'Income', value: 'INCOME' },
                  ]}
                />
              )}
            >
              {categoryData.length > 0 ? (
                <Table columns={categoryColumns} dataSource={categoryData} pagination={false} size="small" />
              ) : (
                <Text type="secondary">No {categoryType === 'EXPENSE' ? 'expense' : 'income'} data for this period.</Text>
              )}
            </Card>
          </Col>
        </Row>
      ),
    },
    {
      key: 'aa',
      label: 'AA Debts',
      children: (
        <Card title="AA Split Debts">
          {aaData ? (
            <>
              <Row gutter={16} style={{ marginBottom: 16 }}>
                <Col span={8}>
                  <Statistic
                    title="Total Receivable"
                    value={formatDualAmount(aaData.aa_summary.total_aa_income, summaryCurrency, preferredCurrency, convertedMap.aa_income?.converted)}
                    valueStyle={{ color: '#3f8600' }}
                  />
                </Col>
                <Col span={8}>
                  <Statistic
                    title="Total Payable"
                    value={formatDualAmount(aaData.aa_summary.total_aa_expense, summaryCurrency, preferredCurrency, convertedMap.aa_expense?.converted)}
                    valueStyle={{ color: '#cf1322' }}
                  />
                </Col>
                <Col span={8}>
                  <Statistic
                    title="Net Balance"
                    value={formatDualAmount(aaData.aa_summary.net_balance, summaryCurrency, preferredCurrency, convertedMap.aa_balance?.converted)}
                  />
                </Col>
              </Row>
              {pendingItems.length > 0 ? (
                <Table columns={debtColumns} dataSource={pendingItems} pagination={false} />
              ) : (
                <Text type="secondary">No pending debts or payments.</Text>
              )}
            </>
          ) : (
            <Skeleton active paragraph={{ rows: 6 }} />
          )}
        </Card>
      ),
    },
    {
      key: 'trend',
      label: 'Trend',
      children: (
        <Card title="Income vs Expense Trend">
          {trendData.length > 0 ? (
            <Table columns={trendColumns} dataSource={trendData} pagination={false} size="small" />
          ) : (
            <Text type="secondary">No trend data available.</Text>
          )}
        </Card>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24, gap: 12 }}>
        <Title level={3} style={{ margin: 0 }}>Reports</Title>
        <Space wrap>
          <Select value={period} options={monthOptions} onChange={setPeriod} style={{ minWidth: 180 }} />
          <Button onClick={refresh}>Refresh Rates</Button>
        </Space>
      </div>

      {error ? (
        <Alert
          type="warning"
          showIcon
          message={error}
          style={{ marginBottom: 16 }}
          closable
          onClose={() => setError(null)}
        />
      ) : null}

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
        message="This page shows operating-basis reporting from completed transactions."
        description={(
          <Space direction="vertical" size={4}>
            <Text>Summary, by-category, and trend here reflect completed transaction activity by business category.</Text>
            <Text>Accounting-basis views live in Journal and Trial Balance, where posted journal entries, transfers, and manual adjustments can differ from operating totals.</Text>
          </Space>
        )}
        action={(
          <Space wrap>
            <Button size="small" onClick={() => router.push('/dashboard/journal')}>
              Open Journal
            </Button>
            <Button size="small" onClick={() => router.push('/dashboard/trial-balance')}>
              Open Trial Balance
            </Button>
          </Space>
        )}
        style={{ marginBottom: 16 }}
      />

      {loading ? <Skeleton active paragraph={{ rows: 8 }} /> : <Tabs items={tabItems} />}
    </div>
  );
}
