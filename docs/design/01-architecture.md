# 01 整体架构

## 1. 组件图

```mermaid
flowchart TB
  user[算法 / 业务用户] --> ui[Kaldera UI<br/>React + Ant Design]
  ui --> server[kaldera-server<br/>REST API · 目录 · 评估 · 鉴权]
  client[调用方 OpenAI 兼容 API] --> router[Kthena Router]

  server --> planner[Planner<br/>显存估算 · 并行方案 · 拓扑/容量评估]
  planner --> snapshot[Cluster Snapshot<br/>Node/GPU · HyperNode · Queue · Pod]
  server -- 创建/更新 --> idcr[(InferenceDeployment CR)]

  subgraph ctrl[kaldera-controller]
    acq[Acquirer<br/>占位 PodGroup 申请/交接]
    dep[Deployer<br/>生成 Kthena CR]
    route[Router Binder<br/>ModelServer/ModelRoute]
  end
  idcr --> ctrl
  acq --> volcano[Volcano Scheduler<br/>Queue · gang · HyperNode · reclaim/preempt]
  dep --> kthena[Kthena Controller<br/>ModelServing → PodGroup/Pods]
  kthena --> volcano
  route --> router
  volcano --> pool[(统一 GPU 资源池<br/>训练 + 推理)]
  training[训练作业 VCJob/PyTorchJob] --> volcano

  prom[Prometheus] --> grafana[Grafana]
  router -. metrics .-> prom
  pool -. DCGM/引擎 metrics .-> prom
  server -- PromQL --> prom
```

## 2. 组件职责

| 组件 | 职责 | 不做什么 |
| --- | --- | --- |
| **kaldera-ui** | 模型目录、部署向导（含评估结果）、部署列表/详情、路由管理、资源总览、指标面板 | 不直连 K8s |
| **kaldera-server** | REST API、模型目录存储、调用 Planner、写 InferenceDeployment CR、聚合状态与指标、鉴权与审计 | 不直接建 Pod |
| **Planner**（server 内的库） | 读 config.json 估显存；枚举 TP/PP/PD；匹配卡型和拓扑；对照队列余量和可回收量给出方案与代价 | 不做真实调度决策，Volcano 说了算 |
| **Cluster Snapshot** | informer 缓存：Node（GPU 型号、数量、NVLink 域标签）、Pod 已分配、HyperNode 树、Volcano Queue 状态 | — |
| **kaldera-controller** | InferenceDeployment 状态机：Planning → Acquiring → Deploying → Routing → Ready；缩容 / 删除 / 失败回滚 | 不改 Kthena / Volcano 代码 |
| **Kthena** | ModelServing 编排（ServingGroup / Role / gang / 拓扑）、Router、Autoscaler | — |
| **Volcano** | 队列配额、gang、拓扑、抢占与回收 | — |

## 3. 技术选型

| 部分 | 选型 | 理由 |
| --- | --- | --- |
| 后端语言 | Go 1.26（k8s.io/apimachinery v0.37 要求） | 与 Kthena / Volcano 同栈，直接用其 client-go 与类型 |
| 控制器框架 | controller-runtime + kubebuilder 标记 | 社区标准；CRD / webhook 生成 |
| API | REST（JSON），OpenAPI 描述 | UI 与脚本共用；后续可加 CLI |
| 存储 | K8s CR 作为部署真相源；PostgreSQL 存目录、用户、审计（MVP 可用 SQLite） | 部署状态不双写，目录与用户数据不适合放 etcd |
| 前端 | React + TypeScript + Vite + Ant Design | 与 GPUStack UI 同类组件库，交互可直接借鉴 |
| 性能预估 | 复用 `llm-inference-calculator` 的 TS 纯函数做前端预览；后端 Go 实现权威显存估算 | 前端即时反馈，后端结果用于申请 |
| 观测 | Prometheus + Grafana，UI 内嵌关键图并跳转 | Kthena 已提供 Router 指标和看板 |

## 4. 部署形态

- Helm 一键安装到 `kaldera-system`：`kaldera-server`（Deployment，带 UI 静态资源）、
  `kaldera-controller`（Deployment，leader election）、可选 PostgreSQL。
- 依赖：Volcano ≥ 1.13（HyperNode 网络拓扑）、Kthena ≥ 1.1、Prometheus Operator（可选）。
- 推理服务默认部署在用户所属团队的 namespace，队列映射见 [04](04-acquire-deploy.md)。

## 5. 与 GPUStack 的对应关系（借鉴点）

| GPUStack | Kaldera |
| --- | --- |
| Model Catalog | 模型目录（内置模板 + 自定义） |
| Model Evaluation（部署前兼容性与资源评估） | Planner `/estimate` 与 `/plan` |
| 调度器选 Worker / GPU | 交给 Volcano；Kaldera 只算方案并提交约束 |
| Model Instance | ServingGroup（Kthena 的副本单位） |
| Model Route / Gateway | Kthena ModelRoute + Router |
| Worker / GPU 管理页 | 只读资源总览（来自 K8s / Volcano） |
| Grafana / Prometheus 集成 | 同，数据源换成 Kthena Router + 引擎 + DCGM |
