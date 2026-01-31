'use client';

import { Card, Table, Button, Tag, Space, Modal, Form, Input, Select, InputNumber, DatePicker, Typography, message } from 'antd';
import { PlusOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons';
import { useState } from 'react';
import dayjs from 'dayjs';

const { Title } = Typography;
const { Option } = Select;

interface TransactionItem {
  key: string;
  id: string;
  type: string;
  category: string;
  amount: number;
  currency: string;
  date: string;
  description: string;
  status: string;
}

const mockTransactions: TransactionItem[] = [
  { key: '1', id: 'tx-001', type: 'EXPENSE', category: '餐饮', amount: 50, currency: 'HKD', date: '2024-01-30', description: '午餐', status: 'COMPLETED' },
  { key: '2', id: 'tx-002', type: 'INCOME', category: '工资', amount: 15000, currency: 'HKD', date: '2024-01-28', description: '月薪', status: 'COMPLETED' },
  { key: '3', id: 'tx-003', type: 'EXPENSE', category: '交通', amount: 30, currency: 'HKD', date: '2024-01-27', description: '地铁', status: 'COMPLETED' },
  { key: '4', id: 'tx-004', type: 'EXPENSE', category: '购物', amount: 200, currency: 'HKD', date: '2024-01-25', description: '超市', status: 'COMPLETED' },
  { key: '5', id: 'tx-005', type: 'AA_SPLIT', category: '娱乐', amount: 100, currency: 'HKD', date: '2024-01-24', description: '电影票', status: 'PENDING' },
];

const categories = [
  { value: 'food', label: '餐饮' },
  { value: 'transport', label: '交通' },
  { value: 'shopping', label: '购物' },
  { value: 'entertainment', label: '娱乐' },
  { value: 'salary', label: '工资' },
  { value: 'investment', label: '投资收益' },
];

import type { ColumnsType } from 'antd/es/table';

export default function TransactionsPage() {
  const [transactions, setTransactions] = useState(mockTransactions);
  const [modalOpen, setModalOpen] = useState(false);
  const [form] = Form.useForm();

  const columns: ColumnsType<TransactionItem> = [
    {
      title: 'Date',
      dataIndex: 'date',
      key: 'date',
      render: (date: string) => dayjs(date).format('MMM D, YYYY'),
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
      render: (amount: number, record: TransactionItem) => (
        <span style={{ color: record.type === 'INCOME' ? '#3f8600' : record.type === 'EXPENSE' ? '#cf1322' : 'inherit' }}>
          {record.type === 'INCOME' ? '+' : record.type === 'EXPENSE' ? '-' : ''}{amount} {record.currency}
        </span>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'COMPLETED' ? 'green' : status === 'PENDING' ? 'orange' : 'red'}>
          {status}
        </Tag>
      ),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: unknown, record: { key: string }) => (
        <Space>
          <Button type="text" icon={<EditOutlined />} size="small" />
          <Button type="text" danger icon={<DeleteOutlined />} size="small" onClick={() => handleDelete(record.key)} />
        </Space>
      ),
    },
  ];

  const handleDelete = (key: string) => {
    setTransactions(transactions.filter(t => t.key !== key));
    message.success('Transaction deleted');
  };

  const handleSubmit = async (values: Record<string, unknown>) => {
    const newTransaction = {
      key: `tx-${Date.now()}`,
      id: `tx-${Date.now()}`,
      type: values.type as string,
      category: values.category as string,
      amount: values.amount as number,
      currency: 'HKD',
      date: (values.date as dayjs.Dayjs).format('YYYY-MM-DD'),
      description: values.description as string,
      status: 'COMPLETED',
    };
    setTransactions([newTransaction, ...transactions]);
    setModalOpen(false);
    form.resetFields();
    message.success('Transaction created');
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <Title level={3} style={{ margin: 0 }}>Transactions</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setModalOpen(true)}>
          Add Transaction
        </Button>
      </div>

      <Card>
        <Table columns={columns} dataSource={transactions} pagination={{ pageSize: 10 }} />
      </Card>

      <Modal
        title="Add Transaction"
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        footer={null}
      >
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item name="type" label="Type" rules={[{ required: true }]}>
            <Select placeholder="Select type">
              <Option value="EXPENSE">Expense</Option>
              <Option value="INCOME">Income</Option>
              <Option value="AA_SPLIT">AA Split</Option>
              <Option value="TRANSFER">Transfer</Option>
            </Select>
          </Form.Item>

          <Form.Item name="category" label="Category" rules={[{ required: true }]}>
            <Select placeholder="Select category" options={categories} />
          </Form.Item>

          <Form.Item name="amount" label="Amount" rules={[{ required: true }]}>
            <InputNumber min={0} precision={2} style={{ width: '100%' }} prefix="HKD" />
          </Form.Item>

          <Form.Item name="date" label="Date" rules={[{ required: true }]}>
            <DatePicker style={{ width: '100%' }} defaultValue={dayjs()} />
          </Form.Item>

          <Form.Item name="description" label="Description">
            <Input.TextArea rows={2} />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Button onClick={() => setModalOpen(false)} style={{ marginRight: 8 }}>Cancel</Button>
            <Button type="primary" htmlType="submit">Submit</Button>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
