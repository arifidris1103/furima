# Furima: everyday tasks. Run `make` to list them.

COMPOSE  := docker compose -f deploy/compose.yaml
SERVICES := listing order payment
KIND     := furima

.DEFAULT_GOAL := help

##@ Code

.PHONY: gen
gen: ## Generate Go code from the protos (buf) and the SQL queries (sqlc)
	buf generate
	@for s in $(SERVICES); do (cd services/$$s && sqlc generate) || exit 1; done
	go mod tidy

.PHONY: lint
lint: ## Lint the protos and the Go code
	buf lint
	buf format --diff --exit-code
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format the protos and the Go code
	buf format -w
	go fmt ./...

.PHONY: test
test: ## Run every test with the race detector (testcontainers needs Docker)
	go test -race ./...

.PHONY: build
build: ## Build every binary into ./bin
	go build -o bin/ ./...

##@ Local stack (Docker Compose)

.PHONY: up
up: ## Build the services and start the whole stack
	$(COMPOSE) up -d --build

.PHONY: infra
infra: ## Start only Postgres, NATS, Jaeger and Prometheus, to `go run` services on the host
	$(COMPOSE) up -d postgres nats jaeger prometheus

.PHONY: down
down: ## Stop the stack and delete its data
	$(COMPOSE) down -v

.PHONY: logs
logs: ## Follow the services' logs
	$(COMPOSE) logs -f listing-svc order-svc payment-svc fakepsp

.PHONY: psql
psql: ## Open psql on the Postgres server as the admin user
	$(COMPOSE) exec postgres psql -U furima -d postgres

.PHONY: tokens
tokens: ## Sign dev JWTs for alice, bob, carol and admin into .furima/tokens.json
	go run ./tools/devtoken -out .furima/tokens.json

##@ Run one piece on the host (start `make infra` first)

.PHONY: run-listing run-order run-payment run-fakepsp
run-listing: ## Run listing-svc
	go run ./services/listing
run-order: ## Run order-svc
	go run ./services/order
run-payment: ## Run payment-svc
	go run ./services/payment
run-fakepsp: ## Run the fake PSP (chaos flags as env vars, e.g. TIMEOUT_RATE=0.3)
	go run ./tools/fakepsp

##@ Kubernetes (week 5)

.PHONY: kind-up
kind-up: ## Create the kind cluster (stop Compose first: both use port 8080)
	kind create cluster --name $(KIND) --config deploy/k8s/kind-cluster.yaml

.PHONY: kind-deploy
kind-deploy: ## Build the images, load them into kind and apply the manifests
	@for s in $(SERVICES); do \
	    docker build -f deploy/Dockerfile --build-arg APP=./services/$$s -t furima/$$s-svc:dev . && \
	    kind load docker-image furima/$$s-svc:dev --name $(KIND) || exit 1; \
	done
	kubectl kustomize --load-restrictor LoadRestrictionsNone deploy/k8s/overlays/kind | kubectl apply -f -

.PHONY: kind-down
kind-down: ## Delete the kind cluster
	kind delete cluster --name $(KIND)

.PHONY: load
load: ## Run the k6 checkout load test against Envoy
	k6 run loadtest/checkout.js

##@ Help

.PHONY: help
help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "; print "Usage: make <target>"} /^##@/ {printf "\n%s\n", substr($$0, 5)} /^[a-zA-Z_-]+:.*## / {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
