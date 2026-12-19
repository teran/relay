# relay — build-system interface (R07)
# CI binds to this interface; targets are provider-agnostic (R08).
#
# Quality gates exposed to CI (all provider-agnostic):
#   make lint      golangci-lint (strict set, C03GO)
#   make lint-arch go-arch-lint (C07GO/A03)
#   make sast      gosec (C05GO)
#   make vuln      govulncheck (C06GO)
#   make test      unit tests with -race + coverage profile (C01/C04GO)
#   make coverage  TOTAL package coverage gate (C01/C09)
#   make mutation  gremlins mutation testing hard gate (C08GO)
# gitleaks (secret scan over git history, C03) stays a DEDICATED CI job,
# outside this interface (R07/N31).

APP_CLASS  ?= server
BINARY     := relay
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE ?= $(shell date -u +%Y%m%d%H%M%S)

LDFLAGS := -s -w \
  -X main.appVersion=$(VERSION) \
  -X main.buildTimestamp=$(BUILD_DATE)

# Coverage gate threshold (%, C01/C09). Authorship-calibrated: >= 95% for
# AI/mixed code, >= 85% for fully hand-written code (this project: hand-written,
# per C09). Verified with `make coverage` — total is well above 85%.
COVERAGE_THRESHOLD ?= 85

.PHONY: help build test coverage lint lint-arch sast vuln mutation e2e \
        container-image release deps clean

help:
	@echo "relay ($(APP_CLASS)) build-system interface"
	@echo "  make build           build the binary via goreleaser (snapshot)"
	@echo "  make test            unit tests with -race + coverage profile"
	@echo "  make coverage        total package coverage gate (C01/C09)"
	@echo "  make lint            golangci-lint (strict set, C03GO)"
	@echo "  make lint-arch       go-arch-lint (C07GO/A03)"
	@echo "  make sast            gosec (C05GO)"
	@echo "  make vuln            govulncheck (C06GO)"
	@echo "  make mutation        gremlins mutation testing (hard gate, C08GO)"
	@echo "  make e2e             build-tagged e2e tests (C09GO; none yet)"
	@echo "  make container-image build the Docker image from the release artifact"
	@echo "  make release         goreleaser release + publish image"
	@echo "  make deps            install/verify tooling"
	@echo "  make clean           remove build artifacts"

deps:
	go mod download

build:
	goreleaser build --snapshot --clean

# Unit tests with the race detector + a coverage profile (C01/C04GO).
test:
	go test -race -coverprofile=cover.out -covermode=atomic ./...

# TOTAL package coverage gate (C01/C09). Computes total coverage across all
# packages from the profile produced by `make test`; fails below the threshold.
coverage: test
	@total=$$(go tool cover -func=cover.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	echo "total coverage: $${total}%"; \
	if awk "BEGIN { exit !($${total} < $(COVERAGE_THRESHOLD)) }"; then \
		echo "ERROR: total coverage $${total}% is BELOW the $(COVERAGE_THRESHOLD)% threshold (C01/C09)" >&2; \
		exit 1; \
	fi; \
	echo "total coverage $${total}% meets the >= $(COVERAGE_THRESHOLD)% threshold."

lint:
	golangci-lint run ./...

lint-arch:
	go-arch-lint check

sast:
	gosec -quiet ./...

vuln:
	govulncheck ./...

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
