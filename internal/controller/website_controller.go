// Package controller contains the Website reconciler.
package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	webv1alpha1 "github.com/vivekbhat07/website-operator/api/v1alpha1"
)

const (
	defaultImage    = "nginx:1.27"
	defaultPort     = int32(80)
	conditionReady  = "Ready"
	reasonAvailable = "DeploymentAvailable"
	reasonNotReady  = "DeploymentNotReady"
)

// WebsiteReconciler reconciles a Website object.
type WebsiteReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=web.example.com,resources=websites,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=web.example.com,resources=websites/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=web.example.com,resources=websites/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile drives the cluster toward the state described by a Website:
// one Deployment and one Service, both owned by the Website.
func (r *WebsiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var site webv1alpha1.Website
	if err := r.Get(ctx, req.NamespacedName, &site); err != nil {
		// Deleted before we got here; owned objects are garbage collected.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	image := site.Spec.Image
	if image == "" {
		image = defaultImage
	}
	port := site.Spec.Port
	if port == 0 {
		port = defaultPort
	}
	replicas := int32(1)
	if site.Spec.Replicas != nil {
		replicas = *site.Spec.Replicas
	}
	labels := map[string]string{
		"app.kubernetes.io/name":       "website",
		"app.kubernetes.io/instance":   site.Name,
		"app.kubernetes.io/managed-by": "website-operator",
	}

	// Deployment
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace},
	}
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		deploy.Labels = labels
		deploy.Spec.Replicas = &replicas
		deploy.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		deploy.Spec.Template.Labels = labels
		deploy.Spec.Template.Spec.Containers = []corev1.Container{{
			Name:  "web",
			Image: image,
			Ports: []corev1.ContainerPort{{Name: "http", ContainerPort: port}},
		}}
		return controllerutil.SetControllerReference(&site, deploy, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("reconciling deployment: %w", err)
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("deployment reconciled", "operation", op)
	}

	// Service
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: site.Name, Namespace: site.Namespace},
	}
	op, err = controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Labels = labels
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{{
			Name:       "http",
			Port:       port,
			TargetPort: intstr.FromString("http"),
		}}
		return controllerutil.SetControllerReference(&site, svc, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("reconciling service: %w", err)
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("service reconciled", "operation", op)
	}

	// Status
	site.Status.AvailableReplicas = deploy.Status.AvailableReplicas
	cond := metav1.Condition{
		Type:               conditionReady,
		ObservedGeneration: site.Generation,
	}
	if deploy.Status.AvailableReplicas >= replicas {
		cond.Status = metav1.ConditionTrue
		cond.Reason = reasonAvailable
		cond.Message = fmt.Sprintf("%d/%d replicas available", deploy.Status.AvailableReplicas, replicas)
	} else {
		cond.Status = metav1.ConditionFalse
		cond.Reason = reasonNotReady
		cond.Message = fmt.Sprintf("%d/%d replicas available", deploy.Status.AvailableReplicas, replicas)
	}
	meta.SetStatusCondition(&site.Status.Conditions, cond)

	if err := r.Status().Update(ctx, &site); err != nil {
		return ctrl.Result{}, fmt.Errorf("updating status: %w", err)
	}
	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler. Owns() makes changes to the
// Deployment or Service (including manual edits) trigger a reconcile of the Website.
func (r *WebsiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webv1alpha1.Website{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Complete(r)
}
