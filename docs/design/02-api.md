# 02 API 与 CRD

## 1. InferenceDeployment（`kaldera.io/v1alpha1`）

一个模型服务的期望状态。UI 的「一键部署」最终就是创建这个对象；
控制器把它翻译成 Volcano 申请和 Kthena CR。

```yaml
apiVersion: kaldera.io/v1alpha1
kind: InferenceDeployment
metadata:
  name: qwen3-32b-chat
  namespace: team-nlp
spec:
  model:
    name: Qwen/Qwen3-32B             # 对外模型名，ModelRoute 用
    source: { uri: "hf://Qwen/Qwen3-32B", cacheURI: "pvc://model-cache/qwen3-32b" }
    dtype: bf16                       # bf16 | fp8 | int4 ...
  engine:
    type: vllm                        # vllm | sglang
    image: ""                         # 空则用目录默认镜像
    args: ["--enable-prefix-caching"]
  serving:
    maxContextLen: 32768
    targetConcurrency: 32             # 每副本期望并发，用于估 KV cache
    mode: aggregated                  # aggregated | disaggregated (PD)
    replicas: { min: 1, max: 4 }
  placement:
    queue: infer-online               # Volcano 队列
    priorityClassName: kaldera-infer-online
    gpuProducts: ["NVIDIA-H800"]      # 允许的卡型，空则 Planner 自选
    planRef: ""                       # 固定某个 Plan；空则控制器选最优
    acquireMode: reserve              # reserve（先申请后部署）| direct
    acquireTimeout: 30m
  route:
    enabled: true
    rateLimit: { inputTokensPerUnit: 200000, outputTokensPerUnit: 50000, unit: minute }
status:
  phase: Ready         # Pending | Planning | Acquiring | Deploying | Routing | Ready | Degraded | Failed
  plan:                # 控制器选定的方案（见 03）
    id: tp4-h800
    gpusPerReplica: 4
    nodesPerReplica: 1
    tensorParallel: 4
    pipelineParallel: 1
    networkTopology: { mode: hard, highestTierAllowed: 1 }
  reservation: { podGroup: qwen3-32b-chat-rsv-0, nodes: ["gpu-node-17"] }
  servingRef: { modelServing: qwen3-32b-chat, modelServer: qwen3-32b-chat, modelRoute: qwen3-32b-chat }
  endpoint: http://kthena-router.kthena-system/v1
  replicas: { desired: 1, ready: 1 }
  conditions: []       # Planned / Acquired / Deployed / Routed / Ready，附 reason 与 message
```

设计要点：

- `spec` 只放用户意图；方案细节写在 `status.plan`，避免用户直接写 TP 等实现细节。
  需要固定方案时用 `placement.planRef`。
- 产物（ModelServing 等）都带 ownerReference，删除 InferenceDeployment 时级联清理。
- `conditions` 的 reason 直接给 UI 用，例如 `QueueOverCapability`、`WaitingForReclaim`、
  `TopologyUnsatisfiable`、`ImagePullBackOff`、`EngineNotReady`。

## 2. REST API（kaldera-server）

前缀 `/api/v1`，JSON。列表接口统一 `?page=&perPage=&search=`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/catalog/models` | 模型目录列表 |
| POST | `/catalog/models` | 新增自定义模型（填来源，后台拉 config.json 解析架构） |
| GET | `/catalog/models/{id}` | 目录详情（架构参数、推荐引擎、已有部署） |
| POST | `/estimate` | 纯计算：模型架构 + dtype + 上下文 + 并发 → 每 GPU 显存需求，不依赖集群 |
| POST | `/plan` | 评估：在当前集群和队列下给出候选方案列表与代价（见 03） |
| GET | `/deployments` | 部署列表（聚合 InferenceDeployment + Kthena 状态） |
| POST | `/deployments` | 一键部署：创建 InferenceDeployment |
| GET | `/deployments/{ns}/{name}` | 详情：阶段时间线、方案、预留节点、Pod、事件 |
| PATCH | `/deployments/{ns}/{name}` | 扩缩副本、改路由、换镜像（触发滚动升级） |
| DELETE | `/deployments/{ns}/{name}` | 下线（先摘路由、再删服务、归还资源） |
| GET | `/deployments/{ns}/{name}/metrics` | 关键指标（QPS、TTFT、TPOT、token 吞吐、GPU 利用率） |
| GET | `/deployments/{ns}/{name}/logs` | 引擎日志（按 Pod / 容器） |
| GET | `/routes` / PATCH `/routes/{ns}/{name}` | 路由列表、权重、灰度、限流 |
| GET | `/cluster/overview` | 资源总览：卡型 × 总量 / 训练占用 / 推理占用 / 空闲 |
| GET | `/cluster/queues` | Volcano 队列：guarantee / capability / allocated / pending |
| GET | `/cluster/topology` | HyperNode 树 + 节点 GPU 占用（拓扑视图） |

鉴权：MVP 用 OIDC / 内部 SSO 登录，namespace 级 RBAC 映射到团队；
推理调用方鉴权优先用 Kthena Router 自带的 JWT 校验，由 Kaldera 签发 token（待定，见 07 待决问题）。
