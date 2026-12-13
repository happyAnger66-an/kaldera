package planner

import "testing"

var qwen3_0_6b = ModelArch{
	NumLayers: 28, HiddenSize: 1024, NumAttentionHeads: 16, NumKVHeads: 8, HeadDim: 128,
	TotalParams: 600_000_000,
}

func TestEnumerateSmallModelSingleGPU(t *testing.T) {
	layouts, err := EnumerateLayouts(LayoutRequest{
		Arch: qwen3_0_6b, WeightDType: "bf16",
		MaxContextLen: 8192, Concurrency: 8,
		GPUMemGiB: 24, GPUsPerNode: 8,
	})
	if err != nil {
		t.Fatalf("EnumerateLayouts: %v", err)
	}
	if len(layouts) == 0 {
		t.Fatal("expected at least one feasible layout")
	}
	if layouts[0].GPUsPerReplica != 1 {
		t.Fatalf("cheapest layout should use 1 GPU, got %+v", layouts[0])
	}
	for _, l := range layouts {
		if !l.Fits {
			t.Fatalf("returned layout does not fit: %+v", l)
		}
		if l.HeadroomGiB != round2(l.CapacityGiB-l.NeedGiB) {
			t.Fatalf("inconsistent headroom: %+v", l)
		}
	}
}

func TestEnumerateLargeModelNeedsMultiGPU(t *testing.T) {
	// 32B bf16 on 24GB cards: 1 GPU cannot hold weights, must shard.
	layouts, err := EnumerateLayouts(LayoutRequest{
		Arch: qwen3_32B, WeightDType: "bf16",
		MaxContextLen: 8192, Concurrency: 8,
		GPUMemGiB: 24, GPUsPerNode: 8,
	})
	if err != nil {
		t.Fatalf("EnumerateLayouts: %v", err)
	}
	if len(layouts) == 0 {
		t.Fatal("expected feasible layouts for 32B via TP")
	}
	if layouts[0].GPUsPerReplica < 2 {
		t.Fatalf("32B bf16 should need >=2 GPUs on 24GB cards, got %+v", layouts[0])
	}
}

func TestEnumerateSkipsInfeasibleTP(t *testing.T) {
	// 32 attention heads: TP=... 1,2,4,8,16,32 divide it; ensure no layout has
	// a TP that fails the divisibility check (they're silently skipped).
	layouts, err := EnumerateLayouts(LayoutRequest{
		Arch: qwen3_0_6b, WeightDType: "bf16",
		MaxContextLen: 8192, Concurrency: 8,
		GPUMemGiB: 24, GPUsPerNode: 8, MaxGPUsPerReplica: 8,
	})
	if err != nil {
		t.Fatalf("EnumerateLayouts: %v", err)
	}
	for _, l := range layouts {
		if qwen3_0_6b.NumAttentionHeads%l.TensorParallel != 0 {
			t.Fatalf("layout with non-dividing TP leaked through: %+v", l)
		}
	}
}

func TestEnumerateOrderedByCost(t *testing.T) {
	layouts, err := EnumerateLayouts(LayoutRequest{
		Arch: qwen3_0_6b, WeightDType: "bf16",
		MaxContextLen: 8192, Concurrency: 8,
		GPUMemGiB: 24, GPUsPerNode: 8,
	})
	if err != nil {
		t.Fatalf("EnumerateLayouts: %v", err)
	}
	for i := 1; i < len(layouts); i++ {
		if layouts[i].GPUsPerReplica < layouts[i-1].GPUsPerReplica {
			t.Fatalf("layouts not ordered by GPU count: %+v", layouts)
		}
	}
}
