import { Layout, Menu, Tag } from 'antd';
import { Link, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import OverviewPage from './pages/OverviewPage';
import CatalogPage from './pages/CatalogPage';
import DeployWizardPage from './pages/DeployWizardPage';
import DeploymentsPage from './pages/DeploymentsPage';
import RoutesPage from './pages/RoutesPage';
import QueuesPage from './pages/QueuesPage';
import PlaygroundPage from './pages/PlaygroundPage';

const { Header, Sider, Content } = Layout;

const items = [
  { key: '/overview', label: <Link to="/overview">资源总览</Link> },
  { key: '/catalog', label: <Link to="/catalog">模型目录</Link> },
  { key: '/deploy', label: <Link to="/deploy">部署向导</Link> },
  { key: '/playground', label: <Link to="/playground">对话</Link> },
  { key: '/deployments', label: <Link to="/deployments">部署列表</Link> },
  { key: '/routes', label: <Link to="/routes">路由</Link> },
  { key: '/queues', label: <Link to="/queues">队列</Link> },
];

export default function App() {
  const location = useLocation();
  const selected = items.find((i) => location.pathname.startsWith(i.key))?.key ?? '/overview';
  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        <span style={{ color: '#fff', fontWeight: 700, fontSize: 18 }}>Kaldera</span>
        <span style={{ color: '#94a3b8' }}>训推一体推理编排 · Volcano + Kthena</span>
        <Tag color="orange" style={{ marginLeft: 'auto' }}>M3 UI 骨架 · 仅评估接口已接通</Tag>
      </Header>
      <Layout>
        <Sider width={200} theme="light">
          <Menu mode="inline" selectedKeys={[selected]} items={items} style={{ height: '100%' }} />
        </Sider>
        <Content style={{ padding: 24, background: '#f5f7fb' }}>
          <Routes>
            <Route path="/" element={<Navigate to="/overview" replace />} />
            <Route path="/overview" element={<OverviewPage />} />
            <Route path="/catalog" element={<CatalogPage />} />
            <Route path="/deploy" element={<DeployWizardPage />} />
            <Route path="/playground" element={<PlaygroundPage />} />
            <Route path="/deployments" element={<DeploymentsPage />} />
            <Route path="/routes" element={<RoutesPage />} />
            <Route path="/queues" element={<QueuesPage />} />
          </Routes>
        </Content>
      </Layout>
    </Layout>
  );
}
