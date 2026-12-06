GOBIN ?= $(shell go env GOPATH)/bin
CONTROLLER_GEN ?= $(GOBIN)/controller-gen
SETUP_ENVTEST ?= $(GOBIN)/setup-envtest
CONTROLLER_GEN_VERSION ?= v0.17.2
ENVTEST_K8S_VERSION ?= 1.37.0
# Keep in step with kustomizeVersion in test/manifests.
KUSTOMIZE_VERSION ?= v5.8.3
# An installed kustomize if there is one, else the pinned version through go run.
KUSTOMIZE ?= $(or $(shell command -v kustomize 2>/dev/null),go run sigs.k8s.io/kustomize/kustomize/v5@$(KUSTOMIZE_VERSION))

.PHONY: all
all: generate build test

$(CONTROLLER_GEN):
	go install sigs.k8s.io/controller-tools/cmd/controller-gen@$(CONTROLLER_GEN_VERSION)

$(SETUP_ENVTEST):
	go install sigs.k8s.io/controller-runtime/tools/setup-envtest@release-0.25

# Resolved lazily, from the module cache, so no sibling checkout is needed.
HOMEASSISTANT_GO_PATH ?= $(shell go list -m -f '{{.Dir}}' github.com/taumatix/homeassistant-go)

# The platform surface is derived from homeassistant-go, whose configuration
# types are themselves generated from Home Assistant's code.
# Deriving rather than hand-listing is what stops kubeassistant falling behind
# Home Assistant.
.PHONY: generate-platforms
generate-platforms:
	go run ./cmd/generate -homeassistant-go $(HOMEASSISTANT_GO_PATH)

# allowDangerousTypes permits float64. controller-gen discourages floats
# because support varies across languages, but Home Assistant genuinely uses
# them -- a number entity's min, max and step are floats, and a temperature
# step of 0.5 is not expressible any other way. Rendering them as strings would
# be lossy and would push parsing onto every consumer.
.PHONY: generate
generate: generate-platforms $(CONTROLLER_GEN)
	$(CONTROLLER_GEN) object:headerFile=hack/boilerplate.go.txt paths="./api/..."
	$(CONTROLLER_GEN) crd:allowDangerousTypes=true rbac:roleName=kubeassistant paths="./..." output:crd:artifacts:config=config/crd/bases

.PHONY: build
build:
	go build ./...

.PHONY: vet
vet:
	go vet ./...

# The controller tests need a real API server: Server-Side Apply field
# ownership, conflict detection and force semantics are API server behaviour
# and cannot be faked meaningfully.
.PHONY: test
test: $(SETUP_ENVTEST)
	KUSTOMIZE="$(KUSTOMIZE)" KUBEBUILDER_ASSETS="$(shell $(SETUP_ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" go test ./... -race

# The install manifest: `make manifests | kubectl apply --server-side -f -`.
.PHONY: manifests
manifests:
	@$(KUSTOMIZE) build config/default

# Builds the install and the samples and applies them to a real API server
# (test/manifests), so a manifest that would not apply fails here rather than
# in someone's cluster.
.PHONY: deploy-check
deploy-check: $(SETUP_ENVTEST)
	$(KUSTOMIZE) build config/default > /dev/null
	$(KUSTOMIZE) build config/mirror > /dev/null
	$(KUSTOMIZE) build config/samples > /dev/null
	KUSTOMIZE="$(KUSTOMIZE)" KUBEBUILDER_ASSETS="$(shell $(SETUP_ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" \
		go test ./test/manifests/... -count=1

.PHONY: test-unit
test-unit:
	go test ./internal/mqttbroker/... ./internal/hadevice/... \
		./internal/fieldpath/... ./internal/fieldschema/... ./internal/binding/... -race

# Starts a real Home Assistant and broker under Docker or Apple container,
# runs test/integration against them and envtest, and removes them.
# KUBEASSISTANT_TEST_RUNTIME=docker|container overrides the auto-detection.
.PHONY: test-integration
test-integration: $(SETUP_ENVTEST)
	KUBEBUILDER_ASSETS="$(shell $(SETUP_ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" hack/integration.sh test

# For iterating on the suite: up once, then go test with the environment it
# prints, and down when done.
.PHONY: integration-up integration-down
integration-up:
	hack/integration.sh up
integration-down:
	hack/integration.sh down

# Requires a Home Assistant started by test/mirror/ha.sh up, and envtest.
.PHONY: test-mirror
test-mirror: $(SETUP_ENVTEST)
	@test -n "$(KUBEASSISTANT_TEST_HA_URL)" || { echo 'run: eval "$$(test/mirror/ha.sh up)"'; exit 1; }
	KUBEBUILDER_ASSETS="$(shell $(SETUP_ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" \
		go test -tags mirror ./internal/controller/... -run TestLive -race -count=1 -v

# The design forbids untyped escape hatches: over a permissive map the API
# server cannot track Server-Side Apply field ownership at useful granularity,
# which is the question the whole ownership model exists to answer.
.PHONY: verify-no-escape-hatches
verify-no-escape-hatches:
	@! grep -rq "x-kubernetes-preserve-unknown-fields" config/ 2>/dev/null \
		|| { echo "FAIL: preserve-unknown-fields found in generated CRDs"; exit 1; }
	@echo "OK: no preserve-unknown-fields in generated CRDs"

# The integration suite cannot run without Docker, so nothing would otherwise
# build it -- and an unrunnable test that no longer compiles is worse than no
# test, because it still looks like coverage.
.PHONY: verify-integration-compiles
verify-integration-compiles:
	go vet -tags integration ./test/...
	go vet -tags mirror ./internal/controller/...

# The documentation site, written from hack/docs into the committed docs/.
.PHONY: docs
docs:
	go run ./hack/docs

.PHONY: verify-docs
verify-docs: docs
	@test -z "$$(git status --porcelain -- docs)" \
		|| { echo "FAIL: docs/ is stale, run make docs and commit it"; git status --short -- docs; exit 1; }

.PHONY: verify
verify: generate verify-no-escape-hatches verify-integration-compiles
	@git diff --exit-code -- config/ api/ \
		|| { echo "FAIL: generated files are stale, run make generate"; exit 1; }
