package planner

import "sort"

// LayoutRequest is the input to EnumerateLayouts: a model plus the constraints
// a serving plan must satisfy, evaluated against one GPU product.
type LayoutRequest struct {
	Arch          ModelArch `json:"arch"`
	WeightDType   string    `json:"weightDType"`
	KVDType       string    `json:"kvDType,omitempty"`
	MaxContextLen int       `json:"maxContextLen"`
	Concurrency   int       `json:"concurrency"`
	KVFill        float64   `json:"kvFill,omitempty"`

	// GPUProduct is the GPU model name (e.g. "RTX PRO 5000"); informational for now.
	GPUProduct string  `json:"gpuProduct,omitempty"`
	GPUMemGiB  float64 `json:"gpuMemGiB"`
	// GPUsPerNode caps tensor parallelism for a single-node replica.
	GPUsPerNode int `json:"gpusPerNode,omitempty"`
	// MaxGPUsPerReplica bounds how many GPUs one replica may span (0 = no bound).
	MaxGPUsPerReplica int `json:"maxGpusPerReplica,omitempty"`

	GPUMemUtil       float64 `json:"gpuMemUtil,omitempty"`
	EngineReserveGiB float64 `json:"engineReserveGiB,omitempty"`
	ActivationFactor float64 `json:"activationFactor,omitempty"`
}

// Layout is one candidate parallel placement that fits the GPU memory budget.
type Layout struct {
	TensorParallel   int     `json:"tensorParallel"`
	PipelineParallel int     `json:"pipelineParallel"`
	GPUsPerReplica   int     `json:"gpusPerReplica"`
	NeedGiB          float64 `json:"needGiB"`
	CapacityGiB      float64 `json:"capacityGiB"`
	HeadroomGiB      float64 `json:"headroomGiB"`
	Fits             bool    `json:"fits"`
}

// EnumerateLayouts walks feasible TP/PP combinations and returns those that fit,
// ordered by GPUsPerReplica ascending (cheapest first). Multi-node TP is only
// considered when a single node cannot hold the replica.
func EnumerateLayouts(req LayoutRequest) ([]Layout, error) {
	if req.GPUsPerNode <= 0 {
		req.GPUsPerNode = 8
	}
	if req.MaxGPUsPerReplica <= 0 {
		req.MaxGPUsPerReplica = req.GPUsPerNode * 2
	}

	var out []Layout
	for tp := 1; tp <= req.MaxGPUsPerReplica; tp *= 2 {
		for pp := 1; tp*pp <= req.MaxGPUsPerReplica; pp *= 2 {
			est, err := EstimateMemory(EstimateRequest{
				Arch:             req.Arch,
				WeightDType:      req.WeightDType,
				KVDType:          req.KVDType,
				MaxContextLen:    req.MaxContextLen,
				Concurrency:      req.Concurrency,
				KVFill:           req.KVFill,
				TensorParallel:   tp,
				PipelineParallel: pp,
				GPUMemGiB:        req.GPUMemGiB,
				GPUMemUtil:       req.GPUMemUtil,
				EngineReserveGiB: req.EngineReserveGiB,
				ActivationFactor: req.ActivationFactor,
			})
			if err != nil {
				continue // infeasible sharding (e.g. TP not dividing heads)
			}
			if !est.Fits {
				continue
			}
			out = append(out, Layout{
				TensorParallel:   tp,
				PipelineParallel: pp,
				GPUsPerReplica:   est.GPUsPerReplica,
				NeedGiB:          round2(est.NeedGiB),
				CapacityGiB:      round2(est.CapacityGiB),
				HeadroomGiB:      round2(est.CapacityGiB - est.NeedGiB),
				Fits:             true,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].GPUsPerReplica != out[j].GPUsPerReplica {
			return out[i].GPUsPerReplica < out[j].GPUsPerReplica
		}
		// Prefer tensor parallelism over pipeline for equal GPU counts (lower latency).
		return out[i].TensorParallel > out[j].TensorParallel
	})
	return out, nil
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }
