'use client';

import { Card } from 'antd';
import { CategoryTree } from './components/CategoryTree';

export default function CategoriesPage() {
  return (
    <Card style={{ height: '100%' }}>
      <CategoryTree />
    </Card>
  );
}
