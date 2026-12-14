import { Card } from 'antd';

export default function ArchitecturePage() {
  return (
    <Card
      title="系统架构"
      styles={{ body: { padding: 0, height: 'calc(100vh - 160px)' } }}
    >
      <iframe
        title="Kaldera 架构解析"
        src="/docs/architecture.html"
        style={{ border: 'none', width: '100%', height: '100%' }}
      />
    </Card>
  );
}
