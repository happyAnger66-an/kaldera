package cluster

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestClassifyPod(t *testing.T) {
	cases := []struct {
		name   string
		labels map[string]string
		pod    string
		want   string
	}{
		{"kthena serving label", map[string]string{"modelserving.workload.serving.volcano.sh/name": "x"}, "x-server-0-0", "serving"},
		{"volcano job label", map[string]string{"volcano.sh/job-name": "train-1"}, "train-1-worker-0", "training"},
		{"vllm name hint", nil, "qwen-server-0-0", "serving"},
		{"plain trainer", nil, "deepspeed-worker-3", "training"},
	}
	for _, c := range cases {
		p := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: c.pod, Labels: c.labels}}
		if got := classifyPod(p); got != c.want {
			t.Errorf("%s: classifyPod = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestIsGPU(t *testing.T) {
	if !isGPU("nvidia.com/gpu") {
		t.Fatal("nvidia.com/gpu should be a GPU resource")
	}
	if isGPU("cpu") || isGPU("memory") {
		t.Fatal("cpu/memory are not GPU resources")
	}
}

func TestGPUProduct(t *testing.T) {
	n := &corev1.Node{ObjectMeta: metav1.ObjectMeta{
		Labels: map[string]string{"nvidia.com/gpu.product": "RTX-PRO-5000"},
	}}
	if got := gpuProduct(n); got != "RTX-PRO-5000" {
		t.Fatalf("gpuProduct = %q", got)
	}
	n2 := &corev1.Node{}
	if got := gpuProduct(n2); got != "gpu" {
		t.Fatalf("gpuProduct fallback = %q", got)
	}
}

func TestQuantityToFloat(t *testing.T) {
	q := resource.MustParse("6")
	if got := float64(q.Value()); got != 6 {
		t.Fatalf("quantity = %v", got)
	}
}
