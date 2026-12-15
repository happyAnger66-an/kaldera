import { Alert, Button, Card, Col, Form, InputNumber, Row, Select, Steps, Table, Tag, Typography, message, Spin } from 'antd';
import { useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { estimate, fetchCatalog, createDeployment, type CatalogModel, type Estimate } from '../api';

interface PlanRow {
  tp: number;
  loading: boolean;
  est?: Estimate;
  error?: string;
}

export default function DeployWizardPage() {
  const [params] = useSearchParams();
  const modelId = params.get('model');

  const [models, setModels] = useState<CatalogModel[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);
  const [step, setStep] = useState(0);
  const [selectedId, setSelectedId] = useState(modelId || '');
  const [maxContextLen, setMaxContextLen] = useState(8192);
  const [concurrency, setConcurrency] = useState(16);
  const [tp, setTp] = useState(1);
  const [plans, setPlans] = useState<PlanRow[]>([]);
  const [evaluating, setEvaluating] = useState(false);
  const [deploying, setDeploying] = useState(false);
  const [deployed, setDeployed] = useState<string | null>(null);

  useEffect(() => {
    fetchCatalog()
      .then((m) => {
        setModels(m);
        if (m.length && !selectedId) setSelectedId(m[0].id);
        setLoading(false);
      })
      .catch((e) => { setErr(e.message); setLoading(false); });
  }, []);

  const model = useMemo(() => models.find((m) => m.id === selectedId), [models, selectedId]);

  // When model changes, apply its fixed deploy profile
  useEffect(() => {
    if (model) {
      setMaxContextLen(Math.min(model.deploy.maxContextLen, model.contextLen));
      setConcurrency(model.deploy.targetConcurrency);
    }
  }, [model]);

  // Auto-run estimate when entering step 2
  useEffect(() => {
    if (step === 2 && model && plans.length === 0) {
      void runEstimate();
    }
  }, [step, model]);

  async function runDeploy() {
    if (!model) return;
    setDeploying(true);
    try {
      const res = await createDeployment({
        name: model.id,
        modelName: model.name,
        modelURI: `local://${model.deploy.weightPath}`,
        dtype: model.deploy.dtype,
        engine: model.deploy.engine,
        maxContextLen,
        targetConcurrency: concurrency,
        tensorParallel: tp,
        gpuProduct: model.deploy.gpuProduct,
      });
      setDeployed(res.name);
      message.success(`已创建 InferenceDeployment ${res.namespace}/${res.name}，跳转到部署列表…`);
      setTimeout(() => { window.location.href = '/deployments'; }, 1500);
    } catch (e) {
      message.error(`部署失败: ${(e as Error).message}`);
    }
    setDeploying(false);
  }

  async function runEstimate() {
    if (!model) return;
    setEvaluating(true);
    const candidates = [1, 2, 4, 8].map((n) => ({ tp: n, loading: true } as PlanRow));
    setPlans(candidates);
    const results = await Promise.all(
      candidates.map(async (c) => {
        try {
          const est = await estimate({
            arch: model.arch,
            weightDType: model.deploy.dtype,
            maxContextLen,
            concurrency,
            tensorParallel: c.tp,
            gpuMemGiB: model.deploy.gpuMemGiB,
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
    else message.warning('所有候选并行方案都放不下，请调整上下文或并发');
  }

  const yamlPreview = useMemo(() => {
    if (!model) return '';
    return `apiVersion: kaldera.io/v1alpha1
kind: InferenceDeployment
metadata:
  name: ${model.id}
  namespace: default
spec:
  model:
    name: ${model.name}
    source:
      uri: local://${model.deploy.weightPath}
    dtype: ${model.deploy.dtype}
  engine:
    type: ${model.deploy.engine}
  serving:
    maxContextLen: ${maxContextLen}
    targetConcurrency: ${concurrency}
    mode: aggregated
    replicas: { min: 1, max: 1 }
  placement:
    queue: default
    acquireMode: direct
    gpuProducts: ["${model.deploy.gpuProduct}"]
  route:
    enabled: true
`;
  }, [model, maxContextLen, concurrency]);

  if (loading) return <Card><Spin size="large" /></Card>;
  if (err) return <Alert type="error" showIcon message="模型库加载失败" description={err} />;
  if (!model) return <Alert type="warning" showIcon message="未找到模型" />;

  return (
    <Card title={`部署 ${model.name}`}>
      <Steps
        current={step}
        items={[{ title: '确认模型' }, { title: '填 SLA' }, { title: '评估与确认' }]}
        style={{ marginBottom: 24, maxWidth: 640 }}
      />

      {step === 0 && (
        <div style={{ maxWidth: 560 }}>
          <Alert type="info" showIcon style={{ marginBottom: 20 }}
            message="模型配置已固定"
            description={
              <div style={{ fontSize: 13 }}>
                <p>引擎：{model.deploy.engine}</p>
                <p>量化：{model.deploy.dtype}</p>
                <p>权重路径：{model.deploy.weightPath}</p>
                <p>目标卡型：{model.deploy.gpuProduct} ({model.deploy.gpuMemGiB}GB)</p>
              </div>
            }
          />
          <Form layout="vertical">
            <Form.Item label="切换模型">
              <Select
                value={selectedId}
                onChange={setSelectedId}
                options={models.map((m) => ({ value: m.id, label: `${m.name}（${m.paramsB}B）` }))}
              />
            </Form.Item>
          </Form>
        </div>
      )}

      {step === 1 && (
        <Form layout="vertical" style={{ maxWidth: 560 }}>
          <Alert type="info" showIcon style={{ marginBottom: 20 }}
            message="只需调整服务等级目标（SLA），引擎和量化由模型卡片固定"
          />
          <Form.Item label={`最大上下文长度：${maxContextLen}（模型上限 ${model.contextLen}）`}>
            <InputNumber
              min={1024} max={model.contextLen} step={1024}
              value={maxContextLen} onChange={(v) => setMaxContextLen(v ?? 8192)}
              style={{ width: 200 }}
            />
          </Form.Item>
          <Form.Item label={`目标并发：${concurrency}`}>
            <InputNumber
              min={1} max={512}
              value={concurrency} onChange={(v) => setConcurrency(v ?? 16)}
              style={{ width: 200 }}
            />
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
            description={`固定配置：${model.deploy.engine} · ${model.deploy.dtype} · ${model.deploy.gpuProduct} ${model.deploy.gpuMemGiB}GB`}
          />
          <Table<PlanRow>
            rowKey="tp"
            size="small"
            loading={evaluating}
            dataSource={plans}
            pagination={false}
            columns={[
              { title: '方案', render: (_, r) => <span>TP{r.tp} · {model.deploy.gpuProduct} × {r.tp}</span> },
              {
                title: '可行性',
                render: (_, r) =>
                  r.error ? <Tag color="red">评估失败</Tag> : r.est?.fits ? <Tag color="green">可部署</Tag> : <Tag color="orange">超出容量</Tag>,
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
                  <input type="radio" checked={tp === r.tp} disabled={!r.est?.fits} onChange={() => setTp(r.tp)} />
                ),
              },
            ]}
          />
          <Row gutter={16} style={{ marginTop: 16 }}>
            <Col span={14}>
              <Card size="small" title="InferenceDeployment YAML 预览">
                <Typography.Paragraph>
                  <pre style={{ background: 'var(--kd-panel)', color: 'var(--kd-text)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>{yamlPreview}</pre>
                </Typography.Paragraph>
              </Card>
            </Col>
            <Col span={10}>
              <Card size="small" title="确认部署">
                <p><strong>模型：</strong>{model.name}</p>
                <p><strong>引擎：</strong>{model.deploy.engine} · {model.deploy.dtype}</p>
                <p><strong>方案：</strong>TP{tp} · {model.deploy.gpuProduct}</p>
                <p><strong>SLA：</strong>ctx={maxContextLen} · 并发={concurrency}</p>
                {deployed ? (
                  <Alert type="success" showIcon message={`已创建 ${deployed}`} />
                ) : (
                  <Button
                    type="primary"
                    loading={deploying}
                    disabled={!plans.some((p) => p.est?.fits)}
                    onClick={runDeploy}
                    style={{ background: 'linear-gradient(135deg,#6366f1,#38bdf8)', border: 'none', fontWeight: 600 }}
                  >
                    一键部署
                  </Button>
                )}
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
