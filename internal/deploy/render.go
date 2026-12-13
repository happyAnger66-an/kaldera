// Package deploy renders Kthena ModelServing, ModelServer and ModelRoute objects
// from an InferenceDeployment and its plan. Rendering is a pure function so it can
// be covered by golden-file tests; the controller applies the results.
package deploy

import (
	"fmt"
	"strings"

	"github.com/r-infra/kaldera/api/v1alpha1"
)

// RuntimeClassName selects the container runtime that wires up GPUs.
const RuntimeClassName = "nvidia"

// ModelMountPath is where model weights are mounted read-only in the pod.
const ModelMountPath = "/models"

// Objects is the set of resources the controller creates for one deployment.
type Objects struct {
	ModelServing map[string]any
	ModelServer  map[string]any
	ModelRoute   map[string]any
}

// Default engine container images per engine type.
var engineImages = map[v1alpha1.EngineType]string{
	v1alpha1.EngineVLLM:   "quay.io/gpustack/runner:cuda13.0-vllm0.33.0",
	v1alpha1.EngineSGLang: "lmsysorg/sglang:latest",
}

// engineCommand is the OpenAI-compatible server entrypoint per engine.
var engineCommand = map[v1alpha1.EngineType][]string{
	v1alpha1.EngineVLLM:   {"python3", "-m", "vllm.entrypoints.openai.api_server"},
	v1alpha1.EngineSGLang: {"python3", "-m", "sglang.launch_server"},
}

// Render builds the ModelServing / ModelServer / ModelRoute for d under plan.
func Render(d *v1alpha1.InferenceDeployment) (*Objects, error) {
	if d.Spec.Model.Name == "" {
		return nil, fmt.Errorf("spec.model.name is required")
	}
	if d.Spec.Serving.Replicas.Min < 1 {
		return nil, fmt.Errorf("spec.serving.replicas.min must be >= 1")
	}
	if d.Spec.Engine.Type == "" {
		return nil, fmt.Errorf("spec.engine.type is required")
	}

	image := d.Spec.Engine.Image
	if image == "" {
		img, ok := engineImages[d.Spec.Engine.Type]
		if !ok {
			return nil, fmt.Errorf("no default image for engine %q", d.Spec.Engine.Type)
		}
		image = img
	}
	cmd, ok := engineCommand[d.Spec.Engine.Type]
	if !ok {
		return nil, fmt.Errorf("no default command for engine %q", d.Spec.Engine.Type)
	}

	name := d.Name
	namespace := d.Namespace
	if namespace == "" {
		namespace = "default"
	}

	// Server args: engine defaults first, then user overrides (appended last so
	// a repeated flag wins). Skip defaults the user already set to avoid
	// duplicate-flag errors from engines that reject them.
	args := []string{
		"--model=" + modelContainerPath(d),
		"--served-model-name=" + d.Spec.Model.Name,
		"--port=8000",
	}
	if !hasArg(d.Spec.Engine.Args, "--max-model-len") {
		args = append(args, fmt.Sprintf("--max-model-len=%d", d.Spec.Serving.MaxContextLen))
	}
	args = append(args, d.Spec.Engine.Args...)

	labels := map[string]any{"app": name}

	container := map[string]any{
		"name":            string(d.Spec.Engine.Type),
		"image":           image,
		"imagePullPolicy": "IfNotPresent",
		"command":         toSlice(cmd),
		"args":            toSlice(args),
		"ports":           []any{map[string]any{"containerPort": 8000}},
		"resources": map[string]any{
			"limits":   map[string]any{"nvidia.com/gpu": "1", "cpu": "4", "memory": "16Gi"},
			"requests": map[string]any{"nvidia.com/gpu": "1", "cpu": "2", "memory": "8Gi"},
		},
		"volumeMounts": []any{map[string]any{
			"name":      "models",
			"mountPath": ModelMountPath,
			"readOnly":  true,
		}},
		"readinessProbe": map[string]any{
			"httpGet":             map[string]any{"path": "/health", "port": 8000},
			"initialDelaySeconds": 15,
			"periodSeconds":       10,
			"timeoutSeconds":      5,
			"failureThreshold":    60,
		},
	}

	modelServing := map[string]any{
		"apiVersion": "workload.serving.volcano.sh/v1alpha1",
		"kind":       "ModelServing",
		"metadata":   meta(name, namespace),
		"spec": map[string]any{
			"schedulerName": "volcano",
			"replicas":      int64(d.Spec.Serving.Replicas.Min),
			"template": map[string]any{
				"restartGracePeriodSeconds": 60,
				"roles": []any{map[string]any{
					"name":     "server",
					"replicas": int64(1),
					"entryTemplate": map[string]any{
						"metadata": map[string]any{"labels": labels},
						"spec": map[string]any{
							"runtimeClassName": RuntimeClassName,
							"containers":       []any{container},
							"volumes": []any{map[string]any{
								"name": "models",
								"hostPath": map[string]any{
									"path": modelHostPath(d),
									"type": "Directory",
								},
							}},
						},
					},
					"workerReplicas": int64(0),
				}},
			},
		},
	}

	modelServer := map[string]any{
		"apiVersion": "networking.serving.volcano.sh/v1alpha1",
		"kind":       "ModelServer",
		"metadata":   meta(name, namespace),
		"spec": map[string]any{
			"workloadSelector": map[string]any{"matchLabels": labels},
			"workloadPort":     map[string]any{"port": 8000},
			"model":            d.Spec.Model.Name,
			"inferenceEngine":  engineLabel(d.Spec.Engine.Type),
			"trafficPolicy":    map[string]any{"timeout": "30s"},
		},
	}

	objs := &Objects{ModelServing: modelServing, ModelServer: modelServer}

	if d.Spec.Route.Enabled {
		objs.ModelRoute = map[string]any{
			"apiVersion": "networking.serving.volcano.sh/v1alpha1",
			"kind":       "ModelRoute",
			"metadata":   meta(name, namespace),
			"spec": map[string]any{
				// The router matches on modelName; use the deployment name so the
				// public alias is stable regardless of the backing HF model id.
				"modelName": name,
				"rules": []any{map[string]any{
					"name": "default",
					"targetModels": []any{map[string]any{
						"modelServerName": name,
					}},
				}},
			},
		}
	}
	return objs, nil
}

