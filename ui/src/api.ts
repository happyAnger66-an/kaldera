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
