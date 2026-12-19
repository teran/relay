# AGENTS.md

Guidance for AI agents working in this repository. Read order (D09):
**AGENTS.md → SPEC.md → README.md**.

## Repository

`relay` is a Go **SMTP relay** (server class): it accepts inbound SMTP
connections and forwards each message synchronously to an HTTP driver —
Mailgun (default) or `printer` (debug). Go module `github.com/teran/relay`
(Go 1.26). Release: goreleaser + Docker image `ghcr.io/teran/relay` (MIT).

See `SPEC.md` for the full architecture, security model and conformance codes.

## Layout

- `cmd/relay` — composition root: env-driven config (envconfig, prefix `RELAY_`),
  validation, server wiring, metrics endpoint.
- `driver` — the `driver.Driver` interface (`Send(ctx, from, to, body)`), plus
  adapters `mailgun`, `printer`, and `mock.go` (testify mock).
- `smtp` — go-smtp `Backend`/`Session` that buffers the message and calls the
  driver.
- `examples/k8s` — deployment example.

## Commands (build-system interface — use `make`, never raw commands)

| Target                 | Purpose                                       |
| ---------------------- | --------------------------------------------- |
| `make build`           | build via goreleaser (outside any Dockerfile) |
| `make test`            | `go test -race -cover ./...`                  |
| `make lint`            | golangci-lint                                 |
| `make mutation`        | gremlins mutation testing (hard gate)         |
| `make e2e`             | build-tagged e2e tests (none yet)             |
| `make container-image` | Docker image from the release artifact        |
| `make release`         | goreleaser release                            |

## Conventions

- Go, structured logging with **logrus**.
- **Config**: typed struct in `cmd/relay/main.go`, read once from env at the
  composition root and validated there. Never read env/flags in business logic.
  Logging is 12-factor: STDOUT only, `LOG_FORMAT=text|json` selects the
  format (no `LOG_FILENAME`).
- **No secrets / PII in logs**: do not log full message bodies at debug/info.
  The Mailgun API key must never appear in output.
- **Tests are hermetic** (T03): local listeners + mocks; no live network or
  upstream dependency.
- **TDD** (T01): write tests first, mocking `driver.Driver`, then implement.
- All code and docs are in English.
