'use client';

import { Card, Row, Col, Select, DatePicker, Statistic, Table, Typography, Tag, Space, Tabs } from 'antd';
import { ArrowUpOutlined, ArrowDownOutlined, DollarOutlined } from '@ant-design/icons';
import { useState } from 'react';
import dayjs from 'dayjs';

const { Title, Text } = Typography;
const { RangePicker } = DatePicker;

const summaryData = {
  income: 15000,
  expense: 3400,
  balance: 11600,
};

interface CategoryItem {
  key: string;
  category: string;
  amount: number;
  type: string;
  percentage: number;
}

interface DebtItem {
  key: string;
  from: string;
  to: string;
  amount: number;
  currency: string;
  category: string;
  status: string;
  date: string;
}

interface TrendItem {
  key: string;
  month: string;
  income: number;
  expense: number;
  balance: number;
  change: number;
}

const categoryData: CategoryItem[] = [
  { key: '1', category: '餐饮', amount: 1200, type: 'EXPENSE', percentage: 35.3 },
  { key: '2', category: '交通', amount: 450, type: 'EXPENSE', percentage: 13.2 },
  { key: '3', category: '购物', amount: 800, type: 'EXPENSE', percentage: 23.5 },
  { key: '4', category: '娱乐', amount: 400, type: 'EXPENSE', percentage: 11.8 },
  { key: '5', category: '其他', amount: 550, type: 'EXPENSE', percentage: 16.2 },
];

const aaDebts: DebtItem[] = [
  { key: '1', from: 'User B', to: 'You', amount: 200, currency: 'CNY', category: '住宿', status: 'PENDING', date: '2024-01-15' },
  { key: '2', from: 'You', to: 'User C', amount: 150, currency: 'HKD', category: '餐饮', status: 'PENDING', date: '2024-01-20' },
  { key: '3', from: 'User A', to: 'You', amount: 100, currency: 'HKD', category: '娱乐', status: 'PAID', date: '2024-01-10' },
];

export default function ReportsPage() {
  const [period, setPeriod] = useState('2024-01');

  const categoryColumns = [
    { title: 'Category', dataIndex: 'category', key: 'category' },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number) => `${amount} HKD`,
    },
    {
      title: 'Percentage',
      dataIndex: 'percentage',
      key: 'percentage',
      render: (p: number) => `${p.toFixed(1)}%`,
    },
  ];

  const debtColumns = [
    { title: 'Type', key: 'type', render: (_: unknown, record: { from: string }) => (
      record.from === 'You' ? <Tag color="red">You Owe</Tag> : <Tag color="green">Owed to You</Tag>
    )},
    { title: 'From', dataIndex: 'from', key: 'from' },
    { title: 'To', dataIndex: 'to', key: 'to' },
    { title: 'Amount', key: 'amount', render: (_: unknown, record: { amount: number; currency: string }) => `${record.amount} ${record.currency}` },
    { title: 'Category', dataIndex: 'category', key: 'category' },
    { title: 'Status', dataIndex: 'status', key: 'status', render: (s: string) => <Tag color={s === 'PAID' ? 'green' : 'orange'}>{s}</Tag> },
    { title: 'Date', dataIndex: 'date', key: 'date' },
  ];

  const tabItems = [
    {
      key: 'summary',
      label: 'Summary',
      children: (
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={8}>
            <Card>
              <Statistic
                title="Monthly Income"
                value={summaryData.income}
                prefix={<ArrowUpOutlined style={{ color: '#3f8600' }} />}
                valueStyle={{ color: '#3f8600' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={8}>
            <Card>
              <Statistic
                title="Monthly Expense"
                value={summaryData.expense}
                prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
                valueStyle={{ color: '#cf1322' }}
              />
            </Card>
          </Col>
          <Col xs={24} sm={8}>
            <Card>
              <Statistic
                title="Balance"
                value={summaryData.balance}
                prefix={<DollarOutlined />}
              />
            </Card>
          </Col>
          <Col xs={24}>
            <Card title="Expense by Category">
              <Table columns={categoryColumns} dataSource={categoryData} pagination={false} size="small" />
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
          <Row gutter={16} style={{ marginBottom: 16 }}>
            <Col span={8}>
              <Statistic title="Total Receivable" value={350} prefix="HKD" valueStyle={{ color: '#3f8600' }} />
            </Col>
            <Col span={8}>
              <Statistic title="Total Payable" value={200} prefix="CNY" valueStyle={{ color: '#cf1322' }} />
            </Col>
            <Col span={8}>
              <Statistic title="Net Balance" value={150} prefix="≈HKD" />
            </Col>
          </Row>
          <Table columns={debtColumns} dataSource={aaDebts} pagination={false} />
        </Card>
      ),
    },
    {
      key: 'trend',
      label: 'Trend',
      children: (
        <Card title="Income vs Expense Trend">
          <Table
            pagination={false}
            size="small"
            columns={[
              { title: 'Month', dataIndex: 'month', key: 'month' },
              { title: 'Income', dataIndex: 'income', key: 'income', render: (v: number) => `${v} HKD` },
              { title: 'Expense', dataIndex: 'expense', key: 'expense', render: (v: number) => `${v} HKD` },
              { title: 'Balance', dataIndex: 'balance', key: 'balance', render: (v: number) => `${v} HKD` },
              { title: 'Change', key: 'change', render: (_: unknown, r: TrendItem) => (
                <Text type={r.change >= 0 ? 'success' : 'danger'}>
                  {r.change >= 0 ? <ArrowUpOutlined /> : <ArrowDownOutlined />} {Math.abs(r.change)}%
                </Text>
              )},
            ]}
            dataSource={[
              { key: '1', month: '2024-01', income: 15000, expense: 3400, balance: 11600, change: 15 } as TrendItem,
              { key: '2', month: '2023-12', income: 12000, expense: 3800, balance: 8200, change: -5 } as TrendItem,
              { key: '3', month: '2023-11', income: 14000, expense: 2900, balance: 11100, change: 8 } as TrendItem,
            ]}
          />
        </Card>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <Title level={3} style={{ margin: 0 }}>Reports</Title>
        <Space>
          <Select value={period} onChange={setPeriod} style={{ width: 120 }}>
            <Select.Option value="2024-01">January 2024</Select.Option>
            <Select.Option value="2023-12">December 2023</Select.Option>
            <Select.Option value="2023-11">November 2023</Select.Option>
          </Select>
        </Space>
      </div>

      <Tabs items={tabItems} />
    </div>
  );
}
