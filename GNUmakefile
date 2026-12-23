NAME=kubevirt
BINARY=packer-plugin-${NAME}

COUNT?=1
TEST?=$(shell go list ./...)
HASHICORP_PACKER_PLUGIN_SDK_VERSION?=$(shell go list -m github.com/hashicorp/packer-plugin-sdk | cut -d " " -f2)
PLUGIN_FQN=$(shell grep -E '^module' <go.mod | sed -E 's/module \s*//')
SDK_COMMUNICATOR_PARTIALS=cmd/packer-sdc/internal/renderdocs/docs-partials/packer-plugin-sdk/communicator
# Keep in sync with the golangci-lint version pinned in .github/workflows/go-validate.yml.
GOLANGCI_LINT_VERSION?=v2.10.1
GOLANGCI_LINT?=golangci-lint

.PHONY: build dev test install-packer-sdc plugin-check testacc cluster-up cluster-down \
	generate fmt lint install-golangci-lint tidy

build:
	@go build -o ${BINARY}

dev:
	go build -ldflags="-X '${PLUGIN_FQN}/version.VersionPrerelease=dev'" -o ${BINARY}
	packer plugins install --path ${BINARY} "$(shell echo "${PLUGIN_FQN}" | sed 's/packer-plugin-//')"

test:
	@go test -race -count $(COUNT) $(TEST) -timeout=3m

fmt:
	@go fmt ./...

install-golangci-lint:
	@go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION}

lint: install-golangci-lint
	@$(GOLANGCI_LINT) run ./...

tidy:
	@go mod tidy

install-packer-sdc:
	@go install github.com/hashicorp/packer-plugin-sdk/cmd/packer-sdc@${HASHICORP_PACKER_PLUGIN_SDK_VERSION}

plugin-check: install-packer-sdc build
	@packer-sdc plugin-check ${BINARY}

KUBECONFIG?=$(shell echo $$KUBECONFIG)
# By setting PACKER_ACC_WINDOWS_ACCEPT_EULA to "true", you are agreeing to the
# applicable Microsoft end user license agreement(s) for each deployment or
# installation for the Microsoft product(s).
PACKER_ACC_WINDOWS_ACCEPT_EULA?=false

testacc: dev
	@PACKER_ACC=1 KUBECONFIG=$(KUBECONFIG) PACKER_ACC_WINDOWS_ACCEPT_EULA=$(PACKER_ACC_WINDOWS_ACCEPT_EULA) go test -count $(COUNT) -v $(TEST) $(TEST_ARGS) -timeout=120m

cluster-up:
	hack/e2e-setup.sh

cluster-down:
	hack/e2e-setup.sh --install-kind --install-kubectl --cleanup

# The SDK documentation of the SSH communicator is copied without the bastion
# and proxy options, which cannot reach the port forward of the builder.
generate: install-packer-sdc
	@go generate ./...
	@awk '/^(- `|<!--)/ { skip = ($$0 ~ /^- `ssh_(bastion|proxy)_/) } !skip' \
		"$$(go list -m -f '{{.Dir}}' github.com/hashicorp/packer-plugin-sdk)/${SDK_COMMUNICATOR_PARTIALS}/SSH-not-required.mdx" \
		> docs-partials/builder/kubevirt/iso/SSH-not-required.mdx
	@cp docs-partials/builder/kubevirt/iso/SSH-not-required.mdx docs-partials/builder/kubevirt/clone/SSH-not-required.mdx
	@rm -rf .docs
	@packer-sdc renderdocs -src docs -partials docs-partials/ -dst .docs/
	@./.web-docs/scripts/compile-to-webdocs.sh "." ".docs" ".web-docs" "hashicorp"
	@rm -r ".docs"
