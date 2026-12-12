# 03 资源与拓扑评估（Planner）

Planner 回答三个问题：**要多少卡、放在哪种拓扑上、现在能不能拿到（代价多大）**。
它只给方案和约束，真正的节点选择仍由 Volcano 完成。

## 1. 输入

| 来源 | 内容 |
| --- | --- |
| 模型 | `config.json`：层数、hidden、注意力头数、KV 头数、head_dim、MoE 专家数、MLA 参数、权重 dtype / 量化；总参数量（从 safetensors index 统计） |
| 用户 | dtype、最大上下文、每副本目标并发、PD 模式、允许卡型、队列 |
| 集群快照 | 节点 GPU 型号与显存（`nvidia.com/gpu.product`、`nvidia.com/gpu.memory` 等标签）、每节点 GPU 数、NVLink 域、HyperNode 层级、已分配 GPU |
| 队列 | Volcano Queue 的 guarantee / capability / allocated / deserved；同父队列下可回收量（低优先级、`reclaimable: true` 的训练队列） |

## 2. 显存估算

每个副本在每张卡上的显存：

```
weights_per_gpu  = total_params × bytes(dtype) / (TP × PP)
kv_per_token     = 2 × layers × kv_heads × head_dim × bytes(kv_dtype)          # MHA/GQA
                 = layers × (kv_lora_rank + qk_rope_head_dim) × bytes(kv_dtype) # MLA
kv_total         = kv_per_token × maxContextLen × targetConcurrency × kvFill
kv_per_gpu       = kv_total / (min(TP, kv_heads) × PP)   # KV 头少于 TP 时按头数切
overhead_per_gpu = engineReserve(固定，CUDA graph / workspace / NCCL) + activationFactor × weights_per_gpu
need_per_gpu     = weights_per_gpu + kv_per_gpu + overhead_per_gpu
可行条件          need_per_gpu ≤ gpu_mem × gpuMemoryUtilization（vLLM 默认 0.9）
```

- `kvFill`：并发请求平均占满上下文的比例，默认 0.5，可按业务调。
- 系数初值参考 `r-infra/llm-inference-calculator`，上线后用真实部署的
  `vllm:gpu_cache_usage_perc` 等指标回标定。
- MoE：权重按总参数量算显存；EP 只改变切分方式，不减少总显存。

## 3. 并行方案枚举

```
for gpuProduct in 允许卡型:
  for TP in {1,2,4,8} 且 TP ≤ 单节点 GPU 数 且 heads % TP == 0:
    for PP in {1,2,4,...}:
      if need_per_gpu(TP,PP) 可行:
         候选 (gpuProduct, TP, PP, gpusPerReplica=TP×PP, nodesPerReplica=ceil(TP×PP / gpusPerNode))
  （PD 模式：prefill / decode 角色分别枚举，decode 偏大显存、prefill 偏算力）
```

剪枝与偏好：

1. TP 不跨节点（跨节点用 PP），单节点内要求同一 NVLink 域。
2. 同等可行时优先 GPU 数少的方案；其次优先剩余显存给 KV 的比例高（吞吐好）。
3. 多节点副本必须带网络拓扑约束：`networkTopology.groupPolicy = {mode: hard, highestTierAllowed: N}`，
   N 取能容纳该副本的最低 HyperNode 层。

## 4. 容量与代价评估

对每个候选方案，用快照模拟「能不能拿到」：

| 结果 | 判定 | UI 展示 |
| --- | --- | --- |
| `FitNow` | 存在满足拓扑约束的空闲 GPU 组合 | 绿色，可立即部署 |
| `FitByReclaim` | 空闲不够，但加上同父队列可回收的低优先级训练 Pod 后够用 | 黄色，显示将抢占的训练作业数与 GPU 数 |
| `QueueLimited` | 超出队列 capability | 红色，提示找管理员调额度 |
| `Unschedulable` | 集群里没有满足卡型或拓扑的节点组合 | 红色，给出原因 |

模拟只是估算（快照有时延、Volcano 有自己的打分），所以控制器以真实申请结果为准，
Planner 结果用于排序和给用户预期。

## 5. 输出（Plan）

```json
{
  "id": "tp4-h800",
  "gpuProduct": "NVIDIA-H800",
  "tensorParallel": 4, "pipelineParallel": 1,
  "gpusPerReplica": 4, "nodesPerReplica": 1,
  "memory": { "weightsGiB": 15.3, "kvGiB": 32.0, "overheadGiB": 3.5, "needGiB": 50.8, "capacityGiB": 72.0 },
  "networkTopology": null,
  "verdict": "FitByReclaim",
  "cost": { "preemptJobs": 1, "preemptGPUs": 4 },
  "estimatedPerf": { "ttftMs": 180, "tpotMs": 22 },
  "reasons": []
}
```

## 6. 实现分层

- `internal/planner/estimate.go`：纯函数，显存估算（已实现第一版，带单测）。
- `internal/planner/layout.go`：并行方案枚举。
- `internal/planner/fit.go`：基于 `cluster.Snapshot` 的容量模拟（gang + 拓扑 + 可回收量）。
- 前端预览可直接复用 `llm-inference-calculator` 的 TS 核心给出性能曲线；申请以后端为准。
