GO := go

AUTH_APP := ./cmd/auth
ARTICLE_APP := ./cmd/article
NOTIFICATION_APP := ./cmd/notification

SERVICE ?= auth
APP ?= ./cmd/$(SERVICE)

BIN_DIR := bin
PACKAGES ?= ./...
TEST_FLAGS ?= -race -count=1
COVERAGE_FILE := coverage.out

.PHONY: run-auth run-article run-notification \
        build deps clean test coverage lint fmt vet check

run-auth:
	$(GO) run $(AUTH_APP)

run-article:
	$(GO) run $(ARTICLE_APP)

run-notification:
	$(GO) run $(NOTIFICATION_APP)

build:
	mkdir -p "$(BIN_DIR)"
	$(GO) build -o "$(BIN_DIR)/$(SERVICE)" $(APP)

deps:
	$(GO) mod download

clean:
	rm -rf -- "$(BIN_DIR)"
	rm -f -- "$(COVERAGE_FILE)" coverage.html

test:
	$(GO) test $(TEST_FLAGS) $(PACKAGES)

coverage:
	$(GO) test $(TEST_FLAGS) -coverprofile="$(COVERAGE_FILE)" $(PACKAGES)
	$(GO) tool cover -func="$(COVERAGE_FILE)"
	$(GO) tool cover -html="$(COVERAGE_FILE)" -o coverage.html

lint:
	golangci-lint run ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

check: lint vet test