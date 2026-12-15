// Package planner estimates GPU memory for an inference replica and, later,
// enumerates parallel layouts and checks them against a cluster snapshot.
package planner

import (
	"errors"
	"fmt"
	"strings"
)

const giB = 1 << 30

// ModelArch holds the fields of a HuggingFace config.json that drive memory use.
type ModelArch struct {
	NumLayers         int   `json:"numLayers" yaml:"numLayers"`
	HiddenSize        int   `json:"hiddenSize" yaml:"hiddenSize"`
	NumAttentionHeads int   `json:"numAttentionHeads" yaml:"numAttentionHeads"`
	NumKVHeads        int   `json:"numKVHeads" yaml:"numKVHeads"`
	HeadDim           int   `json:"headDim,omitempty" yaml:"headDim,omitempty"`
	KVLoraRank        int   `json:"kvLoraRank,omitempty" yaml:"kvLoraRank,omitempty"`
	QKRopeHeadDim     int   `json:"qkRopeHeadDim,omitempty" yaml:"qkRopeHeadDim,omitempty"`
	TotalParams       int64 `json:"totalParams" yaml:"totalParams"`
}

// IsMLA reports whether the model uses multi-head latent attention (DeepSeek V2/V3 style).
func (a ModelArch) IsMLA() bool { return a.KVLoraRank > 0 }

func (a ModelArch) headDim() int {
	if a.HeadDim > 0 {
		return a.HeadDim
	}
	return a.HiddenSize / a.NumAttentionHeads
}

func (a ModelArch) validate() error {
	switch {
	case a.NumLayers <= 0:
		return errors.New("numLayers must be > 0")
	case a.TotalParams <= 0:
		return errors.New("totalParams must be > 0")
	case !a.IsMLA() && (a.NumAttentionHeads <= 0 || a.NumKVHeads <= 0):
		return errors.New("numAttentionHeads and numKVHeads must be > 0")
	case !a.IsMLA() && a.headDim() <= 0:
		return errors.New("headDim or hiddenSize must be set")
	}
	return nil
}

// EstimateRequest describes one replica layout on one GPU type.
type EstimateRequest struct {
	Arch          ModelArch `json:"arch"`
	WeightDType   string    `json:"weightDType"`
	KVDType       string    `json:"kvDType,omitempty"`
	MaxContextLen int       `json:"maxContextLen"`
	Concurrency   int       `json:"concurrency"`
	// KVFill is the average fraction of maxContextLen occupied per running request.
	KVFill           float64 `json:"kvFill,omitempty"`
	TensorParallel   int     `json:"tensorParallel,omitempty"`
	PipelineParallel int     `json:"pipelineParallel,omitempty"`
	GPUMemGiB        float64 `json:"gpuMemGiB"`
	GPUMemUtil       float64 `json:"gpuMemUtil,omitempty"`
	// EngineReserveGiB covers CUDA graphs, workspaces and NCCL buffers per GPU.
	EngineReserveGiB float64 `json:"engineReserveGiB,omitempty"`
	// ActivationFactor scales per-GPU weight size to approximate activation peaks.
	ActivationFactor float64 `json:"activationFactor,omitempty"`
}

// Estimate is the per-GPU memory breakdown of a replica.
type Estimate struct {
	WeightsGiB  float64 `json:"weightsGiB"`
	KVGiB       float64 `json:"kvGiB"`
	OverheadGiB float64 `json:"overheadGiB"`
	NeedGiB     float64 `json:"needGiB"`
	CapacityGiB float64 `json:"capacityGiB"`
	Fits        bool    `json:"fits"`
	// KVBytesPerToken is for the whole replica, before sharding.
	KVBytesPerToken int64 `json:"kvBytesPerToken"`
	GPUsPerReplica  int   `json:"gpusPerReplica"`
}

