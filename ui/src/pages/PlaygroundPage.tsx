import { useEffect, useRef, useState } from 'react';
import { Avatar, Button, Input, Select, Spin } from 'antd';
import { ClearOutlined, RobotOutlined, SendOutlined, UserOutlined } from '@ant-design/icons';
import { useTheme } from '../theme';

interface Msg { role: 'user' | 'assistant'; content: string }

interface ModelList { models: string[]; source?: string }

export default function PlaygroundPage() {
  const { mode } = useTheme();
  const dark = mode === 'dark';
  const [models, setModels] = useState<string[]>([]);
  const [model, setModel] = useState<string>('');
  const [messages, setMessages] = useState<Msg[]>([]);
  const [input, setInput] = useState('');
  const [busy, setBusy] = useState(false);
  const [streaming, setStreaming] = useState('');
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    fetch('/api/v1/chat/models')
      .then((r) => r.json())
      .then((d: ModelList) => {
        setModels(d.models || []);
        if (d.models && d.models.length) setModel(d.models[0]);
      })
      .catch(() => setModels([]));
  }, []);

  useEffect(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: 'smooth' });
  }, [messages, streaming]);

  const send = async () => {
    const text = input.trim();
    if (!text || !model || busy) return;
    const history = [...messages, { role: 'user' as const, content: text }];
    setMessages(history);
    setInput('');
    setBusy(true);
    setStreaming('');
    try {
      const resp = await fetch('/api/v1/chat/completions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ model, messages: history, stream: true, max_tokens: 1024 }),
      });
      if (!resp.ok) throw new Error(`${resp.status} ${await resp.text()}`);
      const reader = resp.body!.getReader();
      const dec = new TextDecoder();
      let acc = '';
      let buf = '';
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        buf += dec.decode(value, { stream: true });
        const lines = buf.split('\n');
        buf = lines.pop() || '';
        for (const ln of lines) {
          const s = ln.trim();
          if (!s.startsWith('data:')) continue;
          const payload = s.slice(5).trim();
          if (payload === '[DONE]') break;
          try {
            const j = JSON.parse(payload);
            const d = j.choices?.[0]?.delta;
            if (d?.content) {
              acc += d.content;
              setStreaming(acc);
            }
          } catch { /* partial chunk */ }
        }
      }
      setMessages([...history, { role: 'assistant', content: acc }]);
    } catch (e) {
      setMessages([...history, { role: 'assistant', content: `⚠️ ${(e as Error).message}` }]);
    }
    setStreaming('');
    setBusy(false);
  };

  const bubble = (m: Msg, i: number) => {
    const isUser = m.role === 'user';
    return (
      <div key={i} style={{ display: 'flex', gap: 12, flexDirection: isUser ? 'row-reverse' : 'row', marginBottom: 20, animation: 'kd-fade 0.3s ease' }}>
        <Avatar
          size={34}
          icon={isUser ? <UserOutlined /> : <RobotOutlined />}
          style={{
            flexShrink: 0,
            background: isUser ? 'linear-gradient(135deg,#6366f1,#38bdf8)' : 'var(--kd-card)',
            border: isUser ? 'none' : '1px solid var(--kd-card-border)',
            color: isUser ? '#fff' : '#6366f1',
            boxShadow: isUser ? '0 4px 14px rgba(99,102,241,0.4)' : 'none',
          }}
        />
        <div style={{
          maxWidth: '78%', padding: '12px 16px', fontSize: 14, lineHeight: 1.65,
          whiteSpace: 'pre-wrap', wordBreak: 'break-word',
          borderRadius: isUser ? '16px 16px 4px 16px' : '16px 16px 16px 4px',
          background: isUser ? 'linear-gradient(135deg,#6366f1,#7c8cf8)' : 'var(--kd-card)',
          color: isUser ? '#fff' : 'var(--kd-text)',
          border: isUser ? 'none' : '1px solid var(--kd-card-border)',
          boxShadow: isUser ? '0 6px 20px rgba(99,102,241,0.35)' : 'var(--kd-shadow)',
        }}>
          {m.content}
        </div>
      </div>
    );
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: 'calc(100vh - 132px)', maxWidth: 920, margin: '0 auto' }}>
      {/* header bar */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16 }}>
        <Select
          value={model || undefined}
          placeholder="选择模型"
          onChange={setModel}
          style={{ minWidth: 240 }}
          options={models.map((m) => ({ value: m, label: m }))}
          notFoundContent={models.length ? null : <Spin size="small" />}
        />
        <span style={{ fontSize: 12, color: 'var(--kd-faint)' }}>
          {models.length ? `${models.length} 个可对话模型 · 经 Kthena router` : '未发现模型'}
        </span>
        <Button
          icon={<ClearOutlined />}
          size="small"
          style={{ marginLeft: 'auto' }}
          onClick={() => setMessages([])}
          disabled={!messages.length}
        >
          清空
        </Button>
      </div>

      {/* messages */}
      <div ref={scrollRef} style={{
        flex: 1, overflowY: 'auto', padding: '20px 22px', borderRadius: 16,
        background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', backdropFilter: 'blur(10px)',
      }}>
        {messages.length === 0 && !streaming ? (
          <div style={{ height: '100%', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', color: 'var(--kd-faint)', gap: 12 }}>
            <div style={{
              width: 64, height: 64, borderRadius: 18, display: 'flex', alignItems: 'center', justifyContent: 'center',
              background: 'linear-gradient(135deg,rgba(99,102,241,0.2),rgba(56,189,248,0.15))', fontSize: 28,
            }}>💬</div>
            <div style={{ fontSize: 15, color: 'var(--kd-dim)' }}>从 Kaldera 部署的模型开始对话</div>
            <div style={{ fontSize: 12 }}>选择上方模型，输入消息，回车发送</div>
          </div>
        ) : (
          <>
            {messages.map(bubble)}
            {streaming && (
              <div style={{ display: 'flex', gap: 12, marginBottom: 20 }}>
                <Avatar size={34} icon={<RobotOutlined />} style={{ flexShrink: 0, background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', color: '#6366f1' }} />
                <div style={{
                  maxWidth: '78%', padding: '12px 16px', fontSize: 14, lineHeight: 1.65, whiteSpace: 'pre-wrap', wordBreak: 'break-word',
                  borderRadius: '16px 16px 16px 4px', background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', color: 'var(--kd-text)',
                }}>
                  {streaming}
                  <span style={{ display: 'inline-block', width: 8, height: 16, marginLeft: 2, background: '#6366f1', verticalAlign: 'text-bottom', animation: 'kd-pulse 1s infinite' }} />
                </div>
              </div>
            )}
            {busy && !streaming && (
              <div style={{ display: 'flex', gap: 12, alignItems: 'center', color: 'var(--kd-faint)', fontSize: 13 }}>
                <Avatar size={34} icon={<RobotOutlined />} style={{ background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', color: '#6366f1' }} />
                <Spin size="small" /> <span style={{ marginLeft: 8 }}>思考中…</span>
              </div>
            )}
          </>
        )}
      </div>

      {/* input */}
      <div style={{ display: 'flex', gap: 10, marginTop: 16 }}>
        <Input.TextArea
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault();
              send();
            }
          }}
          placeholder="输入消息，Enter 发送，Shift+Enter 换行…"
          autoSize={{ minRows: 1, maxRows: 5 }}
          disabled={!model}
          style={{
            borderRadius: 12, padding: '12px 14px', fontSize: 14, resize: 'none',
            background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', color: 'var(--kd-text)',
          }}
        />
        <Button
          type="primary"
          icon={<SendOutlined />}
          onClick={send}
          loading={busy}
          disabled={!input.trim() || !model}
          style={{
            height: 'auto', minWidth: 88, borderRadius: 12, fontWeight: 600,
            background: 'linear-gradient(135deg,#6366f1,#38bdf8)', border: 'none',
            boxShadow: '0 6px 18px rgba(99,102,241,0.4)',
          }}
        >
          发送
        </Button>
      </div>
      <div style={{ textAlign: 'center', fontSize: 11, color: 'var(--kd-faint)', marginTop: 8 }}>
        {dark ? '深色' : '浅色'}模式 · 模型由 Volcano 调度、Kthena 编排
      </div>
    </div>
  );
}
