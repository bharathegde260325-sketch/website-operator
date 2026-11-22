package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	webv1alpha1 "github.com/vivekbhat07/website-operator/api/v1alpha1"
)

func TestReconcileCreatesDeploymentAndService(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := webv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	replicas := int32(3)
	site := &webv1alpha1.Website{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec:       webv1alpha1.WebsiteSpec{Image: "nginx:1.27", Replicas: &replicas, Port: 8080},
	}

	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(site).
		WithStatusSubresource(&webv1alpha1.Website{}).
		Build()
	r := &WebsiteReconciler{Client: c, Scheme: scheme}

	key := types.NamespacedName{Name: "demo", Namespace: "default"}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	var deploy appsv1.Deployment
	if err := c.Get(context.Background(), key, &deploy); err != nil {
		t.Fatalf("deployment not created: %v", err)
	}
	if got := *deploy.Spec.Replicas; got != 3 {
		t.Errorf("replicas = %d, want 3", got)
	}
	if got := deploy.Spec.Template.Spec.Containers[0].Image; got != "nginx:1.27" {
		t.Errorf("image = %q, want nginx:1.27", got)
	}

	var svc corev1.Service
	if err := c.Get(context.Background(), key, &svc); err != nil {
		t.Fatalf("service not created: %v", err)
	}
	if got := svc.Spec.Ports[0].Port; got != 8080 {
		t.Errorf("service port = %d, want 8080", got)
	}

	var got webv1alpha1.Website
	if err := c.Get(context.Background(), key, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "Ready" {
		t.Errorf("expected one Ready condition, got %+v", got.Status.Conditions)
	}
}
