# Kaldera 项目交接文档

> 交接时间：2026-12-15
> 当前 HEAD：`504bcda` (main 分支，已推 GitHub)

---

## 1. 项目一句话

**Kaldera 是训推一体的推理部署平台**：在 Volcano（调度）+ Kthena（推理编排）之上，提供模型目录、显存评估、一键部署、对话 UI 的完整控制面。

---

## 2. 环境信息

### 集群：5000pro PoC

| 项 | 值 |
|---|---|
| 控制面节点 | `jump@10.134.88.161` (SSH 免密 + sudo) |
| K8s 发行版 | K3s v1.37.3+k3s1（单节点，控制面+数据面同机） |
| GPU | 8× NVIDIA RTX PRO 5000 72GB（K8s 可见 6 张） |
| Volcano | v1.16.1（scheduler/controllers/admission 三件套 Running） |
| Kthena | v0.3.0（controller-manager + router Running） |
| Kubeconfig | `/data/kthena-lab/kubeconfig`（jump 机上） |
| 模型权重 | `/data/kthena-lab/models/`（hostPath） |
| Kthena Router | NodePort `30936`（LoadBalancer pending，裸金属无 LB） |
| SMG Gateway | Docker 容器，`0.0.0.0:30000`（可选上游网关） |

### 本地开发机

| 项 | 值 |
|---|---|
| 代码路径 | `/home/nio/codes/ai_infra/r-infra/inference/kaldera` |
| Go | 1.26.0 |
| Node | 24.18.0（`~/.nvm/versions/node/v24.18.0/bin`） |
| GitHub | `ssh://git@ssh.github.com:443/happyAnger66-an/kaldera.git` |
| Git 代理 | `core.sshCommand` 已配（SSH over 443 via `localhost:7897`） |

---

## 3. 当前运行状态

### 本地进程

```bash
# kaldera-server（UI + API，本机 :8080）
nohup ./bin/kaldera-server \
  -addr :8080 \
  -ui-dir ui/dist \
  -docs-dir docs \
  -catalog deploy/catalog/models.yaml \
  -router-url http://127.0.0.1:30093 \
  -kubeconfig /home/nio/.kube/kaldera-lab \
  >/tmp/kaldera-server.log 2>&1 &

# kaldera-controller（CRD reconcile，需要 apiserver 隧道）
export KUBECONFIG=/home/nio/.kube/kaldera-lab
nohup ./bin/kaldera-controller \
  --metrics-addr :18081 --health-probe-addr :18082 \
  >/tmp/kaldera-controller.log 2>&1 &
```

### SSH 隧道（本机 → 5000pro）

| 本地端口 | 目标 | 用途 | 状态 |
|---|---|---|---|
| 16443 | 127.0.0.1:6443 | K8s API（controller/server 连集群） | 可能断了，需检查 |
| 30093 | 127.0.0.1:30936 | Kthena Router（对话代理） | 可能断了，需检查 |
| 30000 | 127.0.0.1:30000 | SMG Gateway（可选上游） | 可能断了，需检查 |

**重建隧道**：
```bash
setsid bash -c 'ssh -o StrictHostKeyChecking=no -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 16443:127.0.0.1:6443 jump@10.134.88.161' </dev/null >/dev/null 2>&1 &
setsid bash -c 'ssh -o StrictHostKeyChecking=no -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 30093:127.0.0.1:30936 jump@10.134.88.161' </dev/null >/dev/null 2>&1 &
setsid bash -c 'ssh -o StrictHostKeyChecking=no -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 30000:127.0.0.1:30000 jump@10.134.88.161' </dev/null >/dev/null 2>&1 &
```

### 集群上已部署的模型

| InferenceDeployment | 状态 | 说明 |
|---|---|---|
| `qwen3-0-6b-direct` | Ready 1/1 | 早期手动/CR 部署，别名路由 |
| `qwen3-0-6b` | Ready 1/1 | 通过 UI 一键部署（sanitize 后） |

---

## 4. 代码结构

