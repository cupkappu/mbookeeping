'use client';

import { Alert, Button, Card, Col, DatePicker, Row, Space, Statistic, Table, Tag, Typography } from 'antd';
import { ReloadOutlined } from '@ant-design/icons';
import { useCallback, useEffect, useMemo, useState } from 'react';
import dayjs from 'dayjs';
import { getActionErrorMessage, journalApi } from '@/lib/api';
import { formatMoney, normalizeCurrency } from '@/lib/currency';
import { useAuthStore } from '@/stores/auth';
import type { TrialBalanceItem } from '@/types';

const { Title, Text } = Typography;

export default function TrialBalancePage() {
  const { user } = useAuthStore();
  const [asOfDate, setAsOfDate] = useState(dayjs());
  const [items, setItems] = useState<TrialBalanceItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const currency = normalizeCurrency(user?.preferred_currency);

  const loadData = useCallback(async (dateValue: dayjs.Dayjs) => {
    try {
      setLoading(true);
      setError(null);
      await journalApi.ensureTenantReady(user);
      const data = await journalApi.getTrialBalance(dateValue.format('YYYY-MM-DD'));
      setItems(data);
    } catch (loadError) {
      console.error('Failed to load trial balance:', loadError);
      setItems([]);
      setError(
        getActionErrorMessage(loadError, 'Failed to load trial balance. Complete a supported transaction or post a journal entry, and ensure journal_service is running.')
        || 'Failed to load trial balance. Complete a supported transaction or post a journal entry, and ensure journal_service is running.'
      );
    } finally {
      setLoading(false);
    }
  }, [user]);

  useEffect(() => {
    if (!user?.tenant_id) {
      return;
    }
    void loadData(asOfDate);
  }, [asOfDate, loadData, user?.tenant_id]);

  const totals = useMemo(() => {
    const totalDebit = items.reduce((sum, item) => sum + item.dr_balance, 0);
    const totalCredit = items.reduce((sum, item) => sum + item.cr_balance, 0);

    return {
      totalDebit,
      totalCredit,
      difference: totalDebit - totalCredit,
    };
  }, [items]);

  const isBalanced = Math.abs(totals.difference) < 0.0001;

  const columns = [
    {
      title: 'Code',
      dataIndex: 'account_code',
      key: 'account_code',
    },
    {
      title: 'Account',
      dataIndex: 'account_name',
      key: 'account_name',
    },
    {
      title: 'Type',
      dataIndex: 'account_type',
      key: 'account_type',
      render: (value: string) => <Tag>{value}</Tag>,
    },
    {
      title: 'Debit',
      dataIndex: 'dr_balance',
      key: 'dr_balance',
      render: (value: number) => formatMoney(value, currency),
    },
    {
      title: 'Credit',
      dataIndex: 'cr_balance',
      key: 'cr_balance',
      render: (value: number) => formatMoney(value, currency),
    },
    {
      title: 'Net',
      dataIndex: 'net_balance',
      key: 'net_balance',
      render: (value: number) => formatMoney(value, currency),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <Title level={3} style={{ margin: 0 }}>
            Trial Balance
          </Title>
          <Text type="secondary">Review posted ledger balances as of a selected date.</Text>
        </div>
        <Space>
          <DatePicker value={asOfDate} onChange={(value) => value && setAsOfDate(value)} />
          <Button icon={<ReloadOutlined />} onClick={() => void loadData(asOfDate)}>
            Refresh
          </Button>
        </Space>
      </div>

      <Alert
        type="info"
        showIcon
        message="Trial balance reflects auto-posted transaction entries and manual posted journal entries."
        description="Complete a supported transaction or post a manual entry, then refresh here to review resulting balances."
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

      <Alert
        type={isBalanced ? 'success' : 'error'}
        showIcon
        message={
          isBalanced
            ? 'Debits and credits are balanced.'
            : 'Trial balance is not balanced. Review recently posted entries.'
        }
        style={{ marginBottom: 16 }}
      />

      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic title="Total Debit" value={formatMoney(totals.totalDebit, currency)} />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic title="Total Credit" value={formatMoney(totals.totalCredit, currency)} />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card loading={loading}>
            <Statistic title="Difference" value={formatMoney(totals.difference, currency)} />
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={items}
          loading={loading}
          rowKey="account_id"
          pagination={{ pageSize: 12 }}
          locale={{ emptyText: 'No posted ledger balances yet. Complete a supported transaction or post a manual journal entry to populate the trial balance.' }}
        />
      </Card>
    </div>
  );
}
