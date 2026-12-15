package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

var inferenceDeploymentGVR = schema.GroupVersionResource{
	Group:    "kaldera.io",
	Version:  "v1alpha1",
	Resource: "inferencedeployments",
}

// deploymentsHandler serves the live InferenceDeployment list and creates new ones.
type deploymentsHandler struct {
	dyn dynamic.Interface
}

type deploymentSummary struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Model     string `json:"model"`
	Engine    string `json:"engine"`
	Phase     string `json:"phase"`
	Ready     int32  `json:"ready"`
	Desired   int32  `json:"desired"`
	Endpoint  string `json:"endpoint,omitempty"`
	Age       string `json:"age"`
}

// sanitizeName converts a model id or name into a valid DNS-1035 label.
// "qwen3-0.6b" -> "qwen3-0-6b", "Qwen/Qwen3-0.6B" -> "qwen-qwen3-0-6b"
func sanitizeName(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			b.WriteRune(c)
		case c == '-', c == '/', c == '_', c == '.', c == ' ':
			b.WriteByte('-')
		}
	}
	out := b.String()
	// collapse dashes, trim leading/trailing dashes
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	out = strings.Trim(out, "-")
	// must start with a letter
	if out != "" && (out[0] < 'a' || out[0] > 'z') {
		out = "m" + out
	}
	if out == "" {
		out = "unnamed"
	}
	return out
}

func (h *deploymentsHandler) list(w http.ResponseWriter) {
	list, err := h.dyn.Resource(inferenceDeploymentGVR).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := []deploymentSummary{}
	for _, item := range list.Items {
		out = append(out, summarize(&item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"deployments": out})
}

func summarize(u *unstructured.Unstructured) deploymentSummary {
	s := deploymentSummary{Name: u.GetName(), Namespace: u.GetNamespace()}
	s.Model, _, _ = unstructured.NestedString(u.Object, "spec", "model", "name")
	s.Engine, _, _ = unstructured.NestedString(u.Object, "spec", "engine", "type")
	s.Phase, _, _ = unstructured.NestedString(u.Object, "status", "phase")
	s.Endpoint, _, _ = unstructured.NestedString(u.Object, "status", "endpoint")
	ready, _, _ := unstructured.NestedInt64(u.Object, "status", "replicas", "ready")
	desired, _, _ := unstructured.NestedInt64(u.Object, "status", "replicas", "desired")
	s.Ready, s.Desired = int32(ready), int32(desired)
	if t := u.GetCreationTimestamp(); !t.IsZero() {
		s.Age = metav1.Now().Sub(t.Time).Round(0).String()
	}
	return s
}

// createRequest is the body for POST /api/v1/deployments.
type createRequest struct {
	Name              string `json:"name"`
	Namespace         string `json:"namespace"`
	ModelName         string `json:"modelName"`
	ModelURI          string `json:"modelURI"`
	DType             string `json:"dtype"`
	Engine            string `json:"engine"`
	MaxContextLen     int    `json:"maxContextLen"`
	TargetConcurrency int    `json:"targetConcurrency"`
	TensorParallel    int    `json:"tensorParallel"`
	GPUProduct        string `json:"gpuProduct"`
}

// create builds an InferenceDeployment CR from the request and applies it.
func (h *deploymentsHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.Name == "" || req.ModelName == "" || req.ModelURI == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, modelName, modelURI are required"})
		return
	}
	// K8s resource names must be DNS-1035: lowercase alphanumeric or '-', start
	// with a letter, end with alphanumeric. Sanitize the deployment name.
	req.Name = sanitizeName(req.Name)
	if req.Namespace == "" {
		req.Namespace = "default"
	}
	if req.DType == "" {
		req.DType = "bf16"
	}
	if req.Engine == "" {
		req.Engine = "vllm"
	}

	obj := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "kaldera.io/v1alpha1",
		"kind":       "InferenceDeployment",
		"metadata": map[string]any{
			"name":      req.Name,
			"namespace": req.Namespace,
		},
		"spec": map[string]any{
			"model": map[string]any{
				"name":   req.ModelName,
				"source": map[string]any{"uri": req.ModelURI},
				"dtype":  req.DType,
			},
			"engine": map[string]any{
				"type": req.Engine,
			},
			"serving": map[string]any{
				"maxContextLen":     req.MaxContextLen,
				"targetConcurrency": req.TargetConcurrency,
				"mode":              "aggregated",
				"replicas":          map[string]any{"min": 1, "max": 1},
			},
			"placement": map[string]any{
				"queue":       "default",
				"acquireMode": "direct",
				"gpuProducts": []string{req.GPUProduct},
			},
			"route": map[string]any{
				"enabled": true,
			},
		},
	}}

	created, err := h.dyn.Resource(inferenceDeploymentGVR).Namespace(req.Namespace).Create(context.Background(), obj, metav1.CreateOptions{})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"name":      created.GetName(),
		"namespace": created.GetNamespace(),
		"uid":       created.GetUID(),
	})
}
