# 00 总览：背景、目标、范围

## 1. 背景

- GPU 集群基于 Kubernetes，训练作业由 Volcano 调度（Queue、gang、HyperNode 网络拓扑感知）。
- 推理服务（在线 API、蒸馏、打标）目前手工找机器部署或长期占用固定节点，
  与训练争卡时没有统一规则，GPU 利用率低。
- 调研结论（见《训练推理一体编排调度方案》第 1 章）：训推一体的关键在调度层；
  已有 Volcano 的前提下，Kthena 是最自然的推理编排层。GPUStack 产品体验好，
  但自带 Worker 池与调度器，会绕开 Volcano，等于再造一套集群管理。

Kaldera 的定位：**借鉴 GPUStack 的产品体验（模型目录、部署评估、一键上线、实例与路由管理），
底层完全复用 Volcano + Kthena**。

## 2. 目标

| # | 目标 | 说明 |
| --- | --- | --- |
| G1 | UI 一键部署模型与路由 | 选模型 → 看评估 → 点部署，自动生成 ModelServing / ModelServer / ModelRoute |
| G2 | 自动资源与拓扑评估 | 显存估算 + 并行方案 + 卡型 / NVLink / HyperNode 匹配 + 队列余量 |
| G3 | 先申请后部署 | 经 Volcano 队列 gang 申请资源，拿到后再部署；申请失败不留下半截服务 |
| G4 | 训推共池 | 推理与训练同一套队列、优先级、回收规则；推理不常驻专用池 |
| G5 | 可观测 | 部署进度、申请排队原因、服务指标在 UI 可见，深度指标跳 Grafana |

## 3. 非目标

- 不做 GPU 节点纳管、驱动安装、裸机注册（GPUStack 的 Worker 那一套）；节点由 K8s 管。
- 不替代 Volcano 调度，不自研调度器；Kaldera 只做「评估 + 提交 + 编排」。
- 不替代 Kthena 的路由与扩缩容；Kaldera 生成并管理它们的 CR。
- 第一阶段不做多集群、计费结算、GPU 实例（开发机）售卖。

## 4. 核心概念

| 概念 | 含义 |
| --- | --- |
| Model（目录项） | 模型来源（HF / ModelScope / 内部对象存储 / PVC）、架构参数、推荐引擎与镜像 |
| InferenceDeployment | Kaldera 的顶层 CR：一个模型服务的期望状态（模型、引擎、SLA、队列、路由） |
| Plan | 评估器输出的一个可行方案：并行切分、每副本 GPU 数、卡型、拓扑约束、代价 |
| Reservation | 申请阶段的占位 PodGroup，在目标节点上占住资源（并顺带预热权重） |
| 部署产物 | Kthena `ModelServing`、`ModelServer`、`ModelRoute`、可选 `AutoscalingPolicy` |

## 5. 名称

**Kaldera**：取自 caldera（火山口）。Volcano 是火山、Kthena 是推理之神，
Kaldera 是二者之上训练和推理资源汇聚的地方；首字母 K 与 Kubernetes / Kthena 呼应，
也避开安全领域已有的 MITRE Caldera。命令行与组件统一前缀 `kaldera-`，API 组 `kaldera.io`。
