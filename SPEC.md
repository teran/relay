# relay — SPEC

## 1. Overview

`relay` is a **server-class SMTP relay** written in Go. It accepts inbound
SMTP connections and forwards each message **synchronously** to an HTTP driver:
**Mailgun** (default) or **printer** (debug output). It is intended for
environments that cannot send SMTP outbound directly but can reach HTTP APIs.

- **Callers:** arbitrary SMTP clients on the network (untrusted).
- **External systems:** Mailgun HTTP API (outbound), optionally an SMTPS
  listener for TLS.
- **Observability:** Prometheus `/metrics` on a separate address.

Conformance codes: this document references the appspec criteria registry
(`reference/criteria/*`). Codes are the single source of truth; this SPEC never
duplicates their text.

## 2. Repository & CI

- **Repository host & path (R05):** `github.com/teran/relay` (GitHub).
- **CI provider decision (R06):** **GitHub Actions** — the repo host's native CI.
- **Default branch (R02):** `master`.
- **Implementation language (C02GO):** Go.
- **License (D08):** **MIT** — a documented deviation from the Apache-2.0
  default. Kept deliberately; recorded here so conformance knows it is intended.

## 3. Class (Q)

**Class: server** (Q01) — long-running, network-reachable, exposes an image.

Artefacts & build interface (B01–B06, R07):

- **Binary:** `relay`, built by **goreleaser** **outside any Dockerfile** (C06/B04).
- **Image:** `ghcr.io/teran/relay`, built from the release artifact (B04).
- **Release:** dedicated release workflow on `v*` tags (B01).
- **Build interface (R07):** `Makefile` exposes `build / test / lint / mutation /
e2e / container-image / release`; CI binds to this interface, never raw
  commands (N31). Parameterized by `APP_CLASS=server`.
- **Build metadata (B02):** `main.appVersion` / `main.buildTimestamp` injected
  via goreleaser ldflags.

## 4. Function

`relay` is **not** an MCP server and not a REST service; the appspec MCP
function branch does not apply. Its function is a **custom SMTP-in / HTTP-out
relay**:

- **Inbound:** SMTP on `:25` (plaintext) and optionally SMTPS on `:465` (TLS
  terminated **in-app** — legitimate for SMTP, which has no external
  reverse-proxy; S01 targets HTTP, not SMTP).
- **Outbound:** synchronous forward via the `driver.Driver` interface
  (`Send(ctx, from, to, body)`), implemented by the `mailgun` and `printer`
  adapters.

## 5. Architecture (A01/A03/A05)

Layered layout (A01): `cmd/relay` (composition root) → `driver` (interface +
adapters) + `smtp` (backend/session) → outbound HTTP.

- **Composition root:** `cmd/relay/main.go` — builds the config, wires the
  driver, backend, servers and the metrics endpoint.
- **Entrypoint wiring:** go-smtp `Backend`/`Session` buffer the message and
  call the driver.
- **Config (A05):** a single typed `config` struct in `cmd/relay/main.go`, read
  **once** from env (prefix `RELAY_`) via envconfig and **validated at the
  composition root** with ozzo-validation. Env is **never** read in business
  logic (N66). Known naming deviation from the spec convention
  (`ADDR`/`METRICS_ADDR`/`LOG_LEVEL` vs `LISTEN_ADDR`/`INTERNAL_ADDR`) — recorded
  in §12.
- **Error handling:** errors are returned to the caller and logged; no silent
  retry (X03).
- **Dependency boundaries (A03):** cross-package edges exist (`cmd→driver`,
  `cmd→smtp`, `smtp→driver`); the arch-gate (`go-arch-lint`, C07GO) is a **gap**
  to be enforced in CI (see §12).

## 6. Security

Security baseline (S01–S06, S11–S14): no in-app HTTPS (SMTP TLS is legitimate);
no shell/SQL/URL concatenation; no unsafe deserialization; secrets sourced from
env only. Class profile: **SRV** (server).

### Domain security audit (S14)

