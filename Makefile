BIN_DIR := bin
BINARY := $(BIN_DIR)/avahi-aliases
COVERAGE := $(BIN_DIR)/coverage.out
CONTAINER_ENGINE ?= podman
DEV_CONTAINER := avahi-aliases-dev
TEST_IMAGE := avahi-aliases-test
INTEGRATION_DIR := tests/integration

.PHONY: build test coverage clean start shell stop integration-build integration-test

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -o $(BINARY) .

test:
	go test -race ./...

coverage:
	mkdir -p $(BIN_DIR)
	go test -coverprofile=$(COVERAGE) ./...
	go tool cover -func=$(COVERAGE)

clean:
	rm -rf $(BIN_DIR)

start: integration-build
	$(CONTAINER_ENGINE) run --rm -d \
		--name "$(DEV_CONTAINER)" \
		--hostname avahi-test \
		-v "$(CURDIR)/$(BIN_DIR):/workspace/bin:ro,Z" \
		-v "$(CURDIR)/$(INTEGRATION_DIR):/workspace/integration:ro,Z" \
		$(TEST_IMAGE) \
		bash /workspace/integration/entrypoint.sh \
		sleep infinity

shell:
	$(CONTAINER_ENGINE) exec -it "$(DEV_CONTAINER)" bash

stop:
	$(CONTAINER_ENGINE) stop $(DEV_CONTAINER)

integration-build: build
	$(CONTAINER_ENGINE) build \
		-t $(TEST_IMAGE) \
		-f $(INTEGRATION_DIR)/Containerfile \
		$(INTEGRATION_DIR)

integration-test: integration-build
	$(CONTAINER_ENGINE) run --rm \
		--hostname avahi-test \
		-v "$(CURDIR)/$(BIN_DIR):/workspace/bin:ro,Z" \
		-v "$(CURDIR)/$(INTEGRATION_DIR):/workspace/integration:ro,Z" \
		$(TEST_IMAGE) \
		bash /workspace/integration/entrypoint.sh \
		bash /workspace/integration/test.sh
