import { useEffect, useRef, useState } from 'react';
import { Avatar, Button, Input, Select, Spin, Tooltip, Segmented } from 'antd';
import { ClearOutlined, LinkOutlined, RobotOutlined, SendOutlined, UserOutlined } from '@ant-design/icons';
import { useTheme } from '../theme';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import 'katex/dist/katex.min.css';

interface Msg { role: 'user' | 'assistant'; content: string }

interface ModelList {
  models?: string[];           // Kaldera proxy format
  data?: { id: string }[];     // OpenAI standard format
  source?: string;
}

const DEFAULT_ENDPOINT = ''; // empty means use local proxy

export default function PlaygroundPage() {
  const { mode } = useTheme();
  const dark = mode === 'dark';
  const [endpoint, setEndpoint] = useState(() => localStorage.getItem('kaldera-chat-endpoint') || DEFAULT_ENDPOINT);
  const [renderMd, setRenderMd] = useState(() => localStorage.getItem('kaldera-chat-md') !== 'false');
  const [models, setModels] = useState<string[]>([]);
  const [model, setModel] = useState<string>('');
  const [messages, setMessages] = useState<Msg[]>([]);
  const [input, setInput] = useState('');
  const [busy, setBusy] = useState(false);
  const [streaming, setStreaming] = useState('');
  const [loadingModels, setLoadingModels] = useState(false);
  const scrollRef = useRef<HTMLDivElement>(null);

  // Always use the local proxy; the endpoint is passed via header so the
  // browser never talks to an external origin directly (avoids CORS).
  const apiBase = '/api/v1/chat';

  useEffect(() => {
    localStorage.setItem('kaldera-chat-endpoint', endpoint);
    setLoadingModels(true);
    const headers: Record<string, string> = {};
    if (endpoint.trim()) headers['X-Chat-Endpoint'] = endpoint.trim();
    fetch(`${apiBase}/models`, { headers })
      .then((r) => r.json())
      .then((d: ModelList) => {
        // Handle both Kaldera proxy format {models: [...]} and OpenAI format {data: [{id}]}
        const list = d.models || (d.data || []).map((m) => m.id);
        setModels(list);
        if (list.length) setModel(list[0]);
        setLoadingModels(false);
      })
      .catch(() => { setModels([]); setLoadingModels(false); });
  }, [endpoint]);

  useEffect(() => {
    localStorage.setItem('kaldera-chat-md', String(renderMd));
  }, [renderMd]);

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
      const headers: Record<string, string> = { 'Content-Type': 'application/json' };
      if (endpoint.trim()) headers['X-Chat-Endpoint'] = endpoint.trim();
      const resp = await fetch(`${apiBase}/completions`, {
        method: 'POST',
        headers,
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

  const renderContent = (text: string) => {
    if (!renderMd) return <span style={{ whiteSpace: 'pre-wrap' }}>{text}</span>;
    return (
      <div className="md-body" style={{ fontSize: 14, lineHeight: 1.65 }}>
        <ReactMarkdown
          remarkPlugins={[remarkGfm, remarkMath]}
          rehypePlugins={[rehypeKatex]}
          components={{
            p: ({ children }) => <p style={{ margin: '0 0 8px' }}>{children}</p>,
            h1: ({ children }) => <h3 style={{ margin: '16px 0 8px', fontSize: 18, fontWeight: 700 }}>{children}</h3>,
            h2: ({ children }) => <h4 style={{ margin: '14px 0 6px', fontSize: 16, fontWeight: 600 }}>{children}</h4>,
            h3: ({ children }) => <h5 style={{ margin: '12px 0 4px', fontSize: 14, fontWeight: 600 }}>{children}</h5>,
            ul: ({ children }) => <ul style={{ margin: '4px 0', paddingLeft: 20 }}>{children}</ul>,
            ol: ({ children }) => <ol style={{ margin: '4px 0', paddingLeft: 20 }}>{children}</ol>,
            li: ({ children }) => <li style={{ margin: '2px 0' }}>{children}</li>,
            code: ({ children, className }) => {
              const isBlock = className?.includes('language-');
              return isBlock ? (
                <pre style={{
                  background: dark ? '#0f172a' : '#f1f5f9', padding: 12, borderRadius: 8,
                  overflowX: 'auto', fontSize: 13, margin: '8px 0',
                }}><code>{children}</code></pre>
              ) : (
                <code style={{
                  background: dark ? 'rgba(99,102,241,0.15)' : 'rgba(99,102,241,0.1)',
                  padding: '2px 6px', borderRadius: 4, fontSize: 13,
                }}>{children}</code>
              );
            },
            pre: ({ children }) => <>{children}</>,
            blockquote: ({ children }) => (
              <blockquote style={{
                borderLeft: '3px solid var(--kd-accent)', margin: '8px 0', padding: '4px 12px',
                color: 'var(--kd-dim)', background: dark ? 'rgba(99,102,241,0.06)' : 'rgba(99,102,241,0.04)',
              }}>{children}</blockquote>
            ),
            table: ({ children }) => (
              <div style={{ overflowX: 'auto', margin: '8px 0' }}>
                <table style={{ borderCollapse: 'collapse', width: '100%', fontSize: 13 }}>{children}</table>
              </div>
            ),
            th: ({ children }) => (
              <th style={{ border: '1px solid var(--kd-border)', padding: '6px 10px', background: dark ? 'rgba(99,102,241,0.1)' : 'rgba(99,102,241,0.05)', fontWeight: 600 }}>{children}</th>
            ),
            td: ({ children }) => (
              <td style={{ border: '1px solid var(--kd-border)', padding: '6px 10px' }}>{children}</td>
            ),
          }}
        >
          {text}
        </ReactMarkdown>
      </div>
    );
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
          maxWidth: '78%', padding: '12px 16px',
          borderRadius: isUser ? '16px 16px 4px 16px' : '16px 16px 16px 4px',
          background: isUser ? 'linear-gradient(135deg,#6366f1,#7c8cf8)' : 'var(--kd-card)',
          color: isUser ? '#fff' : 'var(--kd-text)',
          border: isUser ? 'none' : '1px solid var(--kd-card-border)',
          boxShadow: isUser ? '0 6px 20px rgba(99,102,241,0.35)' : 'var(--kd-shadow)',
          wordBreak: 'break-word',
        }}>
          {renderContent(m.content)}
        </div>
      </div>
    );
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: 'calc(100vh - 132px)', maxWidth: 920, margin: '0 auto' }}>
      {/* header bar */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16, flexWrap: 'wrap' }}>
        <Tooltip title="推理 API 地址，留空使用本集群代理">
          <Input
            prefix={<LinkOutlined />}
            placeholder="Endpoint (默认: 本集群)"
            value={endpoint}
            onChange={(e) => setEndpoint(e.target.value)}
            style={{ width: 280, fontSize: 12 }}
            allowClear
          />
        </Tooltip>
        <Select
          value={model || undefined}
          placeholder="选择模型"
          onChange={setModel}
          loading={loadingModels}
          style={{ minWidth: 220 }}
          options={models.map((m) => ({ value: m, label: m }))}
          notFoundContent={loadingModels ? <Spin size="small" /> : '无模型'}
        />
        <span style={{ fontSize: 12, color: 'var(--kd-faint)' }}>
          {endpoint ? '自定义端点' : models.length ? `${models.length} 个模型` : '未发现模型'}
        </span>
        <Tooltip title="Markdown 渲染">
          <Segmented
            size="small"
            options={[
              { label: 'MD', value: 'md' },
              { label: '文本', value: 'text' },
            ]}
            value={renderMd ? 'md' : 'text'}
            onChange={(v) => setRenderMd(v === 'md')}
          />
        </Tooltip>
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
                  maxWidth: '78%', padding: '12px 16px',
                  borderRadius: '16px 16px 16px 4px', background: 'var(--kd-card)', border: '1px solid var(--kd-card-border)', color: 'var(--kd-text)',
                  wordBreak: 'break-word',
                }}>
                  {renderContent(streaming)}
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
        {dark ? '深色' : '浅色'}模式 · Markdown {renderMd ? '开' : '关'} · 模型由 Volcano 调度、Kthena 编排
      </div>
    </div>
  );
}