> **Domain security audit (S14) — SMTP-релей `relay`.**
> **Trust boundaries:** недоверенная SMTP-сеть (произвольные отправители, получатели, тела) → процесс → частично-доверенный Mailgun; metrics-эндпоинт на всех интерфейсах без auth; контейнер `scratch` от root.
> **Threat model:** открытое реле/spam-абьюз (нет auth, получатели не ограничены доменом); DoS (только `MaxMessageBytes`/`MaxRecipients`, `io.ReadAll` в RAM, нет rate-limit); утечка PII в логи (тело в `Logout`/`printer`); SSRF/экфильтрация API-ключа (нет scheme/host allowlist для `MailgunURL`); TLS без `MinVersion`; root в образе.
> **Data C-I-A:** тела писем (PII) — Restricted, **не логировать**, целостность байт-в-байт; API-ключ — Secret, env-источник, редокция; TLS-ключ — Secret, env-источник.
> **Domain requirements (hardened S-codes):** обязательный auth + ограничение получателей доменом (S26/S16); удаление тела из логов, редокция по `secret:true` (S02/SEC02/L05); scheme+host allowlist для исходящего URL, только `https://*.mailgun.net` (S19/SRV07); глобальный/per-IP rate-limit и лимит параллельных сессий (S21/SRV03); `MinVersion: TLS1.2`; `USER` + `cap-drop=ALL` + `read-only` в образе (S29/N63); gitleaks+gosec+govulncheck в CI (C03).
> **Checklist:** trust boundaries — да; threat model — да; data C-I-A — да; domain vectors — да; mapping vector→requirement — да; редокция S02/L05 — **нет** (нарушено); HITL (S12) — не применимо (нет destructive-операций); idempotency (X02) — не применимо (stateless); filesystem scope (S04) — не применимо (нет FS-доступа).

## 7. Data & State (X)

- **State model (X01):** **stateless** — no persistent state; per-session state
  lives only in memory.
- **Idempotency (X02):** N-A (no mutating persistent state).
- **Persistence (X04):** N-A (stateless).
- **Concurrency (X05):** go-smtp serves one goroutine per connection;
  `errgroup` supervises the listeners and metrics server; the Prometheus
  counter is concurrency-safe. No shared mutable state / files.

## 8. Logging (L)

- Logger: **logrus** (L01GO), structured, to stdout.
- **Deviation:** `LOG_FILENAME` (L03) and `LOG_FORMAT` (L04) are **not**
  implemented — format is hardcoded to text. Recorded in §12.
- **No secrets / PII in logs (L05/SEC05):** the full message body MUST NOT be
  logged. **Currently violated** — see §12.
- Startup banner as the first log line (B05/L06): the app logs
  `app_version` / `build_timestamp` on start.

## 9. Metrics & Observability (O) — server class

- **Internal endpoint on a separate address (O01):** `/metrics` on
  `METRICS_ADDR` (`:8081`), separate from the SMTP listeners.
- **Default HTTP metrics (O02):** Prometheus Go/process collectors on the
  default registry.
- **Upstream metrics (O03):** `mailgun_messages{status}` counter.
- **Listen/internal addresses via env (O04):** `ADDR`, `METRICS_ADDR`, `TLS_ADDR`
  are env-configurable.

## 10. CI/CD (R06–R10, C01–C09)

Provider: GitHub Actions. The canonical pipeline (`lint → test → mutation →
build → e2e → release`, R09) binds to the `Makefile` interface (R07/R08).

**Authorship declaration (C09):** this codebase is **hand-written**, so the
coverage floor is **85%** (`COVERAGE_THRESHOLD=85` in the Makefile) and the
AI-Generated Content disclaimer (D03/D10) is **not required** in the README.

**Required quality gates** (see §12 for conformance status):

- **Coverage gate (C01/C09):** total coverage ≥ the authorship-applicable
  threshold; build fails below.
- **Mutation hard gate (C02/C08GO):** gremlins with 80/80 thresholds.
- **Secret scan (C03):** gitleaks over git history as a hard gate.
- **SAST (C05GO):** gosec. **Dependency audit (C06GO):** govulncheck.
- **Lint (C03GO):** golangci-lint v2 with the strict set.
- **Arch-gate (C07GO/A03):** go-arch-lint enforcing the §5 edges.
- **Build outside Dockerfile (C06):** goreleaser; image packages the artifact.
- **e2e (C04/C09GO):** only when e2e tests exist (N31); none currently.

## 11. Docs (D)

- Artifact order (D09): `AGENTS.md → SPEC.md → README.md`.
- `SPEC.md` / `AGENTS.md` are strictly English (D02).
- `README.md` is English (D01, auto-EN on GitHub).
- Badges (D04): CI/Verify + Go Report Card + Go Reference present; license /
  coverage / mutation / SAST badges to be added (see §12).