```
kaldera/
├── api/v1alpha1/                    # InferenceDeployment CRD 类型
│   ├── inferencedeployment_types.go # 核心 CRD 结构
│   ├── groupversion_info.go         # SchemeBuilder
│   ├── doc.go                       # +kubebuilder:object:generate=true
│   └── zz_generated.deepcopy.go     # controller-gen 生成
├── cmd/
│   ├── kaldera-server/              # REST API + UI + 静态文件
│   │   ├── main.go                  # 入口，flag 解析，路由注册
│   │   ├── chat.go                  # /chat 页面 + /api/v1/chat/* 代理
│   │   ├── chat_ui.go               # 内嵌零构建聊天页（备用）
│   │   └── deployments.go           # /api/v1/deployments CRUD
│   └── kaldera-controller/          # CRD controller
│       └── main.go                  # controller-runtime manager
├── internal/
│   ├── planner/
│   │   ├── estimate.go              # 显存估算（权重/KV/激活/开销）
│   │   ├── layout.go                # TP/PP 方案枚举
│   │   └── *_test.go                # 单测
│   ├── catalog/
│   │   ├── catalog.go               # YAML 目录加载 + HF config.json 解析
│   │   └── catalog_test.go
│   ├── cluster/
│   │   ├── snapshot.go              # 集群快照（节点/GPU/队列）
│   │   ├── provider.go              # 轮询 Snapshotter（5s）
│   │   └── snapshot_test.go
│   ├── controller/
│   │   └── inferencedeployment_controller.go  # Reconcile: render → apply → status
│   └── deploy/
│       ├── render.go                # 纯函数渲染 ModelServing/ModelServer/ModelRoute
│       └── render_test.go           # golden 测试
├── ui/                              # React + Vite + Ant Design
│   ├── src/
│   │   ├── App.tsx                  # 布局 + 侧边栏分组（模型服务/资源/监控）
│   │   ├── theme.tsx                # 深色/浅色主题切换
│   │   ├── theme.css                # CSS 变量
│   │   ├── api.ts                   # 后端 API 客户端
│   │   └── pages/
│   │       ├── CatalogPage.tsx      # 模型库（从 /api/v1/catalog 读）
│   │       ├── DeployWizardPage.tsx # 部署向导（SLA → 评估 → 创建 CR）
│   │       ├── DeploymentsPage.tsx  # 部署列表（3s 轮询，状态/副本/时长）
│   │       ├── PlaygroundPage.tsx   # 对话（可配 endpoint，Markdown 渲染）
│   │       ├── OverviewPage.tsx     # 资源总览（GPU 统计 + 折线图）
│   │       └── ArchitecturePage.tsx # 架构文档（iframe 嵌 SVG）
├── deploy/
│   ├── catalog/models.yaml          # 模型库配置（4 个模型，固定部署配置）
│   ├── crds/                        # InferenceDeployment CRD YAML
│   └── manifests/                   # RBAC、PriorityClass
├── docs/
│   ├── architecture.html            # 架构文档（SVG 图，自包含）
│   └── design/                      # 8 篇设计文档 + ADR
└── examples/                        # 示例 CR
```

---

## 5. 核心功能现状

| 功能 | 状态 | 说明 |
|---|---|---|
| **模型库** | ✅ | YAML 配置，4 个模型，含固定部署配置（引擎/dtype/权重路径/卡型） |
| **显存评估** | ✅ | `/api/v1/estimate`，支持 GQA/MHA/MLA，TP/PP 枚举 |
| **一键部署** | ✅ | UI → 创建 InferenceDeployment CR → controller 渲染三件套 |
| **部署列表** | ✅ | 3s 轮询，显示 phase/副本/运行时长 |
| **对话** | ✅ | 流式 SSE，可配 endpoint，Markdown 渲染开关 |
| **资源总览** | ✅ | 5s 轮询，GPU 总数/训练/推理/空闲，折线图 |
| **架构文档** | ✅ | `/docs/architecture.html`，SVG 图，可点击放大 |
| **深色/浅色** | ✅ | 主题切换，CSS 变量，localStorage 持久化 |
| **SMG 网关** | ✅ | 可选上游，已部署在 5000pro，通过 endpoint 配置接入 |
| **抢占训练** | ❌ | M2，未实现（reserve 模式） |
| **多机 TP/PP** | ❌ | M4，未实现 |
| **自动扩缩** | ❌ | M4，未实现 |
| **监控告警** | ❌ | M4，Prometheus/Grafana 未接 |

---

## 6. 关键设计决策

### ADR-0001：基于 Kthena + Volcano
- **调度**：Volcano（gang + 队列 + 抢占）
- **推理编排**：Kthena（ModelServing/ModelServer/ModelRoute）
- **Kaldera 自身**：只做评估 + 编排 + UI，不重复造调度/路由

