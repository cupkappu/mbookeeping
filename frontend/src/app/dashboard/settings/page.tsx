'use client';

import { Card, Form, Input, Button, Avatar, Typography, Space, message, Modal, Divider, Tabs } from 'antd';
import { UserOutlined, MailOutlined, LockOutlined, LogoutOutlined } from '@ant-design/icons';
import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useAuthStore } from '@/stores/auth';
import { authApi } from '@/lib/api';

const { Title, Text } = Typography;

export default function SettingsPage() {
  const router = useRouter();
  const { user, logout, fetchProfile, loading } = useAuthStore();
  const [profileForm] = Form.useForm();
  const [passwordForm] = Form.useForm();
  const [passwordModalOpen, setPasswordModalOpen] = useState(false);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (user) {
      profileForm.setFieldsValue({
        name: user.name || '',
        email: user.email,
        preferred_currency: user.preferred_currency || 'HKD',
      });
    }
  }, [user, profileForm]);

  const handleProfileUpdate = async (values: { name: string; email: string; preferred_currency: string }) => {
    try {
      setSaving(true);
      await authApi.updateProfile({
        ...values,
        preferred_currency: values.preferred_currency.toUpperCase(),
      });
      await fetchProfile();
      message.success('Profile updated successfully');
    } catch {
      message.error('Failed to update profile');
    } finally {
      setSaving(false);
    }
  };

  const handlePasswordChange = async (values: { currentPassword: string; newPassword: string }) => {
    try {
      setSaving(true);
      await authApi.changePassword(values.currentPassword, values.newPassword);
      message.success('Password changed successfully');
      setPasswordModalOpen(false);
      passwordForm.resetFields();
    } catch {
      message.error('Failed to change password');
    } finally {
      setSaving(false);
    }
  };

  const handleLogout = () => {
    logout();
    router.push('/login');
  };

  const tabItems = [
    {
      key: 'profile',
      label: 'Profile',
      children: (
        <Card>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 24 }}>
            <Avatar size={80} icon={<UserOutlined />} />
            <div style={{ marginLeft: 16 }}>
              <Title level={4} style={{ margin: 0 }}>{user?.name || 'User'}</Title>
              <Text type="secondary">{user?.email || ''}</Text>
            </div>
          </div>

          <Form
            form={profileForm}
            layout="vertical"
            onFinish={handleProfileUpdate}
          >
            <Form.Item
              name="name"
              label="Name"
              rules={[{ required: true, message: 'Please enter your name' }]}
            >
              <Input prefix={<UserOutlined />} placeholder="Your name" />
            </Form.Item>

            <Form.Item
              name="email"
              label="Email"
              rules={[
                { required: true, message: 'Please enter your email' },
                { type: 'email', message: 'Please enter a valid email' },
              ]}
            >
              <Input prefix={<MailOutlined />} placeholder="Your email" disabled />
            </Form.Item>

            <Form.Item
              name="preferred_currency"
              label="Preferred Currency"
              rules={[
                { required: true, message: 'Please select preferred currency' },
                { pattern: /^[A-Z]{3}$/, message: 'Currency must be a 3-letter code' },
              ]}
            >
              <Input placeholder="e.g. HKD, USD, EUR" maxLength={3} />
            </Form.Item>

            <Form.Item>
              <Button type="primary" htmlType="submit" loading={saving || loading}>
                Save Changes
              </Button>
            </Form.Item>
          </Form>

          <Divider />

          <Button
            type="default"
            icon={<LockOutlined />}
            onClick={() => setPasswordModalOpen(true)}
          >
            Change Password
          </Button>
        </Card>
      ),
    },
    {
      key: 'preferences',
      label: 'Preferences',
      children: (
        <Card>
          <Title level={5}>Language</Title>
          <Form layout="vertical">
            <Form.Item label="Display Language">
              <Input placeholder="Coming soon..." disabled />
            </Form.Item>
          </Form>
        </Card>
      ),
    },
    {
      key: 'danger',
      label: 'Danger Zone',
      children: (
        <Card>
          <Title level={5}>Logout</Title>
          <Text type="secondary">Sign out from your account on this device.</Text>
          <div style={{ marginTop: 16 }}>
            <Button
              type="primary"
              danger
              icon={<LogoutOutlined />}
              onClick={handleLogout}
            >
              Logout
            </Button>
          </div>
        </Card>
      ),
    },
  ];

  return (
    <div>
      <Title level={3} style={{ marginBottom: 24 }}>Settings</Title>

      <Tabs items={tabItems} />

      <Modal
        title="Change Password"
        open={passwordModalOpen}
        onCancel={() => setPasswordModalOpen(false)}
        footer={null}
      >
        <Form
          form={passwordForm}
          layout="vertical"
          onFinish={handlePasswordChange}
        >
          <Form.Item
            name="currentPassword"
            label="Current Password"
            rules={[{ required: true, message: 'Please enter current password' }]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="Current password" />
          </Form.Item>

          <Form.Item
            name="newPassword"
            label="New Password"
            rules={[
              { required: true, message: 'Please enter new password' },
              { min: 6, message: 'Password must be at least 6 characters' },
            ]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="New password" />
          </Form.Item>

          <Form.Item
            name="confirmPassword"
            label="Confirm New Password"
            dependencies={['newPassword']}
            rules={[
              { required: true, message: 'Please confirm password' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('newPassword') === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error('Passwords do not match'));
                },
              }),
            ]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="Confirm new password" />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button onClick={() => setPasswordModalOpen(false)}>Cancel</Button>
              <Button type="primary" htmlType="submit" loading={saving}>
                Change Password
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
