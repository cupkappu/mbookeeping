'use client';

import { Layout, Menu, Button, Avatar, Dropdown, Typography, Space, Drawer, Grid } from 'antd';
import type { MenuProps } from 'antd';
import {
  AuditOutlined,
  BankOutlined,
  DashboardOutlined,
  DollarOutlined,
  BarChartOutlined,
  FolderOutlined,
  SettingOutlined,
  LogoutOutlined,
  UserOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  ProfileOutlined,
  CloseOutlined,
} from '@ant-design/icons';
import { useRouter, usePathname } from 'next/navigation';
import { useEffect, useMemo, useState } from 'react';
import { useAuthStore } from '@/stores/auth';

const { Header, Sider, Content } = Layout;
const { Text } = Typography;
const { useBreakpoint } = Grid;

const menuItems = [
  { key: '/dashboard', icon: <DashboardOutlined />, label: 'Dashboard' },
  { key: '/dashboard/transactions', icon: <DollarOutlined />, label: 'Transactions' },
  { key: '/dashboard/accounts', icon: <BankOutlined />, label: 'Accounts' },
  { key: '/dashboard/journal', icon: <ProfileOutlined />, label: 'Journal' },
  { key: '/dashboard/trial-balance', icon: <AuditOutlined />, label: 'Trial Balance' },
  { key: '/dashboard/categories', icon: <FolderOutlined />, label: 'Categories' },
  { key: '/dashboard/reports', icon: <BarChartOutlined />, label: 'Reports' },
  { key: '/dashboard/settings', icon: <SettingOutlined />, label: 'Settings' },
];

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const screens = useBreakpoint();
  const isMobile = !screens.lg;
  const { user, token, logout, fetchProfile } = useAuthStore();
  const [collapsed, setCollapsed] = useState(false);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  useEffect(() => {
    if (token && !user) {
      fetchProfile();
    }
  }, [token, user, fetchProfile]);

  useEffect(() => {
    setMobileNavOpen(false);
  }, [pathname]);

  const selectedMenuKey = useMemo(() => {
    const matches = menuItems
      .filter((item) => pathname === item.key || pathname.startsWith(`${item.key}/`))
      .sort((left, right) => right.key.length - left.key.length);

    return matches[0]?.key || '/dashboard';
  }, [pathname]);

  const handleMenuClick = ({ key }: { key: string }) => {
    router.push(key);
    if (isMobile) {
      setMobileNavOpen(false);
    }
  };

  const handleUserMenuClick: MenuProps['onClick'] = ({ key }) => {
    if (key === 'profile') {
      router.push('/dashboard/settings');
      return;
    }

    if (key === 'logout') {
      logout();
      router.push('/login');
    }
  };

  const userMenuItems: MenuProps['items'] = [
    { key: 'profile', icon: <UserOutlined />, label: 'Profile' },
    { type: 'divider' },
    { key: 'logout', icon: <LogoutOutlined />, label: 'Logout' },
  ];

  const navigationMenu = (
    <Menu
      theme="dark"
      mode="inline"
      selectedKeys={[selectedMenuKey]}
      items={menuItems}
      onClick={handleMenuClick}
      style={{ borderInlineEnd: 'none' }}
    />
  );

  const brand = (
    <div
      style={{
        height: 64,
        display: 'flex',
        alignItems: 'center',
        justifyContent: collapsed && !isMobile ? 'center' : 'flex-start',
        paddingInline: collapsed && !isMobile ? 0 : 20,
      }}
    >
      <div style={{ minWidth: 0 }}>
        <Text
          style={{
            color: 'white',
            fontSize: collapsed && !isMobile ? 16 : 20,
            fontWeight: 700,
            letterSpacing: '-0.02em',
            whiteSpace: 'nowrap',
          }}
        >
          {collapsed && !isMobile ? 'MB' : 'MBookkeeping'}
        </Text>
        {!collapsed || isMobile ? (
          <Text
            style={{
              display: 'block',
              color: 'rgba(255,255,255,0.65)',
              fontSize: 12,
              marginTop: 2,
            }}
          >
            Finance operations
          </Text>
        ) : null}
      </div>
    </div>
  );

  return (
    <Layout style={{ minHeight: '100vh', background: '#f3f5f9' }}>
      {!isMobile ? (
        <Sider
          width={252}
          collapsible
          collapsed={collapsed}
          onCollapse={setCollapsed}
          theme="dark"
          trigger={null}
          style={{
            position: 'sticky',
            top: 0,
            left: 0,
            height: '100vh',
            overflow: 'auto',
          }}
        >
          {brand}
          {navigationMenu}
        </Sider>
      ) : (
        <Drawer
          open={mobileNavOpen}
          onClose={() => setMobileNavOpen(false)}
          placement="left"
          width={280}
          closeIcon={<CloseOutlined style={{ color: 'white' }} />}
          title={<Text style={{ color: 'white', fontWeight: 700 }}>Navigation</Text>}
          styles={{
            header: {
              background: '#001529',
              borderBottom: '1px solid rgba(255,255,255,0.08)',
            },
            body: {
              background: '#001529',
              padding: 0,
            },
            content: {
              background: '#001529',
            },
          }}
        >
          {brand}
          {navigationMenu}
        </Drawer>
      )}

      <Layout style={{ minWidth: 0, background: 'transparent' }}>
        <Header
          style={{
            position: 'sticky',
            top: 0,
            zIndex: 20,
            height: 64,
            padding: isMobile ? '0 12px' : '0 24px',
            background: 'rgba(255,255,255,0.92)',
            backdropFilter: 'blur(14px)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            boxShadow: '0 1px 4px rgba(15, 23, 42, 0.08)',
          }}
        >
          <Space size={12} style={{ minWidth: 0, flex: 1 }}>
            <Button
              type="text"
              icon={
                isMobile ? (
                  <MenuUnfoldOutlined />
                ) : collapsed ? (
                  <MenuUnfoldOutlined />
                ) : (
                  <MenuFoldOutlined />
                )
              }
              onClick={() => (isMobile ? setMobileNavOpen(true) : setCollapsed((current) => !current))}
              aria-label={isMobile ? 'Open navigation menu' : 'Toggle navigation sidebar'}
            />
            <div style={{ minWidth: 0 }}>
              <Text
                strong
                style={{
                  display: 'block',
                  fontSize: isMobile ? 16 : 18,
                  lineHeight: 1.2,
                  whiteSpace: 'nowrap',
                }}
              >
                MBookkeeping
              </Text>
              {!isMobile ? (
                <Text type="secondary" style={{ fontSize: 12 }}>
                  Dashboard workspace
                </Text>
              ) : null}
            </div>
          </Space>

          <Dropdown menu={{ items: userMenuItems, onClick: handleUserMenuClick }} placement="bottomRight" trigger={['click']}>
            <Space size={isMobile ? 8 : 12} style={{ cursor: 'pointer', minWidth: 0 }}>
              <Avatar size={isMobile ? 'small' : 'default'} icon={<UserOutlined />} />
              {!isMobile ? <Text ellipsis>{user?.name || 'User'}</Text> : null}
            </Space>
          </Dropdown>
        </Header>

        <Content
          style={{
            margin: isMobile ? 12 : 24,
            padding: isMobile ? 16 : 24,
            background: '#fff',
            borderRadius: isMobile ? 16 : 20,
            minWidth: 0,
            overflow: 'hidden',
            boxShadow: '0 12px 32px rgba(15, 23, 42, 0.06)',
          }}
        >
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}