### ADR-0002：两阶段申请（reserve 模式，未实现）
- 先创建占位 PodGroup 预热权重，就绪后再让正式推理 Pod 抢占
- 当前只有 `direct` 模式（直接创建 ModelServing）

### 模型库外置
- `deploy/catalog/models.yaml` 配置模型，固定部署细节（引擎/dtype/权重路径）
- 用户部署时不感知技术选型，只填 SLA（上下文、并发）

### 名称 sanitize
- K8s 资源名必须 DNS-1035，`qwen3-0.6b` → `qwen3-0-6b`
- 在 `deployments.go` 的 `sanitizeName()` 中处理

---

## 7. 已知问题与坑

| 问题 | 现象 | 根因 | 状态 |
|---|---|---|---|
| 隧道不稳定 | 本地连不上集群 | SSH 到 jump 机会断 | 需定期检查 `ss -ltn \| grep 16443` |
| server 重启繁琐 | 旧进程杀不掉 | 多个 nohup/setsid 实例 | 建议写 `make run` 脚本 |
| 对话 endpoint 跨域 | 浏览器直接调外部 API 失败 | CORS | 已修（始终走本地代理 + header） |
| 模型名含 `.` | CR 创建失败 | K8s DNS-1035 限制 | 已修（sanitize） |
| arch 字段为 0 | 评估失败 | yaml tag 缺失 | 已修（ModelArch 加 yaml tag） |
| Kthena Router /v1/models | 返回 `{"Offset":0}` | 非标准 OpenAI 格式 | 前端已兼容 |

---

## 8. 下一步任务（按优先级）

### M1 收尾
- [ ] `make run` 脚本：一键启动 server + controller + 隧道
- [ ] `make stop` 脚本：清理所有进程
- [ ] 部署列表加「删除」按钮（调 K8s API 删 CR）

### M2 抢占（核心）
- [ ] `acquireMode: reserve`：占位 PodGroup + 权重预热 + 交接
- [ ] 队列配额管理：训练/推理队列分离，优先级设置
- [ ] 实测抢占交接成功率

### M3 UI 完善
- [ ] 部署详情页：点名称看事件、日志、YAML
- [ ] 模型库支持「导入 HF 模型」（自动解析 config.json）
- [ ] 对话页支持多轮对话上下文管理（清空、导出）

### M4 生产化
- [ ] 多机 TP/PP：HyperNode 拓扑约束
- [ ] PD 分离：Prefill/Decode 独立扩缩
- [ ] 自动扩缩：Kthena Autoscaler 接入
- [ ] 监控：Prometheus + Grafana 看板
- [ ] 认证：OIDC/API Key

---

## 9. 快速开始（新 agent）

```bash
# 1. 克隆代码
git clone ssh://git@ssh.github.com:443/happyAnger66-an/kaldera.git
cd kaldera

# 2. 构建
make build          # Go 二进制
cd ui && npm run build && cd ..   # UI（需要 node >= 20）

# 3. 建隧道（到 5000pro）
setsid bash -c 'ssh -N -L 16443:127.0.0.1:6443 jump@10.134.88.161' </dev/null >/dev/null 2>&1 &
setsid bash -c 'ssh -N -L 30093:127.0.0.1:30936 jump@10.134.88.161' </dev/null >/dev/null 2>&1 &

# 4. 启动
./bin/kaldera-server -addr :8080 -ui-dir ui/dist -docs-dir docs -catalog deploy/catalog/models.yaml -router-url http://127.0.0.1:30093 -kubeconfig ~/.kube/kaldera-lab &
export KUBECONFIG=~/.kube/kaldera-lab
./bin/kaldera-controller --metrics-addr :18081 --health-probe-addr :18082 &

# 5. 访问
open http://localhost:8080
```

---

## 10. 联系与参考

- **架构文档**：`docs/architecture.html`（本地 `http://localhost:8080/docs/architecture.html`）
- **设计文档**：`docs/design/00-overview.md` ~ `07-roadmap.md`
- **ADR**：`docs/adr/0001-build-on-kthena-volcano.md`、`0002-two-phase-acquire.md`
- **Kthena**：https://github.com/volcano-sh/kthena
- **Volcano**：https://volcano.sh/
- **SMG**：https://github.com/smg-project/smg
