'use client';

import { Card, Table, Button, Tag, Space, Modal, Form, Input, Select, InputNumber, DatePicker, Typography, message } from 'antd';
import { PlusOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons';
import { useState, useEffect, useCallback } from 'react';
import dayjs from 'dayjs';
import { transactionApi, categoryApi } from '@/lib/api';
import type { Transaction, Category } from '@/types';

const { Title } = Typography;
const { Option } = Select;

interface TransactionItem {
  key: string;
  id: string;
  type: string;
  category: string;
  category_id?: string;
  amount: number;
  currency: string;
  date: string;
  description: string;
  status: string;
}

export default function TransactionsPage() {
  const [transactions, setTransactions] = useState<TransactionItem[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [submitLoading, setSubmitLoading] = useState(false);
  const [currency, setCurrency] = useState('HKD');
  const [form] = Form.useForm();

  // Fetch transactions and categories on mount
  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const txResponse = await transactionApi.list({ page: 1, page_size: 100 });
        const txList = txResponse.transactions || txResponse.data || [];
        setTransactions(txList.map((tx: Transaction) => ({
          key: tx.id,
          id: tx.id,
          type: tx.type,
          category: '',
          category_id: tx.category_id,
          amount: tx.amount,
          currency: tx.currency,
          date: tx.created_at.split('T')[0],
          description: tx.description,
          status: tx.status,
        })));
        // Set currency from first transaction
        if (txList.length > 0 && txList[0].currency) {
          setCurrency(txList[0].currency);
        }
      } catch (error) {
        console.error('Failed to fetch transactions:', error);
        message.error('Failed to load transactions');
      } finally {
        setLoading(false);
      }
    };

    const fetchCategories = async () => {
      try {
        const response = await categoryApi.list();
        const catList = response.categories || response.data || [];
        setCategories(catList);
      } catch (error) {
        console.error('Failed to fetch categories:', error);
      }
    };

    fetchData();
    fetchCategories();
  }, []);

  const handleDelete = async (id: string) => {
    try {
      await transactionApi.delete(id);
      setTransactions(transactions.filter(t => t.key !== id));
      message.success('Transaction deleted');
    } catch (error) {
      console.error('Failed to delete transaction:', error);
      message.error('Failed to delete transaction');
    }
  };

  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      setSubmitLoading(true);
      const category = categories.find(c => c.id === values.category);
      const txData = {
        type: values.type as import('@/types').TransactionType,
        description: values.description as string,
        amount: values.amount as number,
        category_id: values.category as string,
        currency: currency,
      };
      
      const response = await transactionApi.create(txData);
      const newTx: TransactionItem = {
        key: response.id || `tx-${Date.now()}`,
        id: response.id || `tx-${Date.now()}`,
        type: values.type as string,
        category: category?.name || '',
        category_id: values.category as string,
        amount: values.amount as number,
        currency: currency,
        date: (values.date as dayjs.Dayjs).format('YYYY-MM-DD'),
        description: values.description as string,
        status: 'COMPLETED',
      };
      
      setTransactions([newTx, ...transactions]);
      setModalOpen(false);
      form.resetFields();
      message.success('Transaction created');
    } catch (error) {
      console.error('Failed to create transaction:', error);
      message.error('Failed to create transaction');
    } finally {
      setSubmitLoading(false);
    }
  };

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
      render: (category: string) => category ? <Tag>{category}</Tag> : '-',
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
      render: (_: unknown, record: TransactionItem) => (
        <Space>
          <Button type="text" icon={<EditOutlined />} size="small" />
          <Button type="text" danger icon={<DeleteOutlined />} size="small" onClick={() => handleDelete(record.id)} />
        </Space>
      ),
    },
  ];

  const categoryOptions = categories.map(cat => ({
    value: cat.id,
    label: cat.name,
  }));

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <Title level={3} style={{ margin: 0 }}>Transactions</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setModalOpen(true)}>
          Add Transaction
        </Button>
      </div>

      <Card>
        <Table
          columns={columns}
          dataSource={transactions}
          loading={loading}
          pagination={{ pageSize: 10 }}
          rowKey="id"
          locale={{ emptyText: 'No transactions yet' }}
        />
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
            <Select placeholder="Select category" options={categoryOptions} />
          </Form.Item>

          <Form.Item name="amount" label="Amount" rules={[{ required: true }]}>
            <InputNumber min={0} precision={2} style={{ width: '100%' }} prefix={currency} />
          </Form.Item>

          <Form.Item name="date" label="Date" rules={[{ required: true }]}>
            <DatePicker style={{ width: '100%' }} defaultValue={dayjs()} />
          </Form.Item>

          <Form.Item name="description" label="Description">
            <Input.TextArea rows={2} />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Button onClick={() => setModalOpen(false)} style={{ marginRight: 8 }}>Cancel</Button>
            <Button type="primary" htmlType="submit" loading={submitLoading}>Submit</Button>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

import type { ColumnsType } from 'antd/es/table';
