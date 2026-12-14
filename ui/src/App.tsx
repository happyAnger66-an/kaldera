import { Layout, Menu, Tag } from 'antd';
import {
  AppstoreOutlined,
  BarChartOutlined,
  CloudServerOutlined,
  CommentOutlined,
  DatabaseOutlined,
  DeploymentUnitOutlined,
  MoonOutlined,
  SendOutlined,
  SunOutlined,
} from '@ant-design/icons';
import { Link, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import { ThemeProvider, useTheme } from './theme';
import OverviewPage from './pages/OverviewPage';
import CatalogPage from './pages/CatalogPage';
import DeployWizardPage from './pages/DeployWizardPage';
import DeploymentsPage from './pages/DeploymentsPage';
import RoutesPage from './pages/RoutesPage';
import QueuesPage from './pages/QueuesPage';
import PlaygroundPage from './pages/PlaygroundPage';
import ArchitecturePage from './pages/ArchitecturePage';

const { Header, Sider, Content } = Layout;

// 侧边栏分组：对话独立为一级入口（对齐 gpustack 的 Playground），
// 模型相关的目录 / 部署向导 / 部署 / 路由归入「模型服务」，
// 资源总览与队列归入「资源」，监控独立。
const topLevel = [
  { key: '/playground', label: <Link to="/playground">对话</Link>, icon: <CommentOutlined /> },
];

const groups = [
  {
    key: 'serving',
    label: '模型服务',
    children: [
      { key: '/catalog', label: <Link to="/catalog">模型库</Link>, icon: <AppstoreOutlined /> },
      { key: '/deployments', label: <Link to="/deployments">部署</Link>, icon: <DeploymentUnitOutlined /> },
      { key: '/routes', label: <Link to="/routes">路由</Link>, icon: <SendOutlined /> },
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
      { key: '/architecture', label: <Link to="/architecture">架构</Link>, icon: <BarChartOutlined /> },
    ],
  },
];

const allItems = [...topLevel, ...groups.flatMap((g) => g.children)];

function Shell() {
  const location = useLocation();
  const { mode, toggle } = useTheme();
  const selected = allItems.find((i) => location.pathname.startsWith(i.key))?.key ?? '/overview';
  const dark = mode === 'dark';

  return (
    <Layout style={{ minHeight: '100vh', background: 'var(--kd-bg)' }}>
      <Header style={{
        display: 'flex', alignItems: 'center', gap: 14, height: 60, paddingInline: 22,
        background: 'var(--kd-header-bg)', backdropFilter: 'blur(12px)',
        borderBottom: '1px solid var(--kd-divider)', position: 'sticky', top: 0, zIndex: 20,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div style={{
            width: 30, height: 30, borderRadius: 9,
            background: 'linear-gradient(135deg,#6366f1,#38bdf8)',
            display: 'flex', alignItems: 'center', justifyContent: 'center',
            fontWeight: 800, color: '#fff', fontSize: 15, boxShadow: '0 0 18px rgba(99,102,241,0.55)',
          }}>K</div>
          <span style={{ color: 'var(--kd-text)', fontWeight: 700, fontSize: 17, letterSpacing: 0.3 }}>Kaldera</span>
          <span style={{ color: 'var(--kd-faint)', fontSize: 12, marginTop: 2 }}>训推一体推理编排</span>
        </div>
        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 12 }}>
          <Tag style={{
            margin: 0, borderRadius: 999, padding: '2px 12px', fontSize: 12,
            background: 'var(--kd-tag-live-bg)', border: '1px solid var(--kd-tag-live-border)', color: 'var(--kd-tag-live-text)',
          }}>
            <span className="kd-dot" /> 集群已连接 · 实时
          </Tag>
          <button className="kd-theme-toggle" onClick={toggle} title={dark ? '切换到浅色' : '切换到深色'}>
            {dark ? <SunOutlined /> : <MoonOutlined />}
          </button>
        </div>
      </Header>
      <Layout>
        <Sider width={216} theme={dark ? 'dark' : 'light'} style={{
          background: 'var(--kd-sider-bg)', backdropFilter: 'blur(10px)',
          borderRight: '1px solid var(--kd-divider)',
        }}>
          <Menu
            mode="inline"
            theme={dark ? 'dark' : 'light'}
            selectedKeys={[selected]}
            defaultOpenKeys={groups.map((g) => g.key)}
            items={[...topLevel, ...groups]}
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
            <Route path="/architecture" element={<ArchitecturePage />} />
          </Routes>
        </Content>
      </Layout>
    </Layout>
  );
}

export default function App() {
  return (
    <ThemeProvider>
      <Shell />
    </ThemeProvider>
  );
}