func meta(name, namespace string) map[string]any {
	return map[string]any{"name": name, "namespace": namespace}
}

func engineLabel(t v1alpha1.EngineType) string {
	if t == v1alpha1.EngineSGLang {
		return "SGLang"
	}
	return "vLLM"
}

// modelHostPath maps the model source to a node-local directory to mount.
// For the PoC, models live under a shared host dir; a local:///abs/path URI
// overrides the host dir with its parent directory.
func modelHostPath(d *v1alpha1.InferenceDeployment) string {
	const defaultModelsDir = "/data/kthena-lab/models"
	uri := d.Spec.Model.Source.URI
	if rest, ok := strings.CutPrefix(uri, "local://"); ok {
		// local:///data/kthena-lab/models/Qwen3-0.6B -> mount /data/kthena-lab/models
		if idx := strings.LastIndex(rest, "/"); idx > 0 {
			return rest[:idx]
		}
		return rest
	}
	return defaultModelsDir
}

// modelContainerPath is the model dir inside the container (the path vLLM loads).
func modelContainerPath(d *v1alpha1.InferenceDeployment) string {
	uri := d.Spec.Model.Source.URI
	if rest, ok := strings.CutPrefix(uri, "local://"); ok {
		// The leaf dir name is appended to the mount path.
		leaf := rest[strings.LastIndex(rest, "/")+1:]
		return ModelMountPath + "/" + leaf
	}
	return ModelMountPath
}

// hasArg reports whether args already set the given --flag.
func hasArg(args []string, flag string) bool {
	for _, a := range args {
		if a == flag || strings.HasPrefix(a, flag+"=") {
			return true
		}
	}
	return false
}

func toSlice(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}
