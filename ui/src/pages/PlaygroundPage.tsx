import { Card } from 'antd';

// PlaygroundPage embeds the zero-build chat UI served by kaldera-server at
// /chat. Embedding keeps the streaming chat logic in one place and avoids
// pulling a chat implementation into the React bundle.
export default function PlaygroundPage() {
  return (
    <Card title="模型对话" styles={{ body: { padding: 0, height: 'calc(100vh - 160px)' } }}>
      <iframe
        title="模型对话"
        src="/chat"
        style={{ border: 'none', width: '100%', height: '100%' }}
      />
    </Card>
  );
}
