'use client';

import { Alert, Button, Card, DatePicker, Form, Input, InputNumber, Modal, Select, Space, Table, Tag, Typography, message } from 'antd';
import { MinusCircleOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useRouter } from 'next/navigation';
import dayjs from 'dayjs';
import { getActionErrorMessage, journalApi } from '@/lib/api';
import { buildCurrencyOptions, formatMoney, normalizeCurrency, toDecimalNumber } from '@/lib/currency';
import { useAuthStore } from '@/stores/auth';
import type { Account, JournalEntry, LineDirection } from '@/types';

const { Title, Text } = Typography;

interface JournalFormLine {
  account_id?: string;
  direction?: LineDirection;
  amount?: number;
}

interface JournalFormValues {
  date: dayjs.Dayjs;
  description?: string;
  currency: string;
  lines: JournalFormLine[];
}

function isAutoPostedEntry(entry: JournalEntry): boolean {
  return entry.id.startsWith('txn-') || entry.description?.startsWith('Transaction ') || false;
}

function extractSourceTransactionID(entry: JournalEntry): string | undefined {
  if (entry.id.startsWith('txn-')) {
    return entry.id.replace(/^txn-/, '');
  }

  const match = entry.description?.match(/^Transaction\s+([a-f0-9-]+)\s+\|/i);
  return match?.[1];
}

