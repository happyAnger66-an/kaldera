import { useEffect, useState } from 'react';
import { Alert, Badge, Button, Card, Empty, Skeleton, Table, Tag, Tooltip } from 'antd';
import { CommentOutlined, ReloadOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { DeploymentSummary, listDeployments } from '../api';

const phaseColor: Record<string, string> = {
  Ready: 'success', Deploying: 'processing', Acquiring: 'processing', Planning: 'processing',
  Pending: 'warning', Degraded: 'warning', Failed: 'error', '': 'warning',
};

const phaseText: Record<string, string> = {
  Ready: 'Ready', Deploying: '部署中', Acquiring: '申请资源', Planning: '规划中',
  Pending: '等待中', Degraded: '降级', Failed: '失败', '': '等待中',
};

// Humanize Go duration strings like "7.201403283s" or "41h31m13.201399528s"
function humanAge(s: string): string {
  if (!s) return '-';
  const m = s.match(/(?:(\d+)h)?(?:(\d+)m)?(?:([\d.]+)s)?/);
  if (!m) return s;
  const h = parseInt(m[1] || '0');
  const min = parseInt(m[2] || '0');
  const sec = Math.floor(parseFloat(m[3] || '0'));
  if (h > 0) return `${h}小时${min}分`;
  if (min > 0) return `${min}分${sec}秒`;
  return `${sec}秒`;
}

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
    const t = setInterval(load, 3000); // 3s for responsive updates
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
        <Empty description={<>还没有部署。去 <Button type="link" onClick={() => nav('/catalog')}>模型库</Button> 创建一个。</>} />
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
              render: (v) => {
                const text = phaseText[v] || v || '等待中';
                const status = phaseColor[v] || 'default';
                return (
                  <Tooltip title={v === 'Failed' ? '查看 controller 日志获取详情' : undefined}>
                    <Badge status={status as never} text={text} />
                  </Tooltip>
                );
              },
            },
            {
              title: '副本', key: 'replicas', width: 100,
              render: (_, r) => (
                <span style={{ color: r.ready >= r.desired && r.desired > 0 ? '#34d399' : '#fb923c', fontWeight: 600 }}>
                  {r.ready}/{r.desired}
                </span>
              ),
            },
            { title: '运行时长', dataIndex: 'age', width: 110, render: (v) => humanAge(v) },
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
