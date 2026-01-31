'use client';

import { Button, Typography, Space } from 'antd';
import { useRouter } from 'next/navigation';

const { Title, Paragraph } = Typography;

export default function HomePage() {
  const router = useRouter();

  return (
    <div style={{
      minHeight: '100vh',
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      justifyContent: 'center',
      background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
      color: 'white',
      padding: 24
    }}>
      <div style={{ textAlign: 'center', maxWidth: 600 }}>
        <Title style={{ color: 'white', fontSize: 48, marginBottom: 16 }}>
          MBookkeeping
        </Title>
        <Paragraph style={{ color: 'rgba(255,255,255,0.9)', fontSize: 18, marginBottom: 32 }}>
          Your personal finance manager. Track income, expenses, split bills with friends,
          and get detailed reports on your spending habits.
        </Paragraph>

        <Space size="large">
          <Button type="primary" size="large" onClick={() => router.push('/login')}>
            Get Started
          </Button>
          <Button size="large" ghost onClick={() => router.push('/login')} style={{ color: 'white', borderColor: 'white' }}>
            Learn More
          </Button>
        </Space>
      </div>

      <div style={{ marginTop: 64, display: 'flex', gap: 48, flexWrap: 'wrap', justifyContent: 'center' }}>
        <FeatureCard title="Track Expenses" description="Categorize and monitor all your spending" />
        <FeatureCard title="AA Split" description="Split bills fairly with friends and family" />
        <FeatureCard title="Reports" description="Get insights into your financial habits" />
      </div>
    </div>
  );
}

function FeatureCard({ title, description }: { title: string; description: string }) {
  return (
    <div style={{ textAlign: 'center', background: 'rgba(255,255,255,0.1)', padding: 24, borderRadius: 12, width: 200 }}>
      <Title level={4} style={{ color: 'white', marginBottom: 8 }}>{title}</Title>
      <Paragraph style={{ color: 'rgba(255,255,255,0.8)', margin: 0 }}>{description}</Paragraph>
    </div>
  );
}
