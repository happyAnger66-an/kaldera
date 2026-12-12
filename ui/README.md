# kaldera-ui

React + TypeScript + Vite + Ant Design。页面与交互设计见 [docs/design/05-ui.md](../docs/design/05-ui.md)。

## 当前状态（2026-12-12）

已完成 M3 骨架并通过 `npm run build`（tsc 类型检查 + vite 构建）：

- 模型目录：内置 4 个模型（Qwen3-0.6B / 8B / 32B / DeepSeek-V3 MLA 示例），支持搜索与跳转部署。
- 部署向导：三步（选模型与引擎 → 填 SLA → 评估与确认）。第 3 步对 TP∈{1,2,4,8} 并行调用
  `POST /api/v1/estimate`，展示每卡显存分解（权重/KV/开销/容量）与 fits 结论，附 InferenceDeployment
  YAML 预览。「一键部署」置灰，等待 M1 kaldera-controller。
- 资源总览 / 部署列表 / 路由 / 队列：占位空态，标注待接入的后端模块。

## 开发

```bash
npm install --registry=https://registry.npmmirror.com
npm run dev      # vite dev server，/api 代理到 127.0.0.1:8080
npm run build    # tsc --noEmit + vite build → ui/dist
```

## 与后端联调

```bash
make build
./bin/kaldera-server --addr :8080 --ui-dir ui/dist
# 打开 http://127.0.0.1:8080/ ，部署向导第 3 步会实时调用 /api/v1/estimate
```
