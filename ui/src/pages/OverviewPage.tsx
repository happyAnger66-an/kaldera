import { useEffect, useRef, useState } from 'react';
import { Alert, Card, Col, Progress, Row, Table } from 'antd';
import { clusterSnapshot, ClusterSnapshot } from '../api';

// Animated number that eases toward its target value.
function AnimatedNumber({ value }: { value: number }) {
  const [display, setDisplay] = useState(value);
  const prev = useRef(value);
  useEffect(() => {
    const from = prev.current;
    const to = value;
    prev.current = value;
    if (from === to) return;
    const start = performance.now();
    const dur = 600;
    let raf: number;
    const tick = (now: number) => {
      const p = Math.min(1, (now - start) / dur);
      const eased = 1 - Math.pow(1 - p, 3);
      setDisplay(Math.round(from + (to - from) * eased));
      if (p < 1) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [value]);
  return <span>{display}</span>;
}

// Sparkline renders the recent GPU utilization history as a smooth SVG area chart.
function Sparkline({ data }: { data: { t: number; usedPct: number }[] }) {
  if (data.length < 2) {
    return <div style={{ height: 90, display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--kd-faint)', fontSize: 12 }}>收集数据中…</div>;
  }
  const W = 100, H = 34;
  const max = 100;
  const pts = data.map((d, i) => [ (i / (data.length - 1)) * W, H - (d.usedPct / max) * H ] as const);
  const line = pts.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`).join(' ');
  const area = `${line} L${W},${H} L0,${H} Z`;
  return (
    <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" style={{ width: '100%', height: 90, display: 'block' }}>
      <defs>
        <linearGradient id="kdg" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#6366f1" stopOpacity="0.5" />
          <stop offset="100%" stopColor="#38bdf8" stopOpacity="0.02" />
        </linearGradient>
      </defs>
      <path d={area} fill="url(#kdg)" />
      <path d={line} fill="none" stroke="#6366f1" strokeWidth="1.6" vectorEffect="non-scaling-stroke" />
    </svg>
  );
}

function StatCard({ title, value, suffix, gradient, glow }: { title: string; value: number; suffix?: string; gradient: string; glow: string }) {
  return (
    <Card style={{ overflow: 'hidden', position: 'relative' }} styles={{ body: { padding: 20 } }}>
      <div style={{ position: 'absolute', top: -30, right: -30, width: 120, height: 120, borderRadius: '50%', background: glow, filter: 'blur(38px)', opacity: 0.55 }} />
      <div style={{ color: '#94a3b8', fontSize: 13, letterSpacing: 0.4 }}>{title}</div>
      <div style={{ marginTop: 8, display: 'flex', alignItems: 'baseline', gap: 6 }}>
        <span style={{ fontSize: 34, fontWeight: 800, background: gradient, WebkitBackgroundClip: 'text', backgroundClip: 'text', color: 'transparent', lineHeight: 1 }}>
          <AnimatedNumber value={value} />
        </span>
        {suffix && <span style={{ color: '#64748b', fontSize: 13 }}>{suffix}</span>}
      </div>
    </Card>
  );
}

export default function OverviewPage() {
  const [snap, setSnap] = useState<ClusterSnapshot | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    const load = () =>
      clusterSnapshot()
        .then((s) => { if (alive) { setSnap(s); setErr(null); } })
        .catch((e) => alive && setErr(e.message));
    load();
    const t = setInterval(load, 5000);
    return () => { alive = false; clearInterval(t); };
  }, []);

  if (err) {
    return (
      <Alert type="warning" showIcon message="集群快照不可用"
        description={<>{err}。请确认 kaldera-server 启动时带了 <code>--kubeconfig</code> 指向集群。</>} />
    );
  }
  if (!snap) return <Card loading />;

  const { totals } = snap;
  const usedPct = totals.total ? Math.round(((totals.training + totals.serving) / totals.total) * 100) : 0;

  return (
    <div>
      <Row gutter={[18, 18]}>
        <Col xs={12} lg={6}><StatCard title="GPU 总数" value={totals.total} suffix="卡" gradient="linear-gradient(90deg,#a5b4fc,#818cf8)" glow="rgba(99,102,241,0.5)" /></Col>
        <Col xs={12} lg={6}><StatCard title="训练占用" value={totals.training} suffix="卡" gradient="linear-gradient(90deg,#fcd34d,#fb923c)" glow="rgba(251,146,60,0.4)" /></Col>
        <Col xs={12} lg={6}><StatCard title="推理占用" value={totals.serving} suffix="卡" gradient="linear-gradient(90deg,#7dd3fc,#38bdf8)" glow="rgba(56,189,248,0.4)" /></Col>
        <Col xs={12} lg={6}><StatCard title="空闲" value={totals.free} suffix="卡" gradient="linear-gradient(90deg,#6ee7b7,#34d399)" glow="rgba(52,211,153,0.4)" /></Col>
      </Row>

      <Row gutter={[18, 18]} style={{ marginTop: 18 }}>
        <Col xs={24} lg={9}>
          <Card title="GPU 利用率" styles={{ body: { display: 'flex', flexDirection: 'column', alignItems: 'center', paddingTop: 26 } }}>
            <Progress
              type="dashboard"
              percent={usedPct}
              size={180}
              strokeColor={{ '0%': '#6366f1', '50%': '#38bdf8', '100%': '#34d399' }}
              trailColor="rgba(255,255,255,0.06)"
              format={(p) => (
                <div>
                  <div style={{ fontSize: 34, fontWeight: 800, color: '#f1f5f9' }}>{p}%</div>
                  <div style={{ fontSize: 12, color: '#64748b' }}>在用</div>
                </div>
              )}
            />
            <div style={{ display: 'flex', gap: 22, marginTop: 20, fontSize: 13 }}>
              <span><i style={{ color: '#fb923c' }}>●</i> 训练 {totals.training}</span>
              <span><i style={{ color: '#38bdf8' }}>●</i> 推理 {totals.serving}</span>
              <span><i style={{ color: '#34d399' }}>●</i> 空闲 {totals.free}</span>
            </div>
            <div style={{ width: '100%', marginTop: 18, borderTop: '1px solid var(--kd-divider)', paddingTop: 10 }}>
              <div style={{ fontSize: 12, color: 'var(--kd-faint)', marginBottom: 4 }}>最近 1 小时利用率</div>
              <Sparkline data={snap.history || []} />
            </div>
          </Card>
        </Col>
        <Col xs={24} lg={15}>
          <Card title="按卡型空闲分布" styles={{ body: { paddingTop: 22 } }}>
            {Object.keys(snap.freeByProduct).length === 0 && <span style={{ color: '#64748b' }}>无 GPU 节点</span>}
            {Object.entries(snap.freeByProduct).map(([p, free]) => {
              const totalFor = snap.nodes.filter((n) => n.product === p).reduce((a, n) => a + n.total, 0);
              const pct = totalFor ? Math.round((free / totalFor) * 100) : 0;
              return (
                <div key={p} style={{ marginBottom: 18 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6, fontSize: 13 }}>
                    <span style={{ color: '#cbd5e1', fontWeight: 600 }}>{p}</span>
                    <span style={{ color: '#64748b' }}>空闲 {free} / {totalFor}</span>
                  </div>
                  <Progress percent={pct} showInfo={false} strokeColor={{ from: '#6366f1', to: '#34d399' }} trailColor="rgba(255,255,255,0.06)" />
                </div>
              );
            })}
            <Card size="small" style={{ marginTop: 8, background: 'rgba(99,102,241,0.07)' }} styles={{ body: { padding: 12 } }}>
              <div style={{ fontSize: 12, color: '#94a3b8' }}>Volcano 队列</div>
              <div style={{ marginTop: 6, display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {snap.queues.map((q) => (
                  <span key={q.name} style={{ padding: '3px 12px', borderRadius: 999, fontSize: 12, background: 'rgba(56,189,248,0.12)', border: '1px solid rgba(56,189,248,0.3)', color: '#7dd3fc' }}>
                    {q.name} · 权重 {q.weight}
                  </span>
                ))}
              </div>
            </Card>
          </Card>
        </Col>
      </Row>

      <Row gutter={[18, 18]} style={{ marginTop: 18 }}>
        <Col span={24}>
          <Card title="节点 GPU 明细" size="small">
            <Table
              size="small"
              rowKey="name"
              pagination={false}
              dataSource={snap.nodes}
              columns={[
                { title: '节点', dataIndex: 'name', render: (v) => <span style={{ fontWeight: 600, color: '#e2e8f0' }}>{v}</span> },
                { title: '卡型', dataIndex: 'product' },
                { title: '总数', dataIndex: 'total', width: 80 },
                { title: '训练', dataIndex: 'training', width: 80, render: (v) => <span style={{ color: '#fb923c', fontWeight: 600 }}>{v}</span> },
                { title: '推理', dataIndex: 'serving', width: 80, render: (v) => <span style={{ color: '#38bdf8', fontWeight: 600 }}>{v}</span> },
                { title: '空闲', dataIndex: 'free', width: 80, render: (v) => <span style={{ color: '#34d399', fontWeight: 600 }}>{v}</span> },
                {
                  title: '占用', key: 'use', width: 200,
                  render: (_, n) => {
                    const pct = n.total ? Math.round(((n.training + n.serving) / n.total) * 100) : 0;
                    return <Progress percent={pct} size="small" showInfo={false} strokeColor={{ from: '#6366f1', to: '#38bdf8' }} trailColor="rgba(255,255,255,0.06)" />;
                  },
                },
              ]}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
