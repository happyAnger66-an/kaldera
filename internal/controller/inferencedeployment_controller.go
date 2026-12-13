// Package controller reconciles InferenceDeployment objects.
//
// M1 implements the "direct" acquire mode only: render the Kthena
// ModelServing / ModelServer / ModelRoute from the spec and apply them, letting
// Volcano gang-schedule the serving pods. The two-phase "reserve" mode lands in M2.
package controller

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/r-infra/kaldera/api/v1alpha1"
	"github.com/r-infra/kaldera/internal/deploy"
)

var (
	modelServingGVK = schema.GroupVersionKind{Group: "workload.serving.volcano.sh", Version: "v1alpha1", Kind: "ModelServing"}
	modelServerGVK  = schema.GroupVersionKind{Group: "networking.serving.volcano.sh", Version: "v1alpha1", Kind: "ModelServer"}
	modelRouteGVK   = schema.GroupVersionKind{Group: "networking.serving.volcano.sh", Version: "v1alpha1", Kind: "ModelRoute"}
)

// InferenceDeploymentReconciler reconciles an InferenceDeployment object.
type InferenceDeploymentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups=kaldera.io,resources=inferencedeployments,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=kaldera.io,resources=inferencedeployments/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=workload.serving.volcano.sh,resources=modelservings,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=networking.serving.volcano.sh,resources=modelservers,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=networking.serving.volcano.sh,resources=modelroutes,verbs=get;list;watch;create;update;patch;delete

// Reconcile moves an InferenceDeployment toward Ready in direct mode.
func (r *InferenceDeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var d v1alpha1.InferenceDeployment
	if err := r.Get(ctx, req.NamespacedName, &d); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !d.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	// Direct mode only for now.
	if d.Spec.Placement.AcquireMode != "" && d.Spec.Placement.AcquireMode != v1alpha1.AcquireDirect {
		return r.fail(ctx, &d, fmt.Sprintf("acquireMode %q not implemented yet (M2)", d.Spec.Placement.AcquireMode))
	}

	objs, err := deploy.Render(&d)
	if err != nil {
		return r.fail(ctx, &d, fmt.Sprintf("render: %v", err))
	}

	setPhase(&d, v1alpha1.PhaseDeploying)
	for _, item := range []struct {
		gvk schema.GroupVersionKind
		obj map[string]any
	}{
		{modelServingGVK, objs.ModelServing},
		{modelServerGVK, objs.ModelServer},
		{modelRouteGVK, objs.ModelRoute},
	} {
		if item.obj == nil {
			continue
		}
		if err := r.apply(ctx, &d, item.gvk, item.obj); err != nil {
			return r.fail(ctx, &d, fmt.Sprintf("apply %s: %v", item.gvk.Kind, err))
		}
	}
	if objs.ModelRoute == nil {
		// Route disabled: ensure any stale route is gone.
		_ = r.deleteOwned(ctx, &d, modelRouteGVK, d.Name)
	}

	d.Status.ServingRef = &v1alpha1.ServingRef{
		ModelServing: d.Name,
		ModelServer:  d.Name,
	}
	if objs.ModelRoute != nil {
		d.Status.ServingRef.ModelRoute = d.Name
	}

	ready, err := r.servingReady(ctx, &d)
	if err != nil {
		return ctrl.Result{}, err
	}
	d.Status.Replicas.Desired = d.Spec.Serving.Replicas.Min
	if ready {
		setPhase(&d, v1alpha1.PhaseReady)
		setCondition(&d, "Ready", metav1.ConditionTrue, "ServingReady", "all replicas ready")
	} else {
		setCondition(&d, "Ready", metav1.ConditionFalse, "WaitingForReplicas", "waiting for serving pods")
	}
	d.Status.ObservedGeneration = d.Generation
	if err := r.Status().Update(ctx, &d); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !ready {
		logger.Info("waiting for serving replicas", "name", d.Name)
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

// apply creates or updates a child object and records ownership for GC.
func (r *InferenceDeploymentReconciler) apply(ctx context.Context, owner *v1alpha1.InferenceDeployment, gvk schema.GroupVersionKind, spec map[string]any) error {
	u := &unstructured.Unstructured{Object: spec}
	u.SetGroupVersionKind(gvk)
	if err := ctrl.SetControllerReference(owner, u, r.Scheme); err != nil {
		return err
	}

	nn := types.NamespacedName{Name: u.GetName(), Namespace: u.GetNamespace()}
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(gvk)
	if err := r.Get(ctx, nn, existing); err != nil {
		if apierrors.IsNotFound(err) {
			return r.Create(ctx, u)
		}
		return err
	}
	u.SetResourceVersion(existing.GetResourceVersion())
	return r.Update(ctx, u)
}

func (r *InferenceDeploymentReconciler) deleteOwned(ctx context.Context, owner *v1alpha1.InferenceDeployment, gvk schema.GroupVersionKind, name string) error {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(gvk)
	u.SetName(name)
	u.SetNamespace(owner.Namespace)
	if err := r.Delete(ctx, u); err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

// servingReady reports whether the ModelServing reports all replicas available.
func (r *InferenceDeploymentReconciler) servingReady(ctx context.Context, d *v1alpha1.InferenceDeployment) (bool, error) {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(modelServingGVK)
	if err := r.Get(ctx, types.NamespacedName{Name: d.Name, Namespace: d.Namespace}, u); err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	// Kthena ModelServing status shape: .status.replicas / .status.availableReplicas.
	replicas, _, _ := unstructured.NestedInt64(u.Object, "status", "replicas")
	available, _, _ := unstructured.NestedInt64(u.Object, "status", "availableReplicas")
	d.Status.Replicas.Ready = int32(available)
	return replicas > 0 && available >= int64(d.Spec.Serving.Replicas.Min), nil
}

func (r *InferenceDeploymentReconciler) fail(ctx context.Context, d *v1alpha1.InferenceDeployment, msg string) (ctrl.Result, error) {
	setPhase(d, v1alpha1.PhaseFailed)
	setCondition(d, "Ready", metav1.ConditionFalse, "ReconcileError", msg)
	d.Status.ObservedGeneration = d.Generation
	if err := r.Status().Update(ctx, d); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	log.FromContext(ctx).Error(fmt.Errorf("%s", msg), "reconcile failed", "name", d.Name)
	return ctrl.Result{}, nil // don't hot-loop on a spec error
}

func setPhase(d *v1alpha1.InferenceDeployment, p v1alpha1.Phase) { d.Status.Phase = p }

func setCondition(d *v1alpha1.InferenceDeployment, typ string, status metav1.ConditionStatus, reason, msg string) {
	c := metav1.Condition{
		Type:               typ,
		Status:             status,
		Reason:             reason,
		Message:            msg,
		ObservedGeneration: d.Generation,
		LastTransitionTime: metav1.Now(),
	}
	for i := range d.Status.Conditions {
		if d.Status.Conditions[i].Type == typ {
			if d.Status.Conditions[i].Status == status {
				c.LastTransitionTime = d.Status.Conditions[i].LastTransitionTime
			}
			d.Status.Conditions[i] = c
			return
		}
	}
	d.Status.Conditions = append(d.Status.Conditions, c)
}

// SetupWithManager registers the reconciler.
func (r *InferenceDeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.InferenceDeployment{}).
		Complete(r)
}
