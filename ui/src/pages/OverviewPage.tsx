import { useEffect, useState } from 'react';
import { Alert, Card, Col, Progress, Row, Statistic, Table, Tag } from 'antd';
import { clusterSnapshot, ClusterSnapshot } from '../api';

export default function OverviewPage() {
  const [snap, setSnap] = useState<ClusterSnapshot | null>(null);
  const [err, setErr] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    const load = () =>
      clusterSnapshot()
        .then((s) => {
          if (alive) {
            setSnap(s);
            setErr(null);
          }
        })
        .catch((e) => alive && setErr(e.message));
    load();
    const t = setInterval(load, 5000);
    return () => {
      alive = false;
      clearInterval(t);
    };
  }, []);

  if (err) {
    return (
      <Alert
        type="warning"
        showIcon
        message="集群快照不可用"
        description={
          <>
            {err}。请确认 kaldera-server 启动时带了 <code>--kubeconfig</code> 指向 5000pro 集群。
          </>
        }
      />
    );
  }
  if (!snap) return <Card loading />;

  const { totals } = snap;
  const usedPct = totals.total ? Math.round(((totals.training + totals.serving) / totals.total) * 100) : 0;

  return (
    <div>
      <Row gutter={16}>
        <Col span={6}>
          <Card><Statistic title="GPU 总数" value={totals.total} suffix="卡" /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="训练占用" value={totals.training} valueStyle={{ color: '#fa8c16' }} suffix="卡" /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="推理占用" value={totals.serving} valueStyle={{ color: '#1677ff' }} suffix="卡" /></Card>
        </Col>
        <Col span={6}>
          <Card><Statistic title="空闲" value={totals.free} valueStyle={{ color: '#52c41a' }} suffix="卡" /></Card>
        </Col>
      </Row>

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={12}>
          <Card title="GPU 利用率">
            <Progress percent={usedPct} status="active" />
            <div style={{ color: '#64748b', fontSize: 12, marginTop: 8 }}>
              {totals.training + totals.serving} / {totals.total} 卡在用（训练 {totals.training} · 推理 {totals.serving}）
            </div>
          </Card>
        </Col>
        <Col span={12}>
          <Card title="按卡型空闲分布">
            {Object.keys(snap.freeByProduct).length === 0 && <Tag>无 GPU 节点</Tag>}
            {Object.entries(snap.freeByProduct).map(([p, free]) => (
              <Tag key={p} color="blue" style={{ marginBottom: 4 }}>
                {p}: 空闲 {free}
              </Tag>
            ))}
          </Card>
        </Col>
      </Row>

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={14}>
          <Card title="节点 GPU 明细" size="small">
            <Table
              size="small"
              rowKey="name"
              pagination={false}
              dataSource={snap.nodes}
              columns={[
                { title: '节点', dataIndex: 'name' },
                { title: '卡型', dataIndex: 'product' },
                { title: '总数', dataIndex: 'total', width: 70 },
                { title: '训练', dataIndex: 'training', width: 70, render: (v) => <span style={{ color: '#fa8c16' }}>{v}</span> },
                { title: '推理', dataIndex: 'serving', width: 70, render: (v) => <span style={{ color: '#1677ff' }}>{v}</span> },
                { title: '空闲', dataIndex: 'free', width: 70, render: (v) => <span style={{ color: '#52c41a' }}>{v}</span> },
              ]}
            />
          </Card>
        </Col>
        <Col span={10}>
          <Card title="Volcano 队列" size="small">
            <Table
              size="small"
              rowKey="name"
              pagination={false}
              dataSource={snap.queues}
              columns={[
                { title: '队列', dataIndex: 'name' },
                { title: '权重', dataIndex: 'weight', width: 80 },
              ]}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}
