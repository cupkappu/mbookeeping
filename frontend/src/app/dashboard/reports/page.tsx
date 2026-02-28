'use client';

import { Card, Row, Col, Select, DatePicker, Statistic, Table, Typography, Tag, Space, Tabs, Skeleton, Alert } from 'antd';
import { ArrowUpOutlined, ArrowDownOutlined, DollarOutlined } from '@ant-design/icons';
import { useState, useEffect } from 'react';
import dayjs from 'dayjs';
import { reportApi } from '@/lib/api';
import type { SummaryReport, AAReport, CategorySummary, DebtInfo } from '@/types';

const { Title, Text } = Typography;
const { RangePicker } = DatePicker;

interface TrendItem {
  key: string;
  month: string;
  income: number;
  expense: number;
  balance: number;
  change: number;
}

interface CategoryItem {
  key: string;
  category: string;
  amount: number;
  type: string;
  percentage: number;
}

export default function ReportsPage() {
  const [period, setPeriod] = useState('2024-01');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  
  // Data states
  const [summaryData, setSummaryData] = useState<SummaryReport | null>(null);
  const [aaData, setAaData] = useState<AAReport | null>(null);
  const [categoryData, setCategoryData] = useState<CategoryItem[]>([]);
  const [trendData, setTrendData] = useState<TrendItem[]>([]);

  // Fetch summary report
  useEffect(() => {
    const fetchSummary = async () => {
      try {
        const data = await reportApi.getSummary(period);
        setSummaryData(data);
        
        // Transform category data with percentages
        if (data.by_category && data.by_category.length > 0) {
          const totalExpense = data.expense || 1; // Avoid division by zero
          const transformed = data.by_category
            .filter((cat: CategorySummary) => cat.type === 'EXPENSE')
            .map((cat: CategorySummary, index: number) => ({
              key: String(index + 1),
              category: cat.category,
              amount: cat.amount,
              type: cat.type,
              percentage: (cat.amount / totalExpense) * 100,
            }));
          setCategoryData(transformed);
        } else {
          setCategoryData([]);
        }
      } catch (err) {
        console.error('Failed to fetch summary:', err);
      }
    };
    
    fetchSummary();
  }, [period]);

  // Fetch AA report
  useEffect(() => {
    const fetchAA = async () => {
      try {
        const data = await reportApi.getAA(period);
        setAaData(data);
      } catch (err) {
        console.error('Failed to fetch AA report:', err);
      }
    };
    
    fetchAA();
  }, [period]);

  // Fetch trend data
  useEffect(() => {
    const fetchTrend = async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await reportApi.getTrend(period, 6);
        if (data && Array.isArray(data)) {
          const transformed = data.map((item: any, index: number) => ({
            key: String(index + 1),
            month: item.month || item.period || '',
            income: item.income || 0,
            expense: item.expense || 0,
            balance: item.balance || (item.income || 0) - (item.expense || 0),
            change: item.change || 0,
          }));
          setTrendData(transformed);
        }
      } catch (err) {
        console.error('Failed to fetch trend:', err);
        setError('Failed to load trend data. Please try again.');
      } finally {
        setLoading(false);
      }
    };
    
    fetchTrend();
  }, [period]);

  const categoryColumns = [
    { title: 'Category', dataIndex: 'category', key: 'category' },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number) => `${amount.toFixed(2)} HKD`,
    },
    {
      title: 'Percentage',
      dataIndex: 'percentage',
      key: 'percentage',
      render: (p: number) => `${p.toFixed(1)}%`,
    },
  ];

  const debtColumns = [
    { 
      title: 'Type', 
      key: 'type', 
      render: (_: unknown, record: DebtInfo) => (
        record.to_user === 'You' || record.to_user?.includes('You') 
          ? <Tag color="green">Owed to You</Tag> 
          : <Tag color="red">You Owe</Tag>
      )
    },
    { title: 'From', dataIndex: 'from_user', key: 'from' },
    { title: 'To', dataIndex: 'to_user', key: 'to' },
    { 
      title: 'Amount', 
      key: 'amount', 
      render: (_: unknown, record: DebtInfo) => `${record.amount.toFixed(2)} ${record.currency}` 
    },
    { title: 'Category', dataIndex: 'category', key: 'category' },
    { 
      title: 'Status', 
      dataIndex: 'status', 
      key: 'status', 
      render: (s: string) => <Tag color={s === 'PAID' ? 'green' : 'orange'}>{s}</Tag> 
    },
    { 
      title: 'Date', 
      dataIndex: 'created_at', 
      key: 'date',
      render: (date: string) => date ? dayjs(date).format('YYYY-MM-DD') : '-'
    },
  ];

  // Transform pending debts for display
  const pendingDebts = aaData?.pending_debts?.map((debt, index) => ({
    ...debt,
    key: String(index + 1),
  })) || [];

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
                  value={summaryData.income}
                  prefix={<ArrowUpOutlined style={{ color: '#3f8600' }} />}
                  valueStyle={{ color: '#3f8600' }}
                  precision={2}
                  suffix={summaryData.currency || 'HKD'}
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
                  value={summaryData.expense}
                  prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
                  valueStyle={{ color: '#cf1322' }}
                  precision={2}
                  suffix={summaryData.currency || 'HKD'}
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
                  value={summaryData.balance}
                  prefix={<DollarOutlined />}
                  precision={2}
                  suffix={summaryData.currency || 'HKD'}
                />
              ) : (
                <Skeleton active paragraph={{ rows: 2 }} />
              )}
            </Card>
          </Col>
          <Col xs={24}>
            <Card title="Expense by Category">
              {categoryData.length > 0 ? (
                <Table 
                  columns={categoryColumns} 
                  dataSource={categoryData} 
                  pagination={false} 
                  size="small" 
                />
              ) : (
                <Text type="secondary">No expense data for this period</Text>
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
                    value={aaData.aa_summary?.total_aa_income || 0} 
                    prefix="HKD" 
                    valueStyle={{ color: '#3f8600' }}
                    precision={2}
                  />
                </Col>
                <Col span={8}>
                  <Statistic 
                    title="Total Payable" 
                    value={aaData.aa_summary?.total_aa_expense || 0} 
                    prefix="HKD" 
                    valueStyle={{ color: '#cf1322' }}
                    precision={2}
                  />
                </Col>
                <Col span={8}>
                  <Statistic 
                    title="Net Balance" 
                    value={aaData.aa_summary?.net_balance || 0} 
                    prefix="≈HKD" 
                    precision={2}
                  />
                </Col>
              </Row>
              {pendingDebts.length > 0 ? (
                <Table 
                  columns={debtColumns} 
                  dataSource={pendingDebts} 
                  pagination={false} 
                />
              ) : (
                <Text type="secondary">No pending debts</Text>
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
          {error && (
            <Alert 
              message={error} 
              type="error" 
              showIcon 
              style={{ marginBottom: 16 }}
              closable
              onClose={() => setError(null)}
            />
          )}
          {loading ? (
            <Skeleton active paragraph={{ rows: 6 }} />
          ) : trendData.length > 0 ? (
            <Table
              pagination={false}
              size="small"
              columns={[
                { title: 'Month', dataIndex: 'month', key: 'month' },
                { title: 'Income', dataIndex: 'income', key: 'income', render: (v: number) => `${v.toFixed(2)} HKD` },
                { title: 'Expense', dataIndex: 'expense', key: 'expense', render: (v: number) => `${v.toFixed(2)} HKD` },
                { title: 'Balance', dataIndex: 'balance', key: 'balance', render: (v: number) => `${v.toFixed(2)} HKD` },
                { 
                  title: 'Change', 
                  key: 'change', 
                  render: (_: unknown, r: TrendItem) => (
                    <Text type={r.change >= 0 ? 'success' : 'danger'}>
                      {r.change >= 0 ? <ArrowUpOutlined /> : <ArrowDownOutlined />} {Math.abs(r.change)}%
                    </Text>
                  )
                },
              ]}
              dataSource={trendData}
            />
          ) : (
            <Text type="secondary">No trend data available</Text>
          )}
        </Card>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <Title level={3} style={{ margin: 0 }}>Reports</Title>
        <Space>
          <Select value={period} onChange={setPeriod} style={{ width: 140 }}>
            <Select.Option value="2024-01">January 2024</Select.Option>
            <Select.Option value="2023-12">December 2023</Select.Option>
            <Select.Option value="2023-11">November 2023</Select.Option>
            <Select.Option value="2023-10">October 2023</Select.Option>
            <Select.Option value="2023-09">September 2023</Select.Option>
            <Select.Option value="2023-08">August 2023</Select.Option>
          </Select>
        </Space>
      </div>

      <Tabs items={tabItems} />
    </div>
  );
}
