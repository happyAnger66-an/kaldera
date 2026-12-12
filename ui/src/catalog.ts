import type { ModelArch } from './api';

export interface CatalogModel {
  id: string;
  name: string;
  paramsB: number;
  arch: ModelArch;
  engine: string;
  desc: string;
}

export const MODELS: CatalogModel[] = [
  {
    id: 'qwen3-0.6b',
    name: 'Qwen/Qwen3-0.6B',
    paramsB: 0.6,
    engine: 'vLLM',
    desc: '小模型，适合联调与冒烟测试（5000pro 已实测）',
    arch: { numLayers: 28, hiddenSize: 1024, numAttentionHeads: 16, numKVHeads: 8, totalParams: 600_000_000 },
  },
  {
    id: 'qwen3-8b',
    name: 'Qwen/Qwen3-8B',
    paramsB: 8.2,
    engine: 'vLLM',
    desc: '单卡 72GB 可承载的内部 API 级模型',
    arch: { numLayers: 36, hiddenSize: 4096, numAttentionHeads: 32, numKVHeads: 8, totalParams: 8_200_000_000 },
  },
  {
    id: 'qwen3-32b',
    name: 'Qwen/Qwen3-32B',
    paramsB: 32.8,
    engine: 'vLLM',
    desc: 'TP4 单机部署的典型蒸馏/打标模型',
    arch: { numLayers: 64, hiddenSize: 5120, numAttentionHeads: 64, numKVHeads: 8, headDim: 128, totalParams: 32_800_000_000 },
  },
  {
    id: 'deepseek-v3',
    name: 'deepseek-ai/DeepSeek-V3',
    paramsB: 671,
    engine: 'vLLM',
    desc: 'MLA 架构示例（kvLoraRank=512），多机 TP8+',
    arch: { numLayers: 61, hiddenSize: 7168, numAttentionHeads: 128, numKVHeads: 128, kvLoraRank: 512, qkRopeHeadDim: 64, totalParams: 671_000_000_000 },
  },
];

export interface GpuType {
  name: string;
  memGiB: number;
}

export const GPU_TYPES: GpuType[] = [
  { name: 'RTX PRO 5000 72GB（5000pro 实测卡）', memGiB: 72 },
  { name: 'H800 80GB', memGiB: 80 },
  { name: 'A800 80GB', memGiB: 80 },
  { name: 'H20 96GB', memGiB: 96 },
];
