'use client';

import { Card, Row, Col, Statistic, Typography, Table, Tag, Progress, Space, Button } from 'antd';
import {
  ArrowUpOutlined,
  ArrowDownOutlined,
  DollarOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import dayjs from 'dayjs';

const { Title, Text } = Typography;

// Mock data for demonstration
const recentTransactions = [
  { key: '1', type: 'EXPENSE', category: '餐饮', amount: 50, currency: 'HKD', date: '2024-01-30', description: '午餐' },
  { key: '2', type: 'INCOME', category: '工资', amount: 15000, currency: 'HKD', date: '2024-01-28', description: '月薪' },
  { key: '3', type: 'EXPENSE', category: '交通', amount: 30, currency: 'HKD', date: '2024-01-27', description: '地铁' },
  { key: '4', type: 'EXPENSE', category: '购物', amount: 200, currency: 'HKD', date: '2024-01-25', description: '超市' },
  { key: '5', type: 'AA_SPLIT', category: '娱乐', amount: 100, currency: 'HKD', date: '2024-01-24', description: '电影票' },
];

const categoryBreakdown = [
  { category: '餐饮', amount: 1200, percentage: 35, color: '#ff6b6b' },
  { category: '交通', amount: 450, percentage: 13, color: '#4ecdc4' },
  { category: '购物', amount: 800, percentage: 23, color: '#45b7d1' },
  { category: '娱乐', amount: 400, percentage: 12, color: '#96ceb4' },
  { category: '其他', amount: 550, percentage: 17, color: '#dda0dd' },
];

export default function DashboardPage() {
  const router = useRouter();

  const columns = [
    {
      title: 'Date',
      dataIndex: 'date',
      key: 'date',
      render: (date: string) => dayjs(date).format('MMM D'),
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: 'Category',
      dataIndex: 'category',
      key: 'category',
      render: (category: string) => <Tag>{category}</Tag>,
    },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number, record: { type: string }) => (
        <Text type={record.type === 'INCOME' ? 'success' : record.type === 'EXPENSE' ? 'danger' : undefined}>
          {record.type === 'INCOME' ? '+' : record.type === 'EXPENSE' ? '-' : ''}{amount} HKD
        </Text>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <Title level={3} style={{ margin: 0 }}>Dashboard</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => router.push('/dashboard/transactions/new')}>
          Add Transaction
        </Button>
      </div>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Balance"
              value={28420}
              precision={2}
              prefix={<DollarOutlined />}
              suffix="HKD"
            />
            <Text type="secondary" style={{ fontSize: 12 }}>
              <ArrowUpOutlined style={{ color: '#52c41a' }} /> 12.5% from last month
            </Text>
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Monthly Income"
              value={15000}
              precision={2}
              prefix={<ArrowUpOutlined style={{ color: '#52c41a' }} />}
              suffix="HKD"
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Monthly Expense"
              value={3400}
              precision={2}
              prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
              suffix="HKD"
              valueStyle={{ color: '#cf1322' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Pending Debts"
              value={450}
              precision={2}
              prefix={<DollarOutlined />}
              suffix="HKD"
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={14}>
          <Card title="Recent Transactions" extra={<Button type="link" onClick={() => router.push('/dashboard/transactions')}>View All</Button>}>
            <Table columns={columns} dataSource={recentTransactions} pagination={false} size="small" />
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <Card title="Expense by Category">
            <Space direction="vertical" style={{ width: '100%' }} size="middle">
              {categoryBreakdown.map((item) => (
                <div key={item.category}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                    <Text>{item.category}</Text>
                    <Text strong>{item.amount} HKD</Text>
                  </div>
                  <Progress percent={item.percentage} showInfo={false} strokeColor={item.color} size="small" />
                </div>
              ))}
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  );
}