// BytesPerElement returns the storage size of a dtype name such as "bf16" or "fp8".
func BytesPerElement(dtype string) (float64, error) {
	switch strings.ToLower(dtype) {
	case "fp32", "float32":
		return 4, nil
	case "bf16", "bfloat16", "fp16", "float16", "half", "auto", "":
		return 2, nil
	case "fp8", "fp8_e4m3", "fp8_e5m2", "int8":
		return 1, nil
	case "int4", "awq", "gptq", "fp4", "nvfp4", "mxfp4":
		return 0.5, nil
	}
	return 0, fmt.Errorf("unknown dtype %q", dtype)
}

func (r *EstimateRequest) applyDefaults() {
	if r.KVDType == "" {
		r.KVDType = r.WeightDType
		if b, err := BytesPerElement(r.WeightDType); err == nil && b < 1 {
			r.KVDType = "bf16"
		}
	}
	if r.KVFill <= 0 {
		r.KVFill = 0.5
	}
	if r.TensorParallel <= 0 {
		r.TensorParallel = 1
	}
	if r.PipelineParallel <= 0 {
		r.PipelineParallel = 1
	}
	if r.GPUMemUtil <= 0 {
		r.GPUMemUtil = 0.9
	}
	if r.EngineReserveGiB <= 0 {
		r.EngineReserveGiB = 2
	}
	if r.ActivationFactor <= 0 {
		r.ActivationFactor = 0.1
	}
}

// KVBytesPerToken returns KV cache bytes per token for the whole model.
func KVBytesPerToken(a ModelArch, kvBytes float64) int64 {
	if a.IsMLA() {
		return int64(float64(a.NumLayers*(a.KVLoraRank+a.QKRopeHeadDim)) * kvBytes)
	}
	return int64(float64(2*a.NumLayers*a.NumKVHeads*a.headDim()) * kvBytes)
}

// kvShards is how many ways TP splits the KV cache: GQA shards by KV head
// (replicated once TP exceeds the head count); MLA latents are replicated on every TP rank.
func kvShards(a ModelArch, tp int) int {
	if a.IsMLA() {
		return 1
	}
	return min(tp, a.NumKVHeads)
}

// EstimateMemory computes per-GPU memory for one replica.
func EstimateMemory(req EstimateRequest) (Estimate, error) {
	req.applyDefaults()
	if err := req.Arch.validate(); err != nil {
		return Estimate{}, err
	}
	if req.MaxContextLen <= 0 || req.Concurrency <= 0 {
		return Estimate{}, errors.New("maxContextLen and concurrency must be > 0")
	}
	if req.GPUMemGiB <= 0 {
		return Estimate{}, errors.New("gpuMemGiB must be > 0")
	}
	if !req.Arch.IsMLA() && req.Arch.NumAttentionHeads%req.TensorParallel != 0 {
		return Estimate{}, fmt.Errorf("numAttentionHeads %d not divisible by tensorParallel %d",
			req.Arch.NumAttentionHeads, req.TensorParallel)
	}
	wb, err := BytesPerElement(req.WeightDType)
	if err != nil {
		return Estimate{}, err
	}
	kb, err := BytesPerElement(req.KVDType)
	if err != nil {
		return Estimate{}, err
	}

	tp, pp := req.TensorParallel, req.PipelineParallel
	weights := float64(req.Arch.TotalParams) * wb / float64(tp*pp)
	perToken := KVBytesPerToken(req.Arch, kb)
	tokens := float64(req.MaxContextLen) * float64(req.Concurrency) * req.KVFill
	kv := float64(perToken) * tokens / float64(kvShards(req.Arch, tp)*pp)

	e := Estimate{
		WeightsGiB:      weights / giB,
		KVGiB:           kv / giB,
		KVBytesPerToken: perToken,
		GPUsPerReplica:  tp * pp,
		CapacityGiB:     req.GPUMemGiB * req.GPUMemUtil,
	}
	e.OverheadGiB = req.EngineReserveGiB + req.ActivationFactor*e.WeightsGiB
	e.NeedGiB = e.WeightsGiB + e.KVGiB + e.OverheadGiB
	e.Fits = e.NeedGiB <= e.CapacityGiB
	return e, nil
}
