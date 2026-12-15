import { Button, Card, Col, Input, Row, Skeleton, Tag, Alert } from 'antd';
import { RocketOutlined } from '@ant-design/icons';
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { fetchCatalog, CatalogModel } from '../api';

const GRADIENTS = [
  'linear-gradient(135deg,#6366f1,#38bdf8)',
  'linear-gradient(135deg,#8b5cf6,#ec4899)',
  'linear-gradient(135deg,#0ea5e9,#34d399)',
  'linear-gradient(135deg,#f59e0b,#f43f5e)',
];

export default function CatalogPage() {
  const [kw, setKw] = useState('');
  const [models, setModels] = useState<CatalogModel[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);
  const nav = useNavigate();

  useEffect(() => {
    fetchCatalog()
      .then((m) => { setModels(m); setLoading(false); })
      .catch((e) => { setErr(e.message); setLoading(false); });
  }, []);

  const list = models.filter((m) => m.name.toLowerCase().includes(kw.toLowerCase()));

  const formatSize = (n: number) => (n >= 1e9 ? `${(n / 1e9).toFixed(1)}B` : n >= 1e6 ? `${(n / 1e6).toFixed(0)}M` : `${n}`);
  const formatK = (n: number) => (n >= 1000 ? `${(n / 1000).toFixed(0)}K` : `${n}`);

  if (err) {
    return <Alert type="error" showIcon message="模型库加载失败" description={err} />;
  }

  return (
    <div>
      <Input.Search
        placeholder="搜索模型"
        allowClear
        style={{ maxWidth: 380, marginBottom: 20 }}
        onChange={(e) => setKw(e.target.value)}
      />
      <Row gutter={[18, 18]}>
        {loading
          ? [0, 1, 2].map((i) => (
              <Col xs={24} sm={12} lg={8} key={i}>
                <Card><Skeleton active paragraph={{ rows: 2 }} /></Card>
              </Col>
            ))
          : list.map((m, i) => (
              <Col xs={24} sm={12} lg={8} key={m.id}>
                <Card styles={{ body: { padding: 0 } }} style={{ overflow: 'hidden', height: '100%' }}>
                  <div style={{ height: 88, background: GRADIENTS[i % GRADIENTS.length], position: 'relative', display: 'flex', alignItems: 'flex-end', padding: '12px 16px' }}>
                    <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg,transparent,rgba(2,6,23,0.4))' }} />
                    <div style={{ position: 'relative', zIndex: 1 }}>
                      <div style={{ color: '#fff', fontWeight: 700, fontSize: 15, textShadow: '0 1px 4px rgba(0,0,0,0.3)', marginBottom: 4 }}>{m.name}</div>
                      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                        <Tag color="geekblue" style={{ margin: 0, background: 'rgba(255,255,255,0.18)', border: '1px solid rgba(255,255,255,0.25)', color: '#fff' }}>
                          {m.topology === 'MoE' && '⚙️ '}{m.topology}
                        </Tag>
                        <Tag color="purple" style={{ margin: 0, background: 'rgba(255,255,255,0.18)', border: '1px solid rgba(255,255,255,0.25)', color: '#fff' }}>
                          {m.attention}
                        </Tag>
                      </div>
                    </div>
                  </div>
                  <div style={{ padding: '14px 16px' }}>
                    <div style={{ marginBottom: 10, display: 'flex', gap: 6, flexWrap: 'wrap', alignItems: 'center' }}>
                      <Tag style={{ margin: 0 }}>{formatSize(m.arch.totalParams)}</Tag>
                      {m.hiddenSize > 0 && <Tag style={{ margin: 0, color: 'var(--kd-dim)' }}>d={formatSize(m.hiddenSize)}</Tag>}
                      {m.arch.numLayers > 0 && <Tag style={{ margin: 0, color: 'var(--kd-dim)' }}>{m.arch.numLayers}L</Tag>}
                      {m.contextLen > 0 && <Tag style={{ margin: 0, color: 'var(--kd-dim)' }}>ctx={formatK(m.contextLen)}</Tag>}
                    </div>
                    <p style={{ color: 'var(--kd-dim)', minHeight: 44, fontSize: 13, margin: 0 }}>{m.desc}</p>
                    <Button
                      type="primary"
                      icon={<RocketOutlined />}
                      block
                      style={{ marginTop: 14, background: 'linear-gradient(135deg,#6366f1,#38bdf8)', border: 'none', fontWeight: 600 }}
                      onClick={() => nav(`/deploy?model=${m.id}`)}
                    >
                      部署
                    </Button>
                  </div>
                </Card>
              </Col>
            ))}
      </Row>
    </div>
  );
}
