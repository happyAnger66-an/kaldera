// Kaldera REST API 客户端。当前后端已实现的接口：POST /api/v1/estimate。
export interface ModelArch {
  numLayers: number;
  hiddenSize: number;
  numAttentionHeads: number;
  numKVHeads: number;
  headDim?: number;
  kvLoraRank?: number;
  qkRopeHeadDim?: number;
  totalParams: number;
}

export interface EstimateRequest {
  arch: ModelArch;
  weightDType: string;
  kvDType?: string;
  maxContextLen: number;
  concurrency: number;
  kvFill?: number;
  tensorParallel: number;
  pipelineParallel?: number;
  gpuMemGiB: number;
}

export interface Estimate {
  weightsGiB: number;
  kvGiB: number;
  overheadGiB: number;
  needGiB: number;
  capacityGiB: number;
  fits: boolean;
  kvBytesPerToken: number;
  gpusPerReplica: number;
}

export async function estimate(req: EstimateRequest): Promise<Estimate> {
  const resp = await fetch('/api/v1/estimate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  });
  if (!resp.ok) {
    const body = await resp.text();
    throw new Error(`estimate failed: ${resp.status} ${body}`);
  }
  return (await resp.json()) as Estimate;
}

export interface NodeGPU {
  name: string;
  product: string;
  total: number;
  free: number;
  used: number;
  training: number;
  serving: number;
  resource: string;
}

export interface Queue {
  name: string;
  weight: number;
}

export interface ClusterSnapshot {
  nodes: NodeGPU[];
  queues: Queue[];
  freeByProduct: Record<string, number>;
  totals: { total: number; free: number; training: number; serving: number };
  history?: { t: number; usedPct: number }[];
}

export async function clusterSnapshot(): Promise<ClusterSnapshot> {
  const resp = await fetch('/api/v1/cluster/snapshot');
  if (!resp.ok) {
    const body = await resp.text();
    throw new Error(`snapshot failed: ${resp.status} ${body}`);
  }
  return (await resp.json()) as ClusterSnapshot;
}

export interface DeploymentSummary {
  name: string;
  namespace: string;
  model: string;
  engine: string;
  phase: string;
  ready: number;
  desired: number;
  endpoint?: string;
  age: string;
}

export async function listDeployments(): Promise<DeploymentSummary[]> {
  const resp = await fetch('/api/v1/deployments');
  if (!resp.ok) {
    const body = await resp.text();
    throw new Error(`deployments failed: ${resp.status} ${body}`);
  }
  const d = (await resp.json()) as { deployments: DeploymentSummary[] };
  return d.deployments || [];
}

export interface CatalogModel {
  id: string;
  name: string;
  paramsB: number;
  topology: string;
  attention: string;
  contextLen: number;
  hiddenSize: number;
  desc: string;
  deploy: {
    engine: string;
    dtype: string;
    weightPath: string;
    gpuProduct: string;
    gpuMemGiB: number;
    maxContextLen: number;
    targetConcurrency: number;
  };
  arch: {
    numLayers: number;
    hiddenSize: number;
    numAttentionHeads: number;
    numKVHeads: number;
    headDim?: number;
    kvLoraRank?: number;
    qkRopeHeadDim?: number;
    totalParams: number;
  };
}

export async function fetchCatalog(): Promise<CatalogModel[]> {
  const resp = await fetch('/api/v1/catalog');
  if (!resp.ok) {
    const body = await resp.text();
    throw new Error(`catalog failed: ${resp.status} ${body}`);
  }
  const d = (await resp.json()) as { models: CatalogModel[] };
  return d.models || [];
}

export interface CreateDeploymentRequest {
  name: string;
  namespace?: string;
  modelName: string;
  modelURI: string;
  dtype?: string;
  engine?: string;
  maxContextLen: number;
  targetConcurrency: number;
  tensorParallel: number;
  gpuProduct: string;
}

export async function createDeployment(req: CreateDeploymentRequest): Promise<{ name: string; namespace: string; uid: string }> {
  const resp = await fetch('/api/v1/deployments', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  });
  if (!resp.ok) {
    const body = await resp.text();
    throw new Error(`deploy failed: ${resp.status} ${body}`);
  }
  return (await resp.json()) as { name: string; namespace: string; uid: string };
}
