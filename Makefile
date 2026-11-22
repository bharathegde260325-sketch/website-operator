IMG ?= website-operator:latest

.PHONY: tidy fmt vet test build run install uninstall deploy undeploy docker-build generate

tidy: ## Resolve dependencies and create go.sum
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test: ## Unit tests (uses a fake client, no cluster needed)
	go test ./... -v

build:
	go build -o bin/manager .

run: ## Run the controller locally against your current kubeconfig context
	go run .

install: ## Install the CRD into the current cluster
	kubectl apply -f config/crd/websites.yaml

uninstall:
	kubectl delete -f config/crd/websites.yaml

docker-build:
	docker build -t $(IMG) .

deploy: install ## Deploy the operator into the cluster
	kubectl apply -f config/rbac/role.yaml
	kubectl apply -f config/manager/manager.yaml
	kubectl -n website-operator-system set image deployment/website-operator manager=$(IMG)

undeploy:
	kubectl delete -f config/manager/manager.yaml --ignore-not-found
	kubectl delete -f config/rbac/role.yaml --ignore-not-found

# Optional: regenerate deepcopy code with controller-gen (needs network access).
generate:
	go run sigs.k8s.io/controller-tools/cmd/controller-gen@v0.16.1 object paths=./api/...
