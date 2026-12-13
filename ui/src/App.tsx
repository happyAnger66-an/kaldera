import { Layout, Menu, Tag } from 'antd';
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

// Grouped sidebar, modeled on GPUStack: 模型 (catalog/deployments/routes/playground),
// 资源 (overview/queues), 监控 (monitor).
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
    children: [
      { key: '/monitoring', label: <Link to="/monitoring">监控</Link>, icon: <BarChartOutlined /> },
    ],
  },
];

// Flatten group children for selected-key lookup.
const allItems = groups.flatMap((g) => g.children);

export default function App() {
  const location = useLocation();
  const selected = allItems.find((i) => location.pathname.startsWith(i.key))?.key ?? '/overview';
  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        <span style={{ color: '#fff', fontWeight: 700, fontSize: 18 }}>Kaldera</span>
        <span style={{ color: '#94a3b8' }}>训推一体推理编排 · Volcano + Kthena</span>
        <Tag color="green" style={{ marginLeft: 'auto' }}>已接入集群 · 资源总览 / 对话可用</Tag>
      </Header>
      <Layout>
        <Sider width={208} theme="light">
          <Menu
            mode="inline"
            selectedKeys={[selected]}
            defaultOpenKeys={groups.map((g) => g.key)}
            items={groups}
            style={{ height: '100%' }}
          />
        </Sider>
        <Content style={{ padding: 24, background: '#f5f7fb' }}>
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
  );
}
