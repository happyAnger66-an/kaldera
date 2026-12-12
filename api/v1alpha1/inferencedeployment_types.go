// Package v1alpha1 contains the kaldera.io/v1alpha1 API types.
// +groupName=kaldera.io
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// InferenceDeployment is the desired state of one model service.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=infd
// +kubebuilder:printcolumn:name="Model",type=string,JSONPath=`.spec.model.name`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.replicas.ready`
type InferenceDeployment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   InferenceDeploymentSpec   `json:"spec"`
	Status InferenceDeploymentStatus `json:"status,omitempty"`
}

// InferenceDeploymentList is a list of InferenceDeployment.
// +kubebuilder:object:root=true
type InferenceDeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []InferenceDeployment `json:"items"`
}

type InferenceDeploymentSpec struct {
	Model     ModelSpec     `json:"model"`
	Engine    EngineSpec    `json:"engine"`
	Serving   ServingSpec   `json:"serving"`
	Placement PlacementSpec `json:"placement"`
	Route     RouteSpec     `json:"route,omitempty"`
}

type ModelSpec struct {
	// Name is the public model name used by ModelRoute.
	Name   string      `json:"name"`
	Source ModelSource `json:"source"`
	// +kubebuilder:default=bf16
	DType string `json:"dtype,omitempty"`
}

type ModelSource struct {
	// URI such as hf://org/name, ms://org/name, s3://bucket/path or pvc://claim/path.
	URI      string `json:"uri"`
	CacheURI string `json:"cacheURI,omitempty"`
}

// +kubebuilder:validation:Enum=vllm;sglang
type EngineType string

const (
	EngineVLLM   EngineType = "vllm"
	EngineSGLang EngineType = "sglang"
)

type EngineSpec struct {
	Type  EngineType `json:"type"`
	Image string     `json:"image,omitempty"`
	Args  []string   `json:"args,omitempty"`
}

// +kubebuilder:validation:Enum=aggregated;disaggregated
type ServingMode string

const (
	ServingAggregated    ServingMode = "aggregated"
	ServingDisaggregated ServingMode = "disaggregated"
)

type ServingSpec struct {
	MaxContextLen     int32         `json:"maxContextLen"`
	TargetConcurrency int32         `json:"targetConcurrency"`
	Mode              ServingMode   `json:"mode,omitempty"`
	Replicas          ReplicaBounds `json:"replicas"`
}

type ReplicaBounds struct {
	Min int32 `json:"min"`
	Max int32 `json:"max"`
}

// +kubebuilder:validation:Enum=reserve;direct
type AcquireMode string

const (
	AcquireReserve AcquireMode = "reserve"
	AcquireDirect  AcquireMode = "direct"
)

type PlacementSpec struct {
	// Queue is the Volcano queue the workload is admitted through.
	Queue             string   `json:"queue"`
	PriorityClassName string   `json:"priorityClassName,omitempty"`
	GPUProducts       []string `json:"gpuProducts,omitempty"`
	// PlanRef pins a plan id returned by /api/v1/plan.
	PlanRef string `json:"planRef,omitempty"`
	// +kubebuilder:default=reserve
	AcquireMode    AcquireMode      `json:"acquireMode,omitempty"`
	AcquireTimeout *metav1.Duration `json:"acquireTimeout,omitempty"`
}

type RouteSpec struct {
	Enabled   bool       `json:"enabled"`
	RateLimit *RateLimit `json:"rateLimit,omitempty"`
}

type RateLimit struct {
	InputTokensPerUnit  *uint32 `json:"inputTokensPerUnit,omitempty"`
	OutputTokensPerUnit *uint32 `json:"outputTokensPerUnit,omitempty"`
	// +kubebuilder:validation:Enum=second;minute;hour;day;month
	Unit string `json:"unit"`
}

// +kubebuilder:validation:Enum=Pending;Planning;Acquiring;Deploying;Routing;Ready;Degraded;Failed
type Phase string

const (
	PhasePending   Phase = "Pending"
	PhasePlanning  Phase = "Planning"
	PhaseAcquiring Phase = "Acquiring"
	PhaseDeploying Phase = "Deploying"
	PhaseRouting   Phase = "Routing"
	PhaseReady     Phase = "Ready"
	PhaseDegraded  Phase = "Degraded"
	PhaseFailed    Phase = "Failed"
)

type InferenceDeploymentStatus struct {
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	Phase              Phase              `json:"phase,omitempty"`
	Plan               *PlanStatus        `json:"plan,omitempty"`
	Reservation        *ReservationStatus `json:"reservation,omitempty"`
	ServingRef         *ServingRef        `json:"servingRef,omitempty"`
	Endpoint           string             `json:"endpoint,omitempty"`
	Replicas           ReplicaStatus      `json:"replicas,omitempty"`
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
}

type PlanStatus struct {
	ID               string `json:"id"`
	GPUProduct       string `json:"gpuProduct"`
	GPUsPerReplica   int32  `json:"gpusPerReplica"`
	NodesPerReplica  int32  `json:"nodesPerReplica"`
	TensorParallel   int32  `json:"tensorParallel"`
	PipelineParallel int32  `json:"pipelineParallel"`
	// HighestTierAllowed is the Volcano HyperNode tier bound for multi-node replicas; 0 means unconstrained.
	HighestTierAllowed int32 `json:"highestTierAllowed,omitempty"`
}

type ReservationStatus struct {
	PodGroup string   `json:"podGroup"`
	Nodes    []string `json:"nodes,omitempty"`
}

type ServingRef struct {
	ModelServing string `json:"modelServing,omitempty"`
	ModelServer  string `json:"modelServer,omitempty"`
	ModelRoute   string `json:"modelRoute,omitempty"`
}

type ReplicaStatus struct {
	Desired int32 `json:"desired"`
	Ready   int32 `json:"ready"`
}
