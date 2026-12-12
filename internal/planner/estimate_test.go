package planner

import (
	"math"
	"testing"
)

var qwen3_32B = ModelArch{
	NumLayers: 64, HiddenSize: 5120, NumAttentionHeads: 64, NumKVHeads: 8, HeadDim: 128,
	TotalParams: 32_800_000_000,
}

var deepseekV3 = ModelArch{
	NumLayers: 61, HiddenSize: 7168, NumAttentionHeads: 128, NumKVHeads: 128,
	KVLoraRank: 512, QKRopeHeadDim: 64, TotalParams: 671_000_000_000,
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.05 }

func TestKVBytesPerToken(t *testing.T) {
	if got := KVBytesPerToken(qwen3_32B, 2); got != 2*64*8*128*2 {
		t.Fatalf("GQA kv bytes/token = %d", got)
	}
	if got := KVBytesPerToken(deepseekV3, 2); got != 61*(512+64)*2 {
		t.Fatalf("MLA kv bytes/token = %d", got)
	}
}

func TestEstimateQwen3TP4(t *testing.T) {
	e, err := EstimateMemory(EstimateRequest{
		Arch: qwen3_32B, WeightDType: "bf16",
		MaxContextLen: 32768, Concurrency: 32,
		TensorParallel: 4, GPUMemGiB: 80,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 32.8e9 * 2 B / 4 = 15.27 GiB; KV 256 KiB/token * 524288 tokens / 4 = 32 GiB.
	if !near(e.WeightsGiB, 15.27) || !near(e.KVGiB, 32) {
		t.Fatalf("weights=%.2f kv=%.2f", e.WeightsGiB, e.KVGiB)
	}
	if !near(e.OverheadGiB, 2+1.527) || !e.Fits || e.GPUsPerReplica != 4 {
		t.Fatalf("unexpected estimate %+v", e)
	}
}

func TestEstimateTPBeyondKVHeadsReplicatesKV(t *testing.T) {
	base := EstimateRequest{Arch: qwen3_32B, WeightDType: "bf16", MaxContextLen: 8192, Concurrency: 8, GPUMemGiB: 80}
	tp8, tp16 := base, base
	tp8.TensorParallel, tp16.TensorParallel = 8, 16
	e8, _ := EstimateMemory(tp8)
	e16, err := EstimateMemory(tp16)
	if err != nil {
		t.Fatal(err)
	}
	if !near(e8.KVGiB, e16.KVGiB) {
		t.Fatalf("KV should stop shrinking past kv heads: tp8=%.2f tp16=%.2f", e8.KVGiB, e16.KVGiB)
	}
}

func TestEstimateMLAKVNotShardedByTP(t *testing.T) {
	e, err := EstimateMemory(EstimateRequest{
		Arch: deepseekV3, WeightDType: "fp8", MaxContextLen: 32768, Concurrency: 16,
		TensorParallel: 8, PipelineParallel: 2, GPUMemGiB: 80,
	})
	if err != nil {
		t.Fatal(err)
	}
	// KV dtype defaults to the fp8 weight dtype: 70272/2 B/token * 262144 tokens / PP2.
	wantKV := float64(61*(512+64)) * 262144 / 2 / giB
	if !near(e.KVGiB, wantKV) || !near(e.WeightsGiB, 671e9/16/giB) {
		t.Fatalf("kv=%.2f want %.2f weights=%.2f", e.KVGiB, wantKV, e.WeightsGiB)
	}
	if !e.Fits {
		t.Fatalf("expected fit: %+v", e)
	}
}

func TestEstimateRejectsIndivisibleTP(t *testing.T) {
	_, err := EstimateMemory(EstimateRequest{
		Arch: qwen3_32B, WeightDType: "bf16", MaxContextLen: 4096, Concurrency: 1,
		TensorParallel: 3, GPUMemGiB: 80,
	})
	if err == nil {
		t.Fatal("expected error for TP=3")
	}
}

func TestInt4WeightsKeepBF16KV(t *testing.T) {
	e, err := EstimateMemory(EstimateRequest{
		Arch: qwen3_32B, WeightDType: "int4", MaxContextLen: 4096, Concurrency: 1, GPUMemGiB: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.KVBytesPerToken != KVBytesPerToken(qwen3_32B, 2) {
		t.Fatalf("int4 weights should default KV to bf16, got %d B/token", e.KVBytesPerToken)
	}
}
