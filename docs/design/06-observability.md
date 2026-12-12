# 06 可观测性

## 1. 指标来源

| 来源 | 采集方式 | 关键指标 |
| --- | --- | --- |
| Kthena Router | `kthena-router-metrics:9090/metrics`，仓库自带 ServiceMonitor 示例 | `kthena_router_requests_total`、`kthena_router_request_duration_seconds`、`kthena_router_request_prefill/decode_duration_seconds`、`kthena_router_tokens_total`、`kthena_router_active_upstream_requests`、`kthena_router_rate_limit_exceeded_total`、公平队列相关 |
| 推理引擎 | Pod 上的 `/metrics`（vLLM / SGLang），Kaldera 生成 PodMonitor | vLLM：`vllm:time_to_first_token_seconds`、`vllm:time_per_output_token_seconds`、`vllm:gpu_cache_usage_perc`、`vllm:num_requests_running/waiting`；SGLang 对应指标 |
| GPU | DCGM Exporter（集群已有则复用） | `DCGM_FI_DEV_GPU_UTIL`、`DCGM_FI_DEV_FB_USED`、功耗、XID 错误 |
| Volcano | Volcano scheduler metrics | 队列 allocated / deserved、调度时延、抢占次数 |
| Kaldera 自身 | `kaldera-controller` `/metrics` | 各阶段耗时（`kaldera_phase_duration_seconds{phase}`）、申请等待时长、交接耗时、失败原因计数 |

## 2. 标签约定

Kaldera 生成的所有 Pod 带统一标签，PromQL 与看板据此关联：

```
kaldera.io/deployment: <name>
kaldera.io/model: <模型名，规范化>
kaldera.io/role: <prefill|decode|serve>
kaldera.io/team: <namespace 对应团队>
```

## 3. 看板

- 导入 Kthena 官方 `kthena-router-overview-dashboard.json`（流量、错误、时延、PD、token、并发、队列、限流）。
- Kaldera 自带两个看板：
  - **训推资源**：按卡型的训练 / 推理 / 空闲 GPU 时序；推理借卡与回收事件；训练被抢占次数与损失时长。
  - **部署生命周期**：各阶段耗时分布、申请排队时长、权重预热时长、失败原因 Top N。

## 4. 告警（初版）

| 告警 | 条件 |
| --- | --- |
| 推理申请长时间排队 | InferenceDeployment 处于 Acquiring 超过 15 分钟 |
| 推理服务降级 | Ready 副本 < min 持续 5 分钟 |
| 时延超 SLA | TTFT P99 超过部署声明的阈值 10 分钟 |
| 训练频繁被抢占 | 同一训练作业 1 小时内被抢占超过 2 次 |
| KV cache 打满 | `vllm:gpu_cache_usage_perc` > 0.95 且 waiting 请求持续增长 |
