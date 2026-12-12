# Kaldera

> 火山口（caldera）是岩浆汇聚之处。Kaldera 建在 Volcano 之上、与 Kthena 并肩，
> 让训练与推理汇聚在同一个 GPU 资源池里。

Kaldera 是一个训推一体的推理部署平台：

- **一键部署**：在 UI 里选模型、选引擎、填 SLA，一键生成推理服务和路由。
- **资源与拓扑评估**：根据模型结构估算显存，结合集群 GPU 型号、NVLink / HyperNode 拓扑、
  Volcano 队列余量，给出可行的并行方案（TP / PP / PD）和代价（是否需要抢占训练）。
- **先申请、后部署**：通过现有 Volcano 队列向集群申请资源（gang + 拓扑约束），
  申请成功后再部署 Kthena `ModelServing` 与 `ModelRoute`，不额外维护一套 GPU 集群管理。
- **训推共池**：推理用高优先级队列，空闲时卡回到训练；推理扩容时按 Volcano 规则回收。

底层能力复用：

| 层 | 组件 |
| --- | --- |
| 调度 | Volcano（Queue / PodGroup / HyperNode / reclaim / preempt） |
| 推理编排与路由 | Kthena（ModelServing / ModelServer / ModelRoute / Router / Autoscaler） |
| 观测 | Prometheus + Grafana（Kthena Router 指标 + 引擎指标 + DCGM） |
| Kaldera 自身 | 模型目录、资源评估器、申请与部署编排、UI |

## 目录

```
api/v1alpha1/        Kaldera CRD 类型（InferenceDeployment）
cmd/kaldera-server/  REST API + UI 静态资源
cmd/kaldera-controller/ InferenceDeployment 控制器（申请 → 部署 → 路由）
internal/planner/    显存估算、并行方案枚举、拓扑与容量评估
internal/cluster/    集群快照：节点 / GPU / HyperNode / Volcano Queue
internal/acquire/    资源申请（占位 PodGroup 预留、交接）
internal/deploy/     生成 Kthena ModelServing / ModelServer / ModelRoute
internal/catalog/    模型目录
ui/                  前端（React + Vite + Ant Design）
deploy/              Helm chart 与示例
docs/design/         设计文档
docs/adr/            架构决策记录
```

## 设计文档

1. [总览：背景、目标、范围](docs/design/00-overview.md)
2. [整体架构](docs/design/01-architecture.md)
3. [API 与 CRD](docs/design/02-api.md)
4. [资源与拓扑评估（Planner）](docs/design/03-planner.md)
5. [资源申请与部署流程](docs/design/04-acquire-deploy.md)
6. [UI 设计](docs/design/05-ui.md)
7. [可观测性](docs/design/06-observability.md)
8. [里程碑与编码计划](docs/design/07-roadmap.md)

架构决策：[ADR-0001 基于 Kthena + Volcano](docs/adr/0001-build-on-kthena-volcano.md)、
[ADR-0002 两阶段申请](docs/adr/0002-two-phase-acquire.md)。

## 开发

```bash
make build   # 构建 kaldera-server / kaldera-controller
make test    # 单元测试
./bin/kaldera-server --addr :8080
curl -s localhost:8080/api/v1/estimate -d @examples/estimate-qwen3-32b.json
```
