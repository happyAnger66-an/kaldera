# ADR-0001 基于 Kthena + Volcano 构建，不引入 GPUStack 作为底座

- 状态：已接受
- 日期：2026-12-12

## 背景

集群已用 Volcano 调度训练。需要推理部署平台，并实现训推共池。候选：
GPUStack 作为底座；Kthena + 自研 UI 与编排。

## 决策

推理编排与路由使用 Kthena，调度使用现有 Volcano；Kaldera 只做目录、评估、申请编排和 UI。

## 理由

- 训推一体依赖同一调度器下的队列、优先级与回收。Kthena 的 ModelServing 直接生成 Volcano PodGroup
  （队列来自 `scheduling.volcano.sh/queue-name` 注解，支持 gangPolicy 与 networkTopology），天然在同一体系内。
- GPUStack 自带 Worker 池与调度器，K8s 集群注册后推理 Pod 绕开 Volcano；要么静态分区，
  要么再写一套「借卡 → 注册 Worker → 部署 → 归还」的桥接，相当于两套集群管理。
- Kthena 已提供 Router（KV / 前缀感知、PD 路由、限流、灰度）、Autoscaler 与 Prometheus 指标 / Grafana 看板，
  缺的主要是面向用户的 UI 和部署前评估，正是 Kaldera 要补的部分。

## 代价

- UI、目录、评估要自研（借鉴 GPUStack 交互与评估思路）。
- Kthena 较新（v1.1），需要跟进上游版本；对 PPU 等非 NVIDIA 设备需验证。
