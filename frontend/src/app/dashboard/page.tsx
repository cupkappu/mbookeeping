'use client';

import { Card, Row, Col, Statistic, Typography, Table, Tag, Button, Skeleton } from 'antd';
import {
  ArrowUpOutlined,
  ArrowDownOutlined,
  DollarOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import dayjs from 'dayjs';
import { transactionApi, reportApi } from '@/lib/api';
import { useAuthStore } from '@/stores/auth';
import { CategoryPieChart } from '@/components/charts/CategoryPieChart';

const { Title, Text } = Typography;

interface Transaction {
  id: string;
  type: string;
  description: string;
  amount: number;
  currency: string;
  created_at: string;
  category?: {
    name: string;
  };
}

interface CategorySummary {
  category: string;
  amount: number;
  type: string;
}

export default function DashboardPage() {
  const router = useRouter();
  const { isAuthenticated } = useAuthStore();
  const [loading, setLoading] = useState(true);
  const [balance, setBalance] = useState({ total: 0, income: 0, expense: 0, pending: 0 });
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [categoryData, setCategoryData] = useState<CategorySummary[]>([]);
  const [currency, setCurrency] = useState('HKD');

  useEffect(() => {
    if (!isAuthenticated) return;

    const fetchData = async () => {
      try {
        setLoading(true);
        // Fetch balance stats
        const balanceData = await transactionApi.getBalance();
        setBalance({
          total: balanceData.total || 0,
          income: balanceData.income || 0,
          expense: balanceData.expense || 0,
          pending: balanceData.pending || 0,
        });

        // Fetch recent transactions
        const txData = await transactionApi.list({ page: 1, page_size: 5 });
        const txList = txData.transactions || [];
        setTransactions(txList);

        // Set currency from first transaction or default to HKD
        if (txList.length > 0 && txList[0].currency) {
          setCurrency(txList[0].currency);
        }

        // Fetch category summary for pie chart
        try {
          const categoryResponse = await reportApi.getByCategory('month', 'EXPENSE');
          const categories = categoryResponse.by_category || [];
          setCategoryData(categories);
        } catch (catError) {
          console.error('Failed to fetch category data:', catError);
          // Use transactions to build category data as fallback
          const categoryMap = new Map<string, number>();
          txList.forEach((tx: Transaction) => {
            if (tx.type === 'EXPENSE') {
              const catName = tx.category?.name || 'Other';
              categoryMap.set(catName, (categoryMap.get(catName) || 0) + tx.amount);
            }
          });
          const fallbackData: CategorySummary[] = Array.from(categoryMap.entries()).map(([category, amount]) => ({
            category,
            amount,
            type: 'EXPENSE',
          }));
          setCategoryData(fallbackData);
        }
      } catch (error) {
        console.error('Failed to fetch dashboard data:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [isAuthenticated]);

  const columns = [
    {
      title: 'Date',
      dataIndex: 'created_at',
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
      dataIndex: ['category', 'name'],
      key: 'category',
      render: (name: string) => name ? <Tag>{name}</Tag> : '-',
    },
    {
      title: 'Amount',
      dataIndex: 'amount',
      key: 'amount',
      render: (amount: number, record: Transaction) => (
        <Text type={record.type === 'INCOME' ? 'success' : record.type === 'EXPENSE' ? 'danger' : undefined}>
          {record.type === 'INCOME' ? '+' : record.type === 'EXPENSE' ? '-' : ''}{amount} {record.currency || currency}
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
            {loading ? (
              <Skeleton active paragraph={false} />
            ) : (
              <>
                <Statistic
                  title="Total Balance"
                  value={balance.total}
                  precision={2}
                  prefix={<DollarOutlined />}
                  suffix={currency}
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
                  value={balance.income}
                  precision={2}
                  prefix={<ArrowUpOutlined style={{ color: '#52c41a' }} />}
                  suffix={currency}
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
                  value={balance.expense}
                  precision={2}
                  prefix={<ArrowDownOutlined style={{ color: '#cf1322' }} />}
                  suffix={currency}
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
                  value={balance.pending}
                  precision={2}
                  prefix={<DollarOutlined />}
                  suffix={currency}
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
              <Table columns={columns} dataSource={transactions} pagination={false} size="small" rowKey="id" />
            ) : (
              <div style={{ textAlign: 'center', padding: 24 }}>
                <Text type="secondary">No transactions yet</Text>
                <br />
                <Button type="primary" style={{ marginTop: 12 }} onClick={() => router.push('/dashboard/transactions/new')}>
                  Add your first transaction
                </Button>
              </div>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <CategoryPieChart data={categoryData} loading={loading} title="Expense by Category" />
        </Col>
      </Row>
    </div>
  );
}
