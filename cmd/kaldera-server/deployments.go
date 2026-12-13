package main

import (
	"context"
	"net/http"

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

// deploymentsHandler serves the live InferenceDeployment list.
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
