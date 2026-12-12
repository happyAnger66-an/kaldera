# 07 里程碑与编码计划

## 1. 里程碑

| 阶段 | 范围 | 验收 |
| --- | --- | --- |
| **M0 验证（1–2 周）** | 测试集群装 Kthena；手写 ModelServing 带队列注解跑通单机 / 多机 vLLM；验证占位 PodGroup → 同队列优先级抢占交接 | 推理 Pod 经 Volcano 调度；交接成功率与耗时有数据 |
| **M1 后端骨架（2–3 周）** | `/estimate`、集群快照、`/plan`（FitNow / QueueLimited / Unschedulable）；InferenceDeployment CRD + 控制器 `direct` 模式 | 命令行 / curl 一键部署单机模型并自动建路由 |
| **M2 先申请后部署（2–3 周）** | `reserve` 模式：占位 + 权重预热 + 交接；FitByReclaim 代价评估；失败回退下一方案 | 资源紧张时推理能回收训练卡并上线，无半截服务 |
| **M3 UI（3 周，可与 M2 并行）** | 目录、部署向导、部署列表 / 详情、路由、资源总览 | 算法同学不写 YAML 完成上线 |
| **M4 多机与 PD、运营** | 多节点副本拓扑约束、PD 分离、自动扩缩接入、看板与告警、审计 | 大模型多机 / PD 稳定运行；月度利用率报表 |

## 2. 编码起步任务（M1）

1. `internal/planner`：
   - [x] `estimate.go` 显存估算（MHA/GQA/MLA、dtype、TP/PP）+ 单测
   - [ ] `layout.go` 并行方案枚举
   - [ ] `fit.go` 基于快照的容量模拟
2. `internal/catalog`：从 HF / ModelScope / 本地路径读取 `config.json` 解析为 `ModelArch`。
3. `internal/cluster`：引入 client-go、Volcano、Kthena 客户端；informer 构建 Snapshot。
4. `api/v1alpha1`：补 kubebuilder 生成（deepcopy、CRD YAML）。
5. `cmd/kaldera-controller`：controller-runtime manager，先实现 `direct` 模式状态机。
6. `internal/deploy`：InferenceDeployment + Plan → ModelServing / ModelServer / ModelRoute 渲染（纯函数，golden 文件测试）。
7. `deploy/helm`：chart 骨架、PriorityClass、RBAC。

## 3. 待决问题

| 问题 | 选项 | 倾向 |
| --- | --- | --- |
| 推理调用方鉴权 | Kthena Router 的 JWT 校验 / 前置网关 API Key | 先用 Router JWT，由 Kaldera 签发 |
| 目录存储 | PostgreSQL / SQLite / ConfigMap | MVP SQLite，上生产换 PostgreSQL |
| 权重缓存 | 节点 hostPath + LRU / Fluid / JuiceFS | 先 hostPath，评估 Fluid |
| 多厂商卡（PPU 等） | 设备资源名与镜像按卡型映射 | catalog 中按 `gpuProduct` 配镜像与资源名 |
| 交接机制 | 同队列优先级抢占 / 临时污点 | M0 实测后定 |
| 是否与 GPUStack 并存 | 迁移 / 保留静态分区 | 新服务走 Kaldera，存量逐步迁移 |
