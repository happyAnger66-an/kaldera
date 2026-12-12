# kaldera-ui

React + TypeScript + Vite + Ant Design。页面与交互见 [docs/design/05-ui.md](../docs/design/05-ui.md)。

M3 初始化：

```bash
npm create vite@latest . -- --template react-ts
npm i antd @tanstack/react-query react-router-dom
```

部署向导的性能预览复用 `r-infra/llm-inference-calculator` 的 TS 核心（纯函数，与 UI 解耦）。
