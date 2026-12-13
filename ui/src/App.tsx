import { Layout, Menu, Tag, ConfigProvider, theme } from 'antd';
import {
  AppstoreOutlined,
  BarChartOutlined,
  CloudServerOutlined,
  CommentOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
  RocketOutlined,
  SendOutlined,
} from '@ant-design/icons';
import { Link, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import OverviewPage from './pages/OverviewPage';
import CatalogPage from './pages/CatalogPage';
import DeployWizardPage from './pages/DeployWizardPage';
import DeploymentsPage from './pages/DeploymentsPage';
import RoutesPage from './pages/RoutesPage';
import QueuesPage from './pages/QueuesPage';
import PlaygroundPage from './pages/PlaygroundPage';

const { Header, Sider, Content } = Layout;

const groups = [
  {
    key: 'models',
    label: '模型',
    children: [
      { key: '/catalog', label: <Link to="/catalog">模型目录</Link>, icon: <AppstoreOutlined /> },
      { key: '/deploy', label: <Link to="/deploy">部署向导</Link>, icon: <RocketOutlined /> },
      { key: '/deployments', label: <Link to="/deployments">部署</Link>, icon: <DeploymentUnitOutlined /> },
      { key: '/routes', label: <Link to="/routes">路由</Link>, icon: <SendOutlined /> },
      { key: '/playground', label: <Link to="/playground">对话</Link>, icon: <CommentOutlined /> },
    ],
  },
  {
    key: 'resources',
    label: '资源',
    children: [
      { key: '/overview', label: <Link to="/overview">资源总览</Link>, icon: <CloudServerOutlined /> },
      { key: '/queues', label: <Link to="/queues">队列</Link>, icon: <DatabaseOutlined /> },
    ],
  },
  {
    key: 'monitor',
    label: '监控',
    children: [{ key: '/monitoring', label: <Link to="/monitoring">监控</Link>, icon: <BarChartOutlined /> }],
  },
];

const allItems = groups.flatMap((g) => g.children);

export default function App() {
  const location = useLocation();
  const selected = allItems.find((i) => location.pathname.startsWith(i.key))?.key ?? '/overview';
  return (
    <ConfigProvider
      theme={{
        algorithm: theme.darkAlgorithm,
        token: {
          colorPrimary: '#6366f1',
          colorInfo: '#38bdf8',
          colorBgBase: '#0a0e1a',
          colorBgContainer: '#111827',
          colorBgElevated: '#1a2236',
          colorBorder: 'rgba(255,255,255,0.08)',
          colorBorderSecondary: 'rgba(255,255,255,0.05)',
          borderRadius: 12,
          fontFamily: "'Inter',system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif",
        },
      }}
    >
      <Layout style={{ minHeight: '100vh', background: 'radial-gradient(1200px 600px at 80% -10%, rgba(99,102,241,0.15), transparent), radial-gradient(900px 500px at 10% 110%, rgba(56,189,248,0.10), transparent), #0a0e1a' }}>
        <Header style={{
          display: 'flex', alignItems: 'center', gap: 14, height: 60, paddingInline: 22,
          background: 'rgba(17,24,39,0.6)', backdropFilter: 'blur(12px)',
          borderBottom: '1px solid rgba(255,255,255,0.07)', position: 'sticky', top: 0, zIndex: 20,
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <div style={{
              width: 30, height: 30, borderRadius: 9,
              background: 'linear-gradient(135deg,#6366f1,#38bdf8)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              fontWeight: 800, color: '#fff', fontSize: 15, boxShadow: '0 0 18px rgba(99,102,241,0.55)',
            }}>K</div>
            <span style={{ color: '#f1f5f9', fontWeight: 700, fontSize: 17, letterSpacing: 0.3 }}>Kaldera</span>
            <span style={{ color: '#64748b', fontSize: 12, marginTop: 2 }}>训推一体推理编排</span>
          </div>
          <Tag style={{
            marginLeft: 'auto', borderRadius: 999, padding: '2px 12px', fontSize: 12,
            background: 'rgba(56,189,248,0.12)', border: '1px solid rgba(56,189,248,0.35)', color: '#7dd3fc',
          }}>
            <span className="kd-dot" /> 集群已连接 · 实时
          </Tag>
        </Header>
        <Layout>
          <Sider width={216} theme="dark" style={{
            background: 'rgba(13,18,32,0.7)', backdropFilter: 'blur(10px)',
            borderRight: '1px solid rgba(255,255,255,0.06)',
          }}>
            <Menu
              mode="inline"
              theme="dark"
              selectedKeys={[selected]}
              defaultOpenKeys={groups.map((g) => g.key)}
              items={groups}
              style={{ background: 'transparent', border: 'none', padding: '8px 10px' }}
            />
          </Sider>
          <Content className="kd-content" style={{ padding: 26, overflow: 'auto' }}>
            <Routes>
              <Route path="/" element={<Navigate to="/overview" replace />} />
              <Route path="/overview" element={<OverviewPage />} />
              <Route path="/catalog" element={<CatalogPage />} />
              <Route path="/deploy" element={<DeployWizardPage />} />
              <Route path="/deployments" element={<DeploymentsPage />} />
              <Route path="/routes" element={<RoutesPage />} />
              <Route path="/queues" element={<QueuesPage />} />
              <Route path="/playground" element={<PlaygroundPage />} />
              <Route path="/monitoring" element={<OverviewPage />} />
            </Routes>
          </Content>
        </Layout>
      </Layout>
    </ConfigProvider>
  );
}
