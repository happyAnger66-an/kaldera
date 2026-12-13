// Package cluster builds an informer-backed snapshot of nodes, GPUs, HyperNodes
// and Volcano queues.
package cluster

import (
	"context"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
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
	// TotalByProduct aggregates free GPUs per GPU product.
	FreeByProduct map[string]float64 `json:"freeByProduct"`
}

var queueGVK = schema.GroupVersionResource{Group: "scheduling.volcano.sh", Version: "v1beta1", Resource: "queues"}

// Snapshotter captures cluster state.
type Snapshotter struct {
	kube    kubernetes.Interface
	dyn     dynamic.Interface
	mu      sync.RWMutex
	product map[string]string // node name -> GPU product override
}

// New returns a Snapshotter backed by the given clients.
func New(kube kubernetes.Interface, dyn dynamic.Interface) *Snapshotter {
	return &Snapshotter{kube: kube, dyn: dyn, product: map[string]string{}}
}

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

	used := map[string]map[string]float64{} // node -> resource -> count
	for _, p := range pods.Items {
		if p.Spec.NodeName == "" || terminal(p) {
			continue
		}
		for _, c := range p.Spec.Containers {
			for res, q := range c.Resources.Requests {
				rn := string(res)
				if !isGPU(rn) {
					continue
				}
				if used[p.Spec.NodeName] == nil {
					used[p.Spec.NodeName] = map[string]float64{}
				}
				used[p.Spec.NodeName][rn] += float64(q.Value())
			}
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
			snap.Nodes = append(snap.Nodes, NodeGPU{
				Name: n.Name, Product: product, Total: total, Free: free,
				Used: total - free, Resource: rn,
			})
			snap.FreeByProduct[product] += free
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

func gpuProduct(n *corev1.Node) string {
	for k, v := range n.Labels {
		if strings.Contains(k, "gpu.product") || strings.Contains(k, "gpu.model") {
			return v
		}
	}
	return "gpu"
}

func listOpts() metav1.ListOptions { return metav1.ListOptions{} }
