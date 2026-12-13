import { createContext, useContext, useEffect, useState, ReactNode } from 'react';
import { ConfigProvider, theme as antdTheme } from 'antd';
import zhCN from 'antd/locale/zh_CN';

export type Mode = 'dark' | 'light';

const ThemeCtx = createContext<{ mode: Mode; toggle: () => void }>({ mode: 'dark', toggle: () => {} });

export const useTheme = () => useContext(ThemeCtx);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setMode] = useState<Mode>(() => (localStorage.getItem('kaldera-theme') as Mode) || 'dark');

  useEffect(() => {
    localStorage.setItem('kaldera-theme', mode);
    document.documentElement.setAttribute('data-theme', mode);
    document.documentElement.style.colorScheme = mode;
  }, [mode]);

  const toggle = () => setMode((m) => (m === 'dark' ? 'light' : 'dark'));
  const dark = mode === 'dark';

  return (
    <ThemeCtx.Provider value={{ mode, toggle }}>
      <ConfigProvider
        locale={zhCN}
        theme={{
          algorithm: dark ? antdTheme.darkAlgorithm : antdTheme.defaultAlgorithm,
          token: {
            colorPrimary: '#6366f1',
            colorInfo: dark ? '#38bdf8' : '#0ea5e9',
            colorBgBase: dark ? '#0a0e1a' : '#f4f6fb',
            colorBgContainer: dark ? '#111827' : '#ffffff',
            colorBgElevated: dark ? '#1a2236' : '#ffffff',
            colorBorder: dark ? 'rgba(255,255,255,0.08)' : 'rgba(15,23,42,0.08)',
            colorBorderSecondary: dark ? 'rgba(255,255,255,0.05)' : 'rgba(15,23,42,0.05)',
            colorText: dark ? '#e6ebf5' : '#1e293b',
            colorTextSecondary: dark ? '#94a3b8' : '#64748b',
            borderRadius: 12,
            fontFamily: "'Inter',system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif",
          },
        }}
      >
        {children}
      </ConfigProvider>
    </ThemeCtx.Provider>
  );
}
