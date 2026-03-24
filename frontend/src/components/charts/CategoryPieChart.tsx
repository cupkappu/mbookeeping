'use client';

import React from 'react';
import { Card, Empty, Progress, Space, Typography } from 'antd';
import { formatMoney, normalizeCurrency, toDecimalNumber } from '@/lib/currency';

const { Text } = Typography;

interface CategoryData {
  category: string;
  amount: number;
  type: string;
}

interface CategoryPieChartProps {
  data: CategoryData[];
  loading: boolean;
  title?: string;
  currency?: string;
}

export const CategoryPieChart: React.FC<CategoryPieChartProps> = ({
  data,
  loading,
  title = 'Expense by Category',
  currency = 'HKD',
}) => {
  if (loading) {
    return (
      <Card title={title}>
        <div style={{ height: 200, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
          Loading...
        </div>
      </Card>
    );
  }

  const expenseData = (data || [])
    .filter((item) => item.type === 'EXPENSE')
    .map((item) => ({
      ...item,
      amount: toDecimalNumber(item.amount),
    }));
  if (expenseData.length === 0) {
    return (
      <Card title={title}>
        <Empty description="No category data available" />
      </Card>
    );
  }

  const total = expenseData.reduce((sum, item) => sum + item.amount, 0);
  const displayCurrency = normalizeCurrency(currency);

  return (
    <Card title={title}>
      <Space direction="vertical" style={{ width: '100%' }} size="middle">
        <Text strong>{`Total: ${formatMoney(total, displayCurrency)}`}</Text>
        {expenseData.map((item) => {
          const percent = total > 0 ? (item.amount / total) * 100 : 0;
          return (
            <div key={item.category}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                <Text>{item.category}</Text>
                <Text>{formatMoney(item.amount, displayCurrency)}</Text>
              </div>
              <Progress percent={Number(percent.toFixed(1))} showInfo={false} />
            </div>
          );
        })}
      </Space>
    </Card>
  );
};

export default CategoryPieChart;