export default function JournalPage() {
  const router = useRouter();
  const { user } = useAuthStore();
  const [form] = Form.useForm<JournalFormValues>();
  const [entries, setEntries] = useState<JournalEntry[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [postingId, setPostingId] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const defaultCurrency = normalizeCurrency(user?.preferred_currency);

  const loadData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      await journalApi.ensureTenantReady(user);

      const [entriesResult, accountsResult] = await Promise.allSettled([
        journalApi.listEntries(),
        journalApi.listAccounts(),
      ]);

      if (entriesResult.status === 'fulfilled') {
        setEntries(
          entriesResult.value.sort((left, right) => {
            const leftTime = dayjs(left.date).valueOf();
            const rightTime = dayjs(right.date).valueOf();
            return rightTime - leftTime;
          })
        );
      } else {
        setEntries([]);
      }

      if (accountsResult.status === 'fulfilled') {
        setAccounts(accountsResult.value.sort((left, right) => left.code.localeCompare(right.code)));
      } else {
        setAccounts([]);
      }

      if (entriesResult.status === 'rejected' || accountsResult.status === 'rejected') {
        setError('Journal data loaded partially. Ensure journal_service is available.');
      }
    } catch (loadError) {
      console.error('Failed to load journal data:', loadError);
      setError(
        getActionErrorMessage(loadError, 'Failed to load journal data. Ensure journal_service is running and reachable.')
        || 'Failed to load journal data. Ensure journal_service is running and reachable.'
      );
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => {
    if (!user?.tenant_id) {
      return;
    }
    void loadData();
  }, [loadData, user?.tenant_id]);

  const activeAccounts = useMemo(
    () => accounts.filter((account) => account.status === 'ACTIVE'),
    [accounts]
  );

  const currencyOptions = useMemo(
    () => buildCurrencyOptions(activeAccounts.map((account) => account.currency), [defaultCurrency]),
    [activeAccounts, defaultCurrency]
  );

  const watchedLinesValue = Form.useWatch('lines', form);
  const watchedLines = useMemo(() => watchedLinesValue || [], [watchedLinesValue]);
  const watchedCurrency = normalizeCurrency(Form.useWatch('currency', form) || defaultCurrency);

  const accountOptions = useMemo(
    () =>
      activeAccounts
        .map((account) => ({
          label: `${account.code} · ${account.name} (${normalizeCurrency(account.currency)})`,
          value: account.id,
        })),
    [activeAccounts]
  );

  const accountByID = useMemo(
    () => new Map(accounts.map((account) => [account.id, account])),
    [accounts]
  );

  const accountLabelByID = useMemo(
    () =>
      new Map(
        accounts.map((account) => [account.id, `${account.code} · ${account.name}`])
      ),
    [accounts]
  );

  const selectedAccountCurrencies = useMemo(() => {
    const selectedAccountIDs = watchedLines
      .map((line) => line?.account_id)
      .filter((value): value is string => typeof value === 'string' && value.trim() !== '');
    const currencies = new Set<string>();

    for (const accountID of selectedAccountIDs) {
      const account = accountByID.get(accountID);
      if (account) {
        currencies.add(normalizeCurrency(account.currency));
      }
    }

    return currencies;
  }, [accountByID, watchedLines]);

  useEffect(() => {
    if (selectedAccountCurrencies.size !== 1) {
      return;
    }

    const [inferredCurrency] = Array.from(selectedAccountCurrencies);
    if (!inferredCurrency || inferredCurrency === watchedCurrency) {
      return;
    }

    if (!currencyOptions.some((option) => option.value === inferredCurrency)) {
      return;
    }

    form.setFieldValue('currency', inferredCurrency);
  }, [currencyOptions, form, selectedAccountCurrencies, watchedCurrency]);

  const debitTotal = watchedLines.reduce((sum, line) => {
    if (line?.direction !== 'DEBIT') {
      return sum;
    }
    return sum + toDecimalNumber(line.amount);
  }, 0);

  const creditTotal = watchedLines.reduce((sum, line) => {
    if (line?.direction !== 'CREDIT') {
      return sum;
    }
    return sum + toDecimalNumber(line.amount);
  }, 0);

  const isBalanced = watchedLines.length >= 2 && debitTotal > 0 && Math.abs(debitTotal - creditTotal) < 0.0001;

  const validationMessages = useMemo(() => {
    const selectedAccountIDs = watchedLines
      .map((line) => line?.account_id)
      .filter((value): value is string => typeof value === 'string' && value.trim() !== '');
    const messages: string[] = [];

    if (selectedAccountIDs.length >= 2 && new Set(selectedAccountIDs).size < 2) {
      messages.push('Select at least two distinct accounts. A journal entry cannot debit and credit only the same account.');
    }

    const mismatchedAccounts = Array.from(new Set(selectedAccountIDs)).reduce<Account[]>((result, accountID) => {
      const account = accountByID.get(accountID);
      if (account && normalizeCurrency(account.currency) !== watchedCurrency) {
        result.push(account);
      }
      return result;
    }, []);

    if (mismatchedAccounts.length > 0) {
      messages.push(
        `All selected accounts must use ${watchedCurrency}. Mismatch: ${mismatchedAccounts
          .map((account) => `${account.code} · ${account.name} (${normalizeCurrency(account.currency)})`)
          .join(', ')}`
      );
    }

    return messages;
  }, [accountByID, watchedCurrency, watchedLines]);

  const canSubmit = isBalanced && validationMessages.length === 0;

  const openCreateModal = () => {
    const initialCurrency =
      currencyOptions.find((option) => option.value === defaultCurrency)?.value
      || currencyOptions[0]?.value
      || defaultCurrency;
    form.resetFields();
    form.setFieldsValue({
      date: dayjs(),
      currency: initialCurrency,
      lines: [
        { direction: 'DEBIT' },
        { direction: 'CREDIT' },
      ],
    });
    setModalOpen(true);
  };

  const closeModal = () => {
    setModalOpen(false);
    form.resetFields();
  };

  const handleCreateEntry = async (values: JournalFormValues) => {
    if (!isBalanced) {
      message.error('Debit and credit totals must match before creating the entry.');
      return;
    }

    if (validationMessages.length > 0) {
      message.error(validationMessages[0]);
      return;
    }

    try {
      setSaving(true);
      await journalApi.ensureTenantReady(user);
      await journalApi.createEntry({
        date: values.date.format('YYYY-MM-DD'),
        description: values.description?.trim(),
        lines: values.lines.map((line) => ({
          account_id: String(line.account_id || ''),
          direction: line.direction || 'DEBIT',
          amount: toDecimalNumber(line.amount),
          currency: normalizeCurrency(values.currency),
        })),
      });
      message.success('Draft journal entry created');
      closeModal();
      await loadData();
    } catch (createError) {
      console.error('Failed to create journal entry:', createError);
      const errorMessage = getActionErrorMessage(createError, 'Failed to create journal entry');
      if (errorMessage) {
        message.error(errorMessage);
      }
    } finally {
      setSaving(false);
    }
  };

  const handlePostEntry = async (entryId: string) => {
    try {
      setPostingId(entryId);
      await journalApi.ensureTenantReady(user);
      await journalApi.postEntry(entryId);
      message.success('Journal entry posted');
      await loadData();
    } catch (postError) {
      console.error('Failed to post journal entry:', postError);
      const errorMessage = getActionErrorMessage(postError, 'Failed to post journal entry');
      if (errorMessage) {
        message.error(errorMessage);
      }
    } finally {
      setPostingId(null);
    }
  };

  const columns = [
    {
      title: 'Date',
      dataIndex: 'date',
      key: 'date',
      render: (value: string) => dayjs(value).format('YYYY-MM-DD'),
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
      render: (value: JournalEntry['description'], record: JournalEntry) => (
        <Space direction="vertical" size={2}>
          <Text>{value || '-'}</Text>
          {isAutoPostedEntry(record) ? (
            <Text type="secondary">
              Source transaction: {extractSourceTransactionID(record) || 'Auto-posted'}
            </Text>
          ) : (
            <Text type="secondary">Manual ledger entry</Text>
          )}
        </Space>
      ),
    },
    {
      title: 'Source',
      key: 'source',
      render: (_: unknown, record: JournalEntry) => (
        <Tag color={isAutoPostedEntry(record) ? 'blue' : 'purple'}>
          {isAutoPostedEntry(record) ? 'Auto-posted' : 'Manual'}
        </Tag>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (value: JournalEntry['status']) => (
        <Tag color={value === 'POSTED' ? 'green' : value === 'DRAFT' ? 'orange' : 'red'}>{value}</Tag>
      ),
    },
    {
      title: 'Debit',
      dataIndex: 'dr_total',
      key: 'dr_total',
      render: (value: number, record: JournalEntry) =>
        formatMoney(value, record.lines[0]?.currency || defaultCurrency),
    },
    {
      title: 'Credit',
      dataIndex: 'cr_total',
      key: 'cr_total',
      render: (value: number, record: JournalEntry) =>
        formatMoney(value, record.lines[0]?.currency || defaultCurrency),
    },
    {
      title: 'Lines',
      key: 'lines',
      render: (_: unknown, record: JournalEntry) => {
        if (record.lines.length > 0) {
          return record.lines.length;
        }

        if (record.dr_total !== 0 || record.cr_total !== 0) {
          return <Text type="warning">Unavailable</Text>;
        }

        return 0;
      },
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: unknown, record: JournalEntry) =>
        record.status === 'DRAFT' ? (
          <Button loading={postingId === record.id} onClick={() => void handlePostEntry(record.id)}>
            Post Entry
          </Button>
        ) : (
          <Text type="secondary">Posted</Text>
        ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <Title level={3} style={{ margin: 0 }}>
            Journal
          </Title>
          <Text type="secondary">Review auto-posted transaction entries and create manual adjustment entries when needed.</Text>
        </div>
        <Space>
          <Button icon={<ReloadOutlined />} onClick={() => void loadData()}>
            Refresh
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal} disabled={activeAccounts.length < 2}>
            Add Journal Entry
          </Button>
        </Space>
      </div>

      <Alert
        type="info"
        showIcon
        message="Supported completed transactions (including transfers) auto-post journal entries."
        description="This page shows those synced entries, including transfer rows that impact only the ledger, and also lets you add manual balanced entries for adjustments, corrections, or opening balances. Currency defaults from your account set and will auto-align when selected line accounts share one currency."
        style={{ marginBottom: 16 }}
      />

      {activeAccounts.length < 2 ? (
        <Alert
          type="warning"
          showIcon
          message="You need at least two active accounts before adding a manual journal entry."
          action={
            <Button size="small" onClick={() => router.push('/dashboard/accounts')}>
              Open Accounts
            </Button>
          }
          style={{ marginBottom: 16 }}
        />
      ) : null}

      {error ? (
        <Alert
          type="warning"
          showIcon
          message={error}
          style={{ marginBottom: 16 }}
        />
      ) : null}
      {entries.some((entry) => entry.lines.length === 0 && (entry.dr_total !== 0 || entry.cr_total !== 0)) ? (
        <Alert
          type="warning"
          showIcon
          message="Some journal entries are missing line details."
          description="The list summary loaded, but one or more entry detail lookups did not return line items. Refresh to retry."
          style={{ marginBottom: 16 }}
        />
      ) : null}

      <Card>
        <Table
          columns={columns}
          dataSource={entries}
          loading={loading}
          rowKey="id"
          pagination={{ pageSize: 10 }}
          expandable={{
            rowExpandable: (record: JournalEntry) => record.lines.length > 0,
            expandedRowRender: (record: JournalEntry) => (
              <Table
                rowKey="id"
                pagination={false}
                size="small"
                dataSource={record.lines}
                columns={[
                  {
                    title: 'Account',
                    key: 'account',
                    render: (_: unknown, line: JournalEntry['lines'][number]) =>
                      line.account
                        ? `${line.account.code} · ${line.account.name}`
                        : accountLabelByID.get(line.account_id) || line.account_id,
                  },
                  {
                    title: 'Direction',
                    dataIndex: 'direction',
                    key: 'direction',
                    render: (value: string) => <Tag>{value}</Tag>,
                  },
                  {
                    title: 'Amount',
                    dataIndex: 'amount',
                    key: 'amount',
                    render: (value: number, line: JournalEntry['lines'][number]) => formatMoney(value, line.currency),
                  },
                ]}
              />
            ),
          }}
          locale={{ emptyText: 'No journal entries yet. Complete a supported transaction or add a manual entry to start bookkeeping.' }}
        />
      </Card>

      <Modal
        title="Add Journal Entry"
        open={modalOpen}
        onCancel={closeModal}
        footer={null}
        width={880}
        destroyOnClose
      >
        <Form<JournalFormValues>
          form={form}
          layout="vertical"
          onFinish={handleCreateEntry}
        >
          <Space align="start" style={{ display: 'flex', marginBottom: 8 }}>
            <Form.Item
              name="date"
              label="Date"
              rules={[{ required: true, message: 'Please select a date' }]}
              style={{ minWidth: 180 }}
            >
              <DatePicker style={{ width: '100%' }} />
            </Form.Item>

            <Form.Item
              name="currency"
              label="Currency"
              rules={[
                { required: true, message: 'Please select a currency' },
              ]}
              style={{ minWidth: 140 }}
            >
              <Select
                showSearch
                placeholder="Select currency"
                options={currencyOptions}
                optionFilterProp="label"
              />
            </Form.Item>

            <Form.Item name="description" label="Description" style={{ flex: 1 }}>
              <Input placeholder="Manual bookkeeping adjustment" />
            </Form.Item>
          </Space>

          <Alert
            type={canSubmit ? 'success' : 'warning'}
            showIcon
            message={
              canSubmit
                ? `Balanced entry: ${formatMoney(debitTotal, watchedCurrency)} on each side`
                : `Draft totals: debit ${formatMoney(debitTotal, watchedCurrency)} / credit ${formatMoney(creditTotal, watchedCurrency)}`
            }
            description={(
              <Space direction="vertical" size={2}>
                <Text>Draft entries must contain at least two lines and matching debit/credit totals.</Text>
                {validationMessages.map((item) => (
                  <Text key={item} type="warning">
                    {item}
                  </Text>
                ))}
              </Space>
            )}
            style={{ marginBottom: 16 }}
          />

          <Form.List name="lines">
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <Space key={field.key} align="start" style={{ display: 'flex', marginBottom: 8 }}>
                    <Form.Item
                      {...field}
                      name={[field.name, 'account_id']}
                      label="Account"
                      rules={[{ required: true, message: 'Select an account' }]}
                      style={{ minWidth: 260 }}
                    >
                      <Select
                        showSearch
                        placeholder="Select account"
                        options={accountOptions}
                        optionFilterProp="label"
                      />
                    </Form.Item>

                    <Form.Item
                      {...field}
                      name={[field.name, 'direction']}
                      label="Direction"
                      rules={[{ required: true, message: 'Select direction' }]}
                      style={{ minWidth: 140 }}
                    >
                      <Select
                        options={[
                          { label: 'Debit', value: 'DEBIT' },
                          { label: 'Credit', value: 'CREDIT' },
                        ]}
                      />
                    </Form.Item>

                    <Form.Item
                      {...field}
                      name={[field.name, 'amount']}
                      label="Amount"
                      rules={[{ required: true, message: 'Enter an amount' }]}
                      style={{ minWidth: 160 }}
                    >
                      <InputNumber min={0.01} precision={2} step={0.01} style={{ width: '100%' }} placeholder="0.00" />
                    </Form.Item>

                    <Button
                      style={{ marginTop: 30 }}
                      icon={<MinusCircleOutlined />}
                      onClick={() => remove(field.name)}
                      disabled={fields.length <= 2}
                    />
                  </Space>
                ))}

                <Form.Item>
                  <Button
                    type="dashed"
                    icon={<PlusOutlined />}
                    onClick={() => add({ direction: 'DEBIT' })}
                    block
                  >
                    Add Line
                  </Button>
                </Form.Item>
              </>
            )}
          </Form.List>

          <Form.Item style={{ marginBottom: 0 }}>
            <Space>
              <Button onClick={closeModal}>Cancel</Button>
              <Button type="primary" htmlType="submit" loading={saving} disabled={!canSubmit}>
                Create Draft Entry
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
