# relay — build-system interface (R07)
# CI binds to this interface; targets are provider-agnostic (R08).

APP_CLASS  ?= server
BINARY     := relay
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE ?= $(shell date -u +%Y%m%d%H%M%S)

LDFLAGS := -s -w \
  -X main.appVersion=$(VERSION) \
  -X main.buildTimestamp=$(BUILD_DATE)

.PHONY: help build test lint mutation e2e container-image release deps clean

help:
	@echo "relay ($(APP_CLASS)) build-system interface"
	@echo "  make build           build the binary via goreleaser (snapshot)"
	@echo "  make test            unit tests with -race and coverage"
	@echo "  make lint            golangci-lint (strict set)"
	@echo "  make mutation        gremlins mutation testing (hard gate)"
	@echo "  make e2e             build-tagged e2e tests (C09GO; none yet)"
	@echo "  make container-image build the Docker image from the release artifact"
	@echo "  make release         goreleaser release + publish image"
	@echo "  make deps            install/verify tooling"
	@echo "  make clean           remove build artifacts"

deps:
	go mod download

build:
	goreleaser build --snapshot --clean

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

mutation:
	gremlins unleash ./... --threshold-efficacy=80 --threshold-mcover=80

e2e:
	go test -tags e2e ./...

container-image:
	docker build --build-arg VCS_REF=$(VERSION) -t $(BINARY):$(VERSION) .

release:
	goreleaser release --clean

clean:
	rm -rf dist
