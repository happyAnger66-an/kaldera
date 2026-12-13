package deploy

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/r-infra/kaldera/api/v1alpha1"
)

func testDeployment() *v1alpha1.InferenceDeployment {
	return &v1alpha1.InferenceDeployment{
		ObjectMeta: metav1.ObjectMeta{Name: "qwen3-0-6b", Namespace: "default"},
		Spec: v1alpha1.InferenceDeploymentSpec{
			Model: v1alpha1.ModelSpec{
				Name:  "Qwen/Qwen3-0.6B",
				DType: "bf16",
			},
			Engine: v1alpha1.EngineSpec{
				Type: v1alpha1.EngineVLLM,
				Args: []string{"--gpu-memory-utilization=0.80", "--enforce-eager"},
			},
			Serving: v1alpha1.ServingSpec{
				MaxContextLen:     8192,
				TargetConcurrency: 8,
				Mode:              v1alpha1.ServingAggregated,
				Replicas:          v1alpha1.ReplicaBounds{Min: 1, Max: 1},
			},
			Placement: v1alpha1.PlacementSpec{Queue: "default", AcquireMode: v1alpha1.AcquireDirect},
			Route:     v1alpha1.RouteSpec{Enabled: true},
		},
	}
}

func TestRenderProducesThreeObjects(t *testing.T) {
	objs, err := Render(testDeployment())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if objs.ModelServing == nil || objs.ModelServer == nil || objs.ModelRoute == nil {
		t.Fatalf("expected all three objects, got %+v", objs)
	}
}

func TestRenderModelServingShape(t *testing.T) {
	objs, _ := Render(testDeployment())
	ms := objs.ModelServing

	if ms["apiVersion"] != "workload.serving.volcano.sh/v1alpha1" {
		t.Fatalf("apiVersion = %v", ms["apiVersion"])
	}
	if ms["kind"] != "ModelServing" {
		t.Fatalf("kind = %v", ms["kind"])
	}
	spec := ms["spec"].(map[string]any)
	if spec["schedulerName"] != "volcano" {
		t.Fatalf("schedulerName = %v", spec["schedulerName"])
	}
	if spec["replicas"] != int64(1) {
		t.Fatalf("replicas = %v (%T)", spec["replicas"], spec["replicas"])
	}
	// Walk to the container to verify engine wiring.
	roles := spec["template"].(map[string]any)["roles"].([]any)
	entry := roles[0].(map[string]any)["entryTemplate"].(map[string]any)
	podSpec := entry["spec"].(map[string]any)
	if podSpec["runtimeClassName"] != "nvidia" {
		t.Fatalf("runtimeClassName = %v", podSpec["runtimeClassName"])
	}
	c := podSpec["containers"].([]any)[0].(map[string]any)
	if c["image"] != engineImages[v1alpha1.EngineVLLM] {
		t.Fatalf("image = %v", c["image"])
	}
	args := c["args"].([]any)
	assertArg(t, args, "--served-model-name=Qwen/Qwen3-0.6B")
	assertArg(t, args, "--max-model-len=8192")
	assertArg(t, args, "--enforce-eager") // user arg appended
	res := c["resources"].(map[string]any)["limits"].(map[string]any)
	if res["nvidia.com/gpu"] != "1" {
		t.Fatalf("gpu limit = %v", res["nvidia.com/gpu"])
	}
}

func TestRenderModelServerAndRoute(t *testing.T) {
	objs, _ := Render(testDeployment())
	srv := objs.ModelServer["spec"].(map[string]any)
	if srv["model"] != "Qwen/Qwen3-0.6B" {
		t.Fatalf("model = %v", srv["model"])
	}
	if srv["inferenceEngine"] != "vLLM" {
		t.Fatalf("inferenceEngine = %v", srv["inferenceEngine"])
	}
	route := objs.ModelRoute["spec"].(map[string]any)
	if route["modelName"] != "qwen3-0-6b" { // deployment name is the public alias
		t.Fatalf("modelName = %v", route["modelName"])
	}
}

func TestRenderRouteDisabled(t *testing.T) {
	d := testDeployment()
	d.Spec.Route.Enabled = false
	objs, err := Render(d)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if objs.ModelRoute != nil {
		t.Fatalf("expected no ModelRoute when route disabled")
	}
	if objs.ModelServing == nil || objs.ModelServer == nil {
		t.Fatalf("serving/server must still render")
	}
}

func TestRenderValidation(t *testing.T) {
	d := testDeployment()
	d.Spec.Model.Name = ""
	if _, err := Render(d); err == nil {
		t.Fatal("expected error for empty model name")
	}
	d = testDeployment()
	d.Spec.Serving.Replicas.Min = 0
	if _, err := Render(d); err == nil {
		t.Fatal("expected error for replicas.min < 1")
	}
}

func assertArg(t *testing.T, args []any, want string) {
	t.Helper()
	for _, a := range args {
		if a == want {
			return
		}
	}
	t.Fatalf("arg %q not found in %v", want, args)
}
