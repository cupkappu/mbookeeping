'use client';

import { Alert, Button, Card, Col, Form, Input, Modal, Row, Select, Space, Statistic, Table, Tag, Typography, message } from 'antd';
import { EditOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { getActionErrorMessage, journalApi, rateApi } from '@/lib/api';
import {
  buildCurrencyOptions,
  COMMON_CURRENCY_CODES,
  extractCurrenciesFromPairs,
  formatMoney,
  normalizeCurrency,
} from '@/lib/currency';
import { useAuthStore } from '@/stores/auth';
import type { Account, AccountStatus, AccountSummary, AccountType } from '@/types';

const { Title, Text } = Typography;

const ACCOUNT_TYPE_OPTIONS: { label: string; value: AccountType }[] = [
  { label: 'Asset', value: 'ASSET' },
  { label: 'Liability', value: 'LIABILITY' },
  { label: 'Equity', value: 'EQUITY' },
  { label: 'Income', value: 'INCOME' },
  { label: 'Expense', value: 'EXPENSE' },
];

const ACCOUNT_STATUS_OPTIONS: { label: string; value: AccountStatus }[] = [
  { label: 'Active', value: 'ACTIVE' },
  { label: 'Inactive', value: 'INACTIVE' },
  { label: 'Closed', value: 'CLOSED' },
];

interface AccountFormValues {
  code?: string;
  name: string;
  type?: AccountType;
  currency?: string;
  status?: AccountStatus;
}

function getStatusColor(status: AccountStatus): string {
  if (status === 'ACTIVE') {
    return 'green';
  }
  if (status === 'INACTIVE') {
    return 'orange';
  }
  return 'red';
}

export default function AccountsPage() {
  const { user } = useAuthStore();
  const [form] = Form.useForm<AccountFormValues>();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [summary, setSummary] = useState<AccountSummary | null>(null);
  const [supportedPairs, setSupportedPairs] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingAccount, setEditingAccount] = useState<Account | null>(null);
  const [error, setError] = useState<string | null>(null);
  const defaultCurrency = normalizeCurrency(user?.preferred_currency);

  const loadData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      await journalApi.ensureTenantReady(user);

      const [accountsResult, summaryResult, pairsResult] = await Promise.allSettled([
        journalApi.listAccounts(),
        journalApi.getAccountSummary(),
        rateApi.getSupportedPairs(),
      ]);

      if (accountsResult.status === 'fulfilled') {
        setAccounts(accountsResult.value.sort((left, right) => left.code.localeCompare(right.code)));
      } else {
        setAccounts([]);
      }

      if (summaryResult.status === 'fulfilled') {
        setSummary(summaryResult.value);
      } else {
        setSummary(null);
      }

      if (pairsResult.status === 'fulfilled') {
        setSupportedPairs(pairsResult.value);
      } else {
        setSupportedPairs([]);
      }

      if (accountsResult.status === 'rejected' || summaryResult.status === 'rejected') {
        setError('Accounting data loaded partially. Ensure journal_service is available.');
      }
    } catch (loadError) {
      console.error('Failed to load accounts:', loadError);
      setError(
        getActionErrorMessage(loadError, 'Failed to load accounts. Ensure journal_service is running and your session is valid.')
        || 'Failed to load accounts. Ensure journal_service is running and your session is valid.'
      );
    } finally {
      setLoading(false);
    }
  }, [user]);

  const currencyOptions = useMemo(
    () =>
      buildCurrencyOptions(
        [
          ...accounts.map((account) => account.currency),
          ...extractCurrenciesFromPairs(supportedPairs),
        ],
        [defaultCurrency, ...COMMON_CURRENCY_CODES]
      ),
    [accounts, defaultCurrency, supportedPairs]
  );

  useEffect(() => {
    if (!user?.tenant_id) {
      return;
    }
    void loadData();
  }, [loadData, user?.tenant_id]);

  const openCreateModal = () => {
    setEditingAccount(null);
    form.resetFields();
    form.setFieldsValue({
      type: 'ASSET',
      currency: defaultCurrency,
      status: 'ACTIVE',
    });
    setModalOpen(true);
  };

  const openEditModal = useCallback((account: Account) => {
    setEditingAccount(account);
    form.setFieldsValue({
      name: account.name,
      status: account.status,
    });
    setModalOpen(true);
  }, [form]);

  const closeModal = () => {
    setModalOpen(false);
    setEditingAccount(null);
    form.resetFields();
  };

  const handleSubmit = async (values: AccountFormValues) => {
    try {
      setSaving(true);
      await journalApi.ensureTenantReady(user);

      if (editingAccount) {
        await journalApi.updateAccount(editingAccount.id, {
          name: values.name.trim(),
          status: values.status || editingAccount.status,
        });
        message.success('Account updated');
      } else {
        await journalApi.createAccount({
          code: String(values.code || '').trim(),
          name: values.name.trim(),
          type: values.type || 'ASSET',
          currency: normalizeCurrency(values.currency),
        });
        message.success('Account created');
      }

      closeModal();
      await loadData();
    } catch (submitError) {
      console.error('Failed to save account:', submitError);
      const errorMessage = getActionErrorMessage(submitError, 'Failed to save account');
      if (errorMessage) {
        message.error(errorMessage);
      }
    } finally {
      setSaving(false);
    }
  };

  const columns = useMemo(
    () => [
      {
        title: 'Code',
        dataIndex: 'code',
        key: 'code',
      },
      {
        title: 'Name',
        dataIndex: 'name',
        key: 'name',
      },
      {
        title: 'Type',
        dataIndex: 'type',
        key: 'type',
        render: (value: AccountType) => <Tag>{value}</Tag>,
      },
      {
        title: 'Currency',
        dataIndex: 'currency',
        key: 'currency',
      },
      {
        title: 'Balance',
        dataIndex: 'balance',
        key: 'balance',
        render: (value: number, record: Account) => formatMoney(value, record.currency),
      },
      {
        title: 'Status',
        dataIndex: 'status',
        key: 'status',
        render: (value: AccountStatus) => <Tag color={getStatusColor(value)}>{value}</Tag>,
      },
      {
        title: 'Actions',
        key: 'actions',
        render: (_: unknown, record: Account) => (
          <Button type="text" icon={<EditOutlined />} onClick={() => openEditModal(record)}>
            Edit
          </Button>
        ),
      },
    ],
    [openEditModal]
  );

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <Title level={3} style={{ margin: 0 }}>
            Accounts
          </Title>
          <Text type="secondary">Review the chart of accounts used by synced transaction postings and any manual adjustments.</Text>
        </div>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => void loadData()}>
            Refresh
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>
            Add Account
          </Button>
        </Space>
      </div>

      <Alert
        type="info"
        showIcon
        message="Supported completed transactions auto-create and use default ledger accounts when needed."
        description="Use this page to review those accounts, update names or statuses, and maintain any extra accounts needed for manual bookkeeping adjustments."
        style={{ marginBottom: 16 }}
      />

      {error ? (
        <Alert
          type="warning"
          showIcon
          message={error}
          style={{ marginBottom: 16 }}
        />
      ) : null}

      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic
              title="Total Assets"
              value={formatMoney(summary?.total_assets || 0, summary?.currency || defaultCurrency)}
            />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic
              title="Total Liabilities"
              value={formatMoney(summary?.total_liabilities || 0, summary?.currency || defaultCurrency)}
            />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic
              title="Total Equity"
              value={formatMoney(summary?.total_equity || 0, summary?.currency || defaultCurrency)}
            />
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={accounts}
          loading={loading}
          rowKey="id"
          pagination={{ pageSize: 10 }}
          locale={{ emptyText: 'No accounts yet. Add accounts before creating journal entries.' }}
        />
      </Card>

      <Modal
        title={editingAccount ? 'Edit Account' : 'Add Account'}
        open={modalOpen}
        onCancel={closeModal}
        footer={null}
        destroyOnClose
      >
        <Form<AccountFormValues>
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          {editingAccount ? null : (
            <Form.Item
              name="code"
              label="Code"
              rules={[
                { required: true, message: 'Please enter an account code' },
                { min: 2, message: 'Account code must be at least 2 characters' },
              ]}
            >
              <Input placeholder="1001" />
            </Form.Item>
          )}

          <Form.Item
            name="name"
            label="Name"
            rules={[
              { required: true, message: 'Please enter an account name' },
              { min: 2, message: 'Account name must be at least 2 characters' },
            ]}
          >
            <Input placeholder="Cash" />
          </Form.Item>

          {editingAccount ? (
            <Form.Item
              name="status"
              label="Status"
              rules={[{ required: true, message: 'Please select a status' }]}
            >
              <Select options={ACCOUNT_STATUS_OPTIONS} />
            </Form.Item>
          ) : (
            <>
              <Form.Item
                name="type"
                label="Type"
                rules={[{ required: true, message: 'Please select an account type' }]}
              >
                <Select options={ACCOUNT_TYPE_OPTIONS} />
              </Form.Item>

              <Form.Item
                name="currency"
                label="Currency"
                rules={[
                  { required: true, message: 'Please select a currency' },
                ]}
              >
                <Select
                  showSearch
                  placeholder="Select account currency"
                  options={currencyOptions}
                  optionFilterProp="label"
                />
              </Form.Item>
            </>
          )}

          <Form.Item style={{ marginBottom: 0 }}>
            <Space>
              <Button onClick={closeModal}>Cancel</Button>
              <Button type="primary" htmlType="submit" loading={saving}>
                {editingAccount ? 'Save Changes' : 'Create Account'}
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
