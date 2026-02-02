'use client';

import React from 'react';
import { Pie } from '@ant-design/charts';
import { Card, Empty } from 'antd';
import type { PieConfig } from '@ant-design/charts';

interface CategoryData {
  category: string;
  amount: number;
  type: string;
}

interface CategoryPieChartProps {
  data: CategoryData[];
  loading: boolean;
  title?: string;
}

export const CategoryPieChart: React.FC<CategoryPieChartProps> = ({
  data,
  loading,
  title = 'Expense by Category',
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

  if (!data || data.length === 0) {
    return (
      <Card title={title}>
        <Empty description="No category data available" />
      </Card>
    );
  }

  const config: PieConfig = {
    data: data.filter(d => d.type === 'EXPENSE'),
    angleField: 'amount',
    colorField: 'category',
    radius: 0.8,
    innerRadius: 0.6,
    label: {
      type: 'outer',
      content: '{name}: {percentage}',
    },
    legend: {
      position: 'bottom',
    },
    statistic: {
      title: {
        content: 'Total',
        style: {
          fontSize: 14,
        },
      },
      content: {
        content: (dataItems: CategoryData[]) => {
          const total = dataItems.reduce((sum, item) => sum + item.amount, 0);
          return `HKD ${total.toLocaleString()}`;
        },
        style: {
          fontSize: 16,
          fontWeight: 'bold',
        },
      },
    },
    tooltip: {
      formatter: (datum: { category: string; amount: number }) => ({
        name: datum.category,
        value: `HKD ${datum.amount.toLocaleString()}`,
      }),
    },
    style: {
      height: 300,
    },
  };

  return (
    <Card title={title}>
      <Pie {...config} />
    </Card>
  );
};

export default CategoryPieChart;
