import { useEffect, useState } from 'react';
import { Alert, Badge, Button, Card, Empty, Skeleton, Table, Tag } from 'antd';
import { CommentOutlined, ReloadOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { DeploymentSummary, listDeployments } from '../api';

const phaseColor: Record<string, string> = {
  Ready: 'success', Deploying: 'processing', Acquiring: 'processing', Planning: 'processing',
  Pending: 'default', Degraded: 'warning', Failed: 'error',
};

export default function DeploymentsPage() {
  const [items, setItems] = useState<DeploymentSummary[] | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const nav = useNavigate();

  const load = () =>
    listDeployments()
      .then((d) => { setItems(d); setErr(null); })
      .catch((e) => setErr(e.message));

  useEffect(() => {
    load();
    const t = setInterval(load, 5000);
    return () => clearInterval(t);
  }, []);

  return (
    <Card
      title="部署"
      extra={<Button size="small" icon={<ReloadOutlined />} onClick={load}>刷新</Button>}
    >
      {err && <Alert type="warning" showIcon style={{ marginBottom: 16 }} message="无法读取部署" description={err} />}
      {items === null && !err ? (
        <Skeleton active paragraph={{ rows: 4 }} />
      ) : items && items.length === 0 ? (
        <Empty description={<>还没有部署。去 <Button type="link" onClick={() => nav('/deploy')}>部署向导</Button> 创建一个。</>} />
      ) : (
        <Table
          size="middle"
          rowKey={(r) => `${r.namespace}/${r.name}`}
          pagination={false}
          dataSource={items || []}
          columns={[
            { title: '名称', dataIndex: 'name', render: (v, r) => <div><div style={{ fontWeight: 600 }}>{v}</div><div style={{ fontSize: 12, color: 'var(--kd-faint)' }}>{r.namespace}</div></div> },
            { title: '模型', dataIndex: 'model' },
            { title: '引擎', dataIndex: 'engine', width: 90, render: (v) => <Tag>{v}</Tag> },
            {
              title: '状态', dataIndex: 'phase', width: 110,
              render: (v) => <Badge status={phaseColor[v] as never || 'default'} text={v || 'Unknown'} />,
            },
            {
              title: '副本', key: 'replicas', width: 100,
              render: (_, r) => (
                <span style={{ color: r.ready >= r.desired && r.desired > 0 ? '#34d399' : '#fb923c', fontWeight: 600 }}>
                  {r.ready}/{r.desired}
                </span>
              ),
            },
            { title: '运行时长', dataIndex: 'age', width: 110 },
            {
              title: '', key: 'op', width: 100,
              render: () => <Button type="link" size="small" icon={<CommentOutlined />} onClick={() => nav('/playground')}>对话</Button>,
            },
          ]}
        />
      )}
    </Card>
  );
}
