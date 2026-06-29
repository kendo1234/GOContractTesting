GOFLAGS := CGO_ENABLED=1 CGO_LDFLAGS="-L$(HOME)/lib" DYLD_LIBRARY_PATH=$(HOME)/lib

# Step 1: consumer generates the pact contract file in ./pacts/
.PHONY: consumer-test
consumer-test:
	$(GOFLAGS) go test ./consumer/... -v

# Step 2: provider verifies it satisfies the contract
.PHONY: provider-test
provider-test:
	$(GOFLAGS) go test ./provider/... -v

# Run the full contract-testing workflow in order
.PHONY: pact
pact: consumer-test provider-test

# Run the live provider server on :8080
.PHONY: run-provider
run-provider:
	$(GOFLAGS) go run ./provider/...

.PHONY: build
build:
	$(GOFLAGS) go build ./...

.PHONY: vet
vet:
	$(GOFLAGS) go vet ./...

.PHONY: install-pact-lib
install-pact-lib:
	PACT_GO_LIB_DOWNLOAD_PATH=$(HOME)/lib $(GOFLAGS) go run github.com/pact-foundation/pact-go/v2 install --libDir $(HOME)/lib