- Community files (D05–D08): `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md`,
  `SECURITY.md`, `LICENSE` (MIT) at repo root.

## 12. Conformance status & known deviations

This SPEC describes the target contract. The current implementation deviates
on the following axes (defects to fix, or intended deviations recorded here):

| Code           | Status      | Item                                                                                                              |
| -------------- | ----------- | ----------------------------------------------------------------------------------------------------------------- |
| A04/N63        | ✅ now      | SPEC/AGENTS/Makefile/CODE_OF_CONDUCT created (this change).                                                       |
| D08            | ✅ intended | **LICENSE = MIT** (deliberate deviation from Apache-2.0 default).                                                 |
| D02/D09        | ✅ now      | AGENTS + SPEC in English, correct order.                                                                          |
| R07/N31        | ✅ now      | `Makefile` interface created; CI binds to `make <target>` (R08). Residual: goreleaser build/release steps call the action directly (needs `GITHUB_TOKEN`). |
| N01GO/C05/N33  | ✅ now      | `go.mod` pinned to **Go 1.27.5** (latest stable); CI `1.27.x`.                                                     |
| C01/C09        | ✅ now      | Coverage gate implemented (`make coverage`, 85% threshold, wired to CI); authorship declared in §10 (C09).        |
| C02/C08GO      | ✅ now      | Mutation hard gate implemented: gremlins 80/80 (C08GO) in CI.                                                      |
| C03/N28        | ✅ now      | gitleaks secret scan over full git history (C03), dedicated CI job.                                                |
| C03GO          | ✅ now      | golangci-lint v2 strict set (`.golangci.yml`), CI lint job.                                                         |
| C05GO/C06GO    | ✅ now      | gosec (sast) + govulncheck (vuln) CI jobs.                                                                         |
| C07GO/A03      | ✅ now      | `.go-arch-lint.yml` authored; go-arch-lint enforced in CI (lint-arch).                                             |
| L03            | ✅ intended | `LOG_FILENAME` deliberately omitted — 12-factor server, logs to STDOUT only (per decision).                       |
| L04            | ✅ now      | `LOG_FORMAT=text\|json` added (logrus formatter switch).                                                          |
| L05/S02/N06GO  | ❌ open     | **Full message body logged** (`smtp/session.go` Logout, `driver/printer/printer.go`); no `secret:true` redaction. |
| S19/N61        | ❌ open     | `MailgunURL` validated only as URL; add scheme/host allowlist.                                                    |
| S21/SRV03      | ❌ open     | No rate-limit / parallel-session cap.                                                                             |
| S26/S16        | ❌ open     | Open relay: no auth, recipients not restricted to `cfg.Domain`.                                                   |
| S29/N63        | ✅ now      | Image runs as non-root (`USER 65532`); `NET_BIND_SERVICE` granted at runtime to bind :25/:465.                    |
| TLS MinVersion | ❌ open     | `tls.Config` without `MinVersion`; set TLS1.2.                                                                    |
| R03/R04        | ❌ open     | Image tags incomplete (`-{commit}` missing; no master image).                                                     |
| A05 (names)    | ⚠️          | Env names `ADDR`/`METRICS_ADDR`/`LOG_LEVEL` deviate from `LISTEN_ADDR`/`INTERNAL_ADDR`.                           |
| O01/O03        | ⚠️          | Metrics OK; pprof/probes and upstream latency/size histograms missing.                                            |
| O01 (metrics auth) | ⚠️       | `/metrics` on `METRICS_ADDR` binds all interfaces **without auth**; record and bind to loopback/internal or add an auth proxy. |
| S02/L05 (redaction) | ⚠️       | No `secret:true` redaction guard (envconfig v1.4.0 lacks the mechanism); keys are not actively logged but there is no guard for future code. |
| X03/P01        | ⚠️          | No explicit outbound HTTP timeout to Mailgun (SDK default).                                                       |

**Conformant (strong points):** build outside Dockerfile (C06/B04), hadolint
(C08), hermetic tests (T03), `master` default branch (R02), separate metrics
address (O01 partial), typed/validated config at the composition root (A05
partial), stateless + concurrency safety (X05), no outbound action at startup
(A02).
