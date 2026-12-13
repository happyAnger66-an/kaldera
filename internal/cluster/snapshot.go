// Package cluster builds an informer-backed snapshot of nodes, GPUs, HyperNodes
// and Volcano queues.
package cluster

import (
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GPUResourcePrefix matches vendor GPU resource names such as nvidia.com/gpu.
const GPUResourcePrefix = "gpu"

// NodeGPU summarizes one node's GPU inventory.
type NodeGPU struct {
	Name     string  `json:"name"`
	Product  string  `json:"product"`
	Total    float64 `json:"total"`
	Free     float64 `json:"free"`
	Used     float64 `json:"used"`
	Training float64 `json:"training"` // GPUs held by training workloads
	Serving  float64 `json:"serving"`  // GPUs held by inference workloads
	Resource string  `json:"resource"` // e.g. "nvidia.com/gpu"
}

// Queue summarizes one Volcano queue.
type Queue struct {
	Name   string `json:"name"`
	Weight int32  `json:"weight"`
}

// Snapshot is a point-in-time view of cluster GPU capacity and queues.
type Snapshot struct {
	Nodes  []NodeGPU `json:"nodes"`
	Queues []Queue   `json:"queues"`
	// FreeByProduct aggregates free GPUs per GPU product.
	FreeByProduct map[string]float64 `json:"freeByProduct"`
	// Totals aggregates GPU counts across the cluster.
	Totals Totals `json:"totals"`
	// History is the recent utilization time series (oldest first), for sparklines.
	History []Sample `json:"history,omitempty"`
}

// Sample is one point of GPU utilization history.
type Sample struct {
	T       int64   `json:"t"` // unix seconds
	UsedPct float64 `json:"usedPct"`
}

// Totals aggregates GPU usage across all nodes.
type Totals struct {
	Total    float64 `json:"total"`
	Free     float64 `json:"free"`
	Training float64 `json:"training"`
	Serving  float64 `json:"serving"`
}

var queueGVK = schema.GroupVersionResource{Group: "scheduling.volcano.sh", Version: "v1beta1", Resource: "queues"}

// Capture lists nodes and queues and computes free GPU capacity.
// A GPU is counted free when its vendor resource is not requested by any
// non-terminal pod on the node.
func (s *Snapshotter) Capture(ctx context.Context) (*Snapshot, error) {
	nodes, err := s.kube.CoreV1().Nodes().List(ctx, listOpts())
	if err != nil {
		return nil, err
	}
	pods, err := s.kube.CoreV1().Pods("").List(ctx, listOpts())
	if err != nil {
		return nil, err
	}

	used := map[string]map[string]float64{}     // node -> resource -> count
	serving := map[string]map[string]float64{}  // node -> resource -> serving count
	training := map[string]map[string]float64{} // node -> resource -> training count
	for _, p := range pods.Items {
		if p.Spec.NodeName == "" || terminal(p) {
			continue
		}
		gpus := map[string]float64{}
		for _, c := range p.Spec.Containers {
			for res, q := range c.Resources.Requests {
				rn := string(res)
				if !isGPU(rn) {
					continue
				}
				gpus[rn] += float64(q.Value())
			}
		}
		if len(gpus) == 0 {
			continue
		}
		kind := classifyPod(&p)
		for rn, n := range gpus {
			if used[p.Spec.NodeName] == nil {
				used[p.Spec.NodeName] = map[string]float64{}
			}
			used[p.Spec.NodeName][rn] += n
			m := training
			if kind == "serving" {
				m = serving
			}
			if m[p.Spec.NodeName] == nil {
				m[p.Spec.NodeName] = map[string]float64{}
			}
			m[p.Spec.NodeName][rn] += n
		}
	}

	snap := &Snapshot{FreeByProduct: map[string]float64{}}
	for _, n := range nodes.Items {
		for res, q := range n.Status.Allocatable {
			rn := string(res)
			if !isGPU(rn) {
				continue
			}
			total := float64(q.Value())
			free := total - used[n.Name][rn]
			product := gpuProduct(&n)
			tr, sv := training[n.Name][rn], serving[n.Name][rn]
			snap.Nodes = append(snap.Nodes, NodeGPU{
				Name: n.Name, Product: product, Total: total, Free: free,
				Used: total - free, Training: tr, Serving: sv, Resource: rn,
			})
			snap.FreeByProduct[product] += free
			snap.Totals.Total += total
			snap.Totals.Free += free
			snap.Totals.Training += tr
			snap.Totals.Serving += sv
		}
	}

	if s.dyn != nil {
		if list, err := s.dyn.Resource(queueGVK).List(ctx, listOpts()); err == nil {
			for _, q := range list.Items {
				w, _, _ := unstructured.NestedInt64(q.Object, "spec", "weight")
				snap.Queues = append(snap.Queues, Queue{Name: q.GetName(), Weight: int32(w)})
			}
		}
	}
	return snap, nil
}

func terminal(p corev1.Pod) bool {
	return p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed
}

func isGPU(resource string) bool {
	return strings.Contains(resource, GPUResourcePrefix) && strings.Contains(resource, "/")
}

// classifyPod guesses whether a GPU-holding pod is inference or training.
// Heuristic: Volcano batch jobs and trainer pods are training; Kthena serving
// pods and anything exposing an HTTP inference port is serving.
func classifyPod(p *corev1.Pod) string {
	for k := range p.Labels {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "serving") || strings.Contains(lk, "inference") ||
			strings.Contains(lk, "modelserver") || strings.Contains(lk, "modelserving") {
			return "serving"
		}
		if strings.Contains(lk, "batch.volcano") || strings.Contains(lk, "training") ||
			strings.Contains(lk, "job-name") || strings.Contains(lk, "volcano.sh/job") {
			return "training"
		}
	}
	// Kthena serving pods carry the ModelServing name as a label; fall back to
	// pod-name hints.
	name := strings.ToLower(p.Name)
	if strings.Contains(name, "server") || strings.Contains(name, "serving") ||
		strings.Contains(name, "vllm") || strings.Contains(name, "sglang") {
		return "serving"
	}
	return "training"
}

func gpuProduct(n *corev1.Node) string {
	for k, v := range n.Labels {
		if strings.Contains(k, "gpu.product") || strings.Contains(k, "gpu.model") {
			return v
		}
	}
	return "gpu"
}

func listOpts() metav1.ListOptions { return metav1.ListOptions{} }
