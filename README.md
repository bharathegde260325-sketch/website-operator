# website-operator

A small Kubernetes controller written in Go with [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime).

It defines a custom resource, `Website`. For every `Website` you create, the controller
keeps a **Deployment** and a **Service** in sync, owned by the Website, and reports
readiness in `.status`.

```yaml
apiVersion: web.example.com/v1alpha1
kind: Website
metadata:
  name: demo
spec:
  image: nginx:1.27   # default nginx:1.27
  replicas: 2         # default 1
  port: 80            # default 80
```

## How the working is 

```
Website (CR) ──owns──▶ Deployment ──▶ Pods
     │         └─────▶ Service
     └── status: availableReplicas + Ready condition
```

- `Reconcile` fetches the Website, then uses `controllerutil.CreateOrUpdate` to create or fix the
  Deployment and Service so they match the spec (idempotent; manual edits get reverted).
- `SetControllerReference` makes the Website the owner, so deleting it garbage-collects both children.
- `Owns(...)` in `SetupWithManager` re-triggers reconcile whenever a child changes, which is how
  `status.availableReplicas` stays current.

## Layout

| Path | What |
|---|---|
| `api/v1alpha1/` | `Website` types, scheme registration, deepcopy |
| `internal/controller/` | Reconciler and a fake-client unit test |
| `main.go` | Manager setup, health probes, leader election flag |
| `config/crd/` | CRD manifest |
| `config/rbac/` | ServiceAccount, ClusterRole, binding |
| `config/manager/` | Operator Deployment |
| `config/samples/` | Example Website |

## Quick start

Requires Go 1.23+ and a cluster (kind, minikube, EKS...).

```bash
make tidy        # downloads deps and writes go.sum (first time only)
make test        # unit test with a fake client
make install     # install the CRD
make run         # run the controller locally using your kubeconfig

# in another terminal
kubectl apply -f config/samples/website.yaml
kubectl get websites
kubectl get deploy,svc,pods -l app.kubernetes.io/instance=demo

kubectl patch website demo --type merge -p '{"spec":{"replicas":4}}'
kubectl delete website demo     # Deployment and Service are removed too
```

## Run in-cluster

```bash
make docker-build IMG=<registry>/website-operator:v0.1.0
docker push <registry>/website-operator:v0.1.0      # or `kind load docker-image ...`
make deploy IMG=<registry>/website-operator:v0.1.0
```

## Notes

- `zz_generated.deepcopy.go` was written by hand to match controller-gen output. `make generate`
  regenerates it. The CRD and RBAC YAML are also hand-written; if you add fields to the types,
  update `config/crd/websites.yaml` (or adopt kubebuilder / controller-gen for the full flow).
- Ideas to extend it: add an Ingress, a finalizer, `Events` via the event recorder, validation
  webhook, or an envtest-based integration test.
"# website-operator" 
