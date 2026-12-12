import { Alert, Button, Card, Col, Form, InputNumber, Radio, Row, Select, Steps, Table, Tag, Typography, message } from 'antd';
import { useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { estimate, type Estimate } from '../api';
import { GPU_TYPES, MODELS } from '../catalog';

interface PlanRow {
  tp: number;
  loading: boolean;
  est?: Estimate;
  error?: string;
}

export default function DeployWizardPage() {
  const [params] = useSearchParams();
  const initialModel = MODELS.find((m) => m.id === params.get('model')) ?? MODELS[0];

  const [step, setStep] = useState(0);
  const [modelId, setModelId] = useState(initialModel.id);
  const [engine, setEngine] = useState('vLLM');
  const [dtype, setDtype] = useState('bf16');
  const [maxContextLen, setMaxContextLen] = useState(8192);
  const [concurrency, setConcurrency] = useState(16);
  const [gpuIdx, setGpuIdx] = useState(0);
  const [tp, setTp] = useState(1);
  const [plans, setPlans] = useState<PlanRow[]>([]);
  const [evaluating, setEvaluating] = useState(false);

  const model = useMemo(() => MODELS.find((m) => m.id === modelId)!, [modelId]);
  const gpu = GPU_TYPES[gpuIdx];

  async function runEstimate() {
    setEvaluating(true);
    const candidates = [1, 2, 4, 8].map((n) => ({ tp: n, loading: true } as PlanRow));
    setPlans(candidates);
    const results = await Promise.all(
      candidates.map(async (c) => {
        try {
          const est = await estimate({
            arch: model.arch,
            weightDType: dtype,
            maxContextLen,
            concurrency,
            tensorParallel: c.tp,
            gpuMemGiB: gpu.memGiB,
          });
          return { ...c, loading: false, est };
        } catch (e) {
          return { ...c, loading: false, error: String(e) };
        }
      }),
    );
    setPlans(results);
    setEvaluating(false);
    const ok = results.find((r) => r.est?.fits);
    if (ok) setTp(ok.tp);
    else message.warning('所有候选并行方案都放不下，请调整量化、上下文或卡型');
  }

  const yamlPreview = useMemo(
    () => `apiVersion: kaldera.io/v1alpha1
kind: InferenceDeployment
metadata:
  name: ${model.id}
spec:
  model: ${model.name}
  engine: ${engine.toLowerCase()}
  weightDType: ${dtype}
  sla:
    maxContextLen: ${maxContextLen}
    concurrency: ${concurrency}
  layout:
    tensorParallel: ${tp}
    gpuType: ${gpu.name}
  queue: infer-online   # 非抢占原则：仅从空闲/自然释放资源分配`,
    [model, engine, dtype, maxContextLen, concurrency, tp, gpu],
  );

  return (
    <Card title="部署向导">
      <Steps
        current={step}
        items={[{ title: '选模型与引擎' }, { title: '填 SLA' }, { title: '评估与确认' }]}
        style={{ marginBottom: 24, maxWidth: 640 }}
      />

      {step === 0 && (
        <Form layout="vertical" style={{ maxWidth: 560 }}>
          <Form.Item label="模型">
            <Select
              value={modelId}
              onChange={setModelId}
              options={MODELS.map((m) => ({ value: m.id, label: `${m.name}（${m.paramsB}B）` }))}
            />
          </Form.Item>
          <Form.Item label="推理引擎">
            <Radio.Group value={engine} onChange={(e) => setEngine(e.target.value)}>
              <Radio.Button value="vLLM">vLLM</Radio.Button>
              <Radio.Button value="SGLang">SGLang</Radio.Button>
            </Radio.Group>
          </Form.Item>
          <Form.Item label="权重量化">
            <Select
              value={dtype}
              onChange={setDtype}
              options={['bf16', 'fp8', 'int4'].map((d) => ({ value: d, label: d }))}
            />
          </Form.Item>
        </Form>
      )}

      {step === 1 && (
        <Form layout="vertical" style={{ maxWidth: 560 }}>
          <Form.Item label={`最大上下文长度：${maxContextLen}`}>
            <InputNumber min={1024} max={131072} step={1024} value={maxContextLen} onChange={(v) => setMaxContextLen(v ?? 8192)} style={{ width: 200 }} />
          </Form.Item>
          <Form.Item label={`目标并发：${concurrency}`}>
            <InputNumber min={1} max={512} value={concurrency} onChange={(v) => setConcurrency(v ?? 16)} style={{ width: 200 }} />
          </Form.Item>
          <Form.Item label="GPU 卡型">
            <Select value={gpuIdx} onChange={setGpuIdx} options={GPU_TYPES.map((g, i) => ({ value: i, label: g.name }))} />
          </Form.Item>
        </Form>
      )}

      {step === 2 && (
        <div>
          <Alert
            type="info"
            showIcon
            style={{ marginBottom: 16 }}
            message="评估由 kaldera-server /api/v1/estimate 实时计算"
            description="非抢占原则下：fits=false 的方案只能等待空闲资源或调整配置，不会回收已启动训练的 GPU。"
          />
          <Table<PlanRow>
            rowKey="tp"
            size="small"
            loading={evaluating}
            dataSource={plans}
            pagination={false}
            columns={[
              { title: '方案', render: (_, r) => <span>tp{r.tp} · {gpu.name} × {r.tp} · 单机</span> },
              {
                title: '可行性',
                render: (_, r) =>
                  r.error ? <Tag color="red">评估失败</Tag> : r.est?.fits ? <Tag color="green">可部署</Tag> : <Tag color="orange">超出单卡容量</Tag>,
              },
              {
                title: '显存分解（每卡 GiB）',
                render: (_, r) =>
                  r.est && (
                    <span>
                      权重 {r.est.weightsGiB.toFixed(1)} + KV {r.est.kvGiB.toFixed(1)} + 开销 {r.est.overheadGiB.toFixed(1)}
                      = <b>{r.est.needGiB.toFixed(1)}</b> / {r.est.capacityGiB.toFixed(0)}
                    </span>
                  ),
              },
              {
                title: '选择',
                render: (_, r) => (
                  <Radio checked={tp === r.tp} disabled={!r.est?.fits} onChange={() => setTp(r.tp)} />
                ),
              },
            ]}
          />
          <Row gutter={16} style={{ marginTop: 16 }}>
            <Col span={14}>
              <Card size="small" title="InferenceDeployment YAML 预览">
                <Typography.Paragraph>
                  <pre style={{ background: '#0f172a', color: '#e2e8f0', padding: 12, borderRadius: 8, fontSize: 12 }}>{yamlPreview}</pre>
                </Typography.Paragraph>
              </Card>
            </Col>
            <Col span={10}>
              <Card size="small" title="确认">
                <p>模型：{model.name}</p>
                <p>方案：tp{tp} · {gpu.name}</p>
                <Button type="primary" disabled title="kaldera-controller（M1）尚未实现，当前仅可预览">
                  一键部署（待 M1 控制器接入）
                </Button>
              </Card>
            </Col>
          </Row>
        </div>
      )}

      <div style={{ marginTop: 24 }}>
        <Button disabled={step === 0} onClick={() => setStep(step - 1)} style={{ marginRight: 8 }}>上一步</Button>
        {step < 2 && <Button type="primary" onClick={() => setStep(step + 1)}>下一步</Button>}
        {step === 2 && <Button type="primary" loading={evaluating} onClick={runEstimate}>重新评估</Button>}
      </div>
      {step === 1 && <Button type="link" onClick={() => { setStep(2); void runEstimate(); }}>跳过，直接评估</Button>}
    </Card>
  );
}
