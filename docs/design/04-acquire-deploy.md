# 04 资源申请与部署流程

## 1. 状态机

```mermaid
stateDiagram-v2
  [*] --> Pending
  Pending --> Planning: 控制器接手
  Planning --> Acquiring: 选定 Plan
  Planning --> Failed: 无可行方案
  Acquiring --> Deploying: 占位 PodGroup Running（资源到手）
  Acquiring --> Planning: 超时 / 拓扑不可满足，换下一个方案
  Acquiring --> Failed: 所有方案都失败
  Deploying --> Routing: ModelServing 就绪
  Deploying --> Degraded: 引擎启动失败（保留资源，等待修复或回滚）
  Routing --> Ready: ModelServer / ModelRoute 生效，探活通过
  Ready --> Acquiring: 扩容（新副本走同样流程）
  Ready --> Degraded: 副本异常 / 被回收
  Degraded --> Ready: 恢复
  Ready --> [*]: 删除（摘路由 → 删服务 → 归还）
```

## 2. 两种申请模式

### 2.1 `reserve`（默认）：先申请、后部署

满足「申请到资源后再部署」的要求，且不会出现服务半截起来、半截 Pending。

1. **提交占位 PodGroup**：控制器在目标 namespace 创建一个 Volcano PodGroup
   + 与方案同形状的占位 Pod（每 Pod 请求与推理 Pod 相同的 GPU 数，同卡型 nodeAffinity，
   同 `networkTopology` 约束，`minMember` = 副本所需 Pod 数，即 gang）。
   - 队列：`placement.queue`；优先级：`kaldera-reserve`（高于训练，低于正式推理）。
   - PodGroup 标注 `volcano.sh/preemptable: "true"`，允许被正式推理 Pod 抢占。
2. **等待 Volcano 调度**：Volcano 按队列配额、gang、拓扑决定是否放行；
   资源不足时按 reclaim / preempt 规则回收低优先级训练 Pod。控制器把 PodGroup 的
   `Pending/Inqueue` 原因（事件、condition）透传到 InferenceDeployment 的 condition，UI 可见。
3. **资源到手后预热**：占位 Pod 不是空转的 pause 容器，而是**权重预热容器**：
   把模型从对象存储拉到节点本地缓存（hostPath / 本地 NVMe），完成后 sleep。
   这样申请等待和权重下载重叠，正式 Pod 启动时直接读本地缓存。
4. **交接（handover）**：占位 Pod 全部 Running 且预热完成后，
   控制器记录它们所在节点，创建 Kthena `ModelServing`：
   - Pod 带 `nodeAffinity` 指向预留节点（多节点副本按 Pod 顺序对齐），
     优先级 `kaldera-infer-online`（高于占位）；
   - Volcano 在同队列内用优先级抢占占位 Pod，把资源交给正式 Pod。
     因为训练优先级低于占位，交接窗口里训练无法插队。
5. **兜底**：若集群 Volcano 配置不允许同队列抢占，退化为
   「给预留节点打临时污点 `kaldera.io/reserved=<deploy>:NoSchedule` → 删占位 → 正式 Pod 容忍该污点」，
   仅适用于整机分配；交接完成后移除污点。

> P0 必须实测：Volcano `preempt` action 对 gang 作业抢占占位作业的行为、交接耗时、
> 以及多节点副本的拓扑是否保持一致。

### 2.2 `direct`：直接部署

直接创建 `ModelServing`（带队列注解与 gang/拓扑），由 Kthena 建 PodGroup，Volcano 一次完成申请与调度。
流程短，适合小模型、单卡、开发测试；缺点是没有预热，等待期间服务对象已存在。

## 3. 生成的 Kthena 产物

| 产物 | 关键字段（由 Plan 决定） |
| --- | --- |
| `ModelServing` | 注解 `scheduling.volcano.sh/queue-name`；`schedulerName: volcano`；`template.gangPolicy`；`template.networkTopology.groupPolicy`（多节点）；`roles`：aggregated 一个角色，PD 模式 prefill / decode 两个角色；`entryTemplate` / `workerTemplate`（多节点时 entry 为 rank0）；引擎启动参数带 `--tensor-parallel-size`、`--pipeline-parallel-size`、`--max-model-len`、`--gpu-memory-utilization`；`bootstrapAccelerateStrategy` 视情况开启 |
| `ModelServer` | `model`、`inferenceEngine`、`workloadSelector`（匹配 ModelServing 标签；PD 模式填 `pdGroup`）、`workloadPort` |
| `ModelRoute` | `modelName`、`rules[].targetModels[].modelServerName`、`rateLimit` |
| `AutoscalingPolicy`（可选） | 按 QPS / 排队深度扩缩；扩容副本仍走 Acquiring |

## 4. 队列与优先级约定

| PriorityClass | 值（示意） | 用途 |
| --- | --- | --- |
| `kaldera-infer-online` | 100000 | 在线推理正式 Pod |
| `kaldera-reserve` | 90000 | 占位 / 预热 Pod |
| `kaldera-infer-batch` | 50000 | 蒸馏、打标等离线推理 |
| `train-prod` | 40000 | 关键训练（原则上不被回收） |
| `train-flex` | 10000 | 可抢占训练（需 checkpoint + 自动续跑） |

队列层级示意：`root → {infer(guarantee 保底, reclaimable=false), train(prod / flex, flex 可被回收)}`。
具体数值由平台管理员在 Volcano 侧配置，Kaldera 只读取并在 UI 展示。

## 5. 缩容与删除

1. Router 摘流量（先把 ModelRoute 目标权重降为 0 / 移除 ModelServer 端点），等在途请求结束（drain 超时可配）。
2. 缩 ModelServing 副本或删除；Pod 退出后 GPU 回到池中，排队的训练作业由 Volcano 重新调度。
3. 节点本地权重缓存保留，按 LRU 清理，便于下次快速拉起。

## 6. 失败处理

| 场景 | 处理 |
| --- | --- |
| 申请超时（`acquireTimeout`） | 删除占位，尝试下一个方案；全部失败 → `Failed`，原因写入 condition |
| 占位 Pod 被更高优先级抢走 | 回到 Acquiring 重新申请 |
| 引擎启动失败（OOM、镜像、参数） | `Degraded`，保留资源一段时间便于排查，超时后释放；OOM 时 Planner 提高 overhead 系数重新规划 |
| 推理 Pod 被回收（极端情况） | Kthena 重建，走 Volcano 正常调度；同时告警 |
| 控制器重启 | 状态全部在 CR 上，按 phase 幂等续跑 |
