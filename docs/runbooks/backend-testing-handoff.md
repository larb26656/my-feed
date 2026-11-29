# Backend testing handoff

Session status for migrating the suite toward `docs/patterns/testing.md`. Durable testing rules live in that pattern; this runbook holds checklist, baseline, and next-session prompt only.

Local tickets (gitignored): `.scratch/backend-testing-follow-up/` (prior Phase 2 under `.scratch/backend-testing-standard/`).

## Done (Phase 0–1)

- Testing pattern document established as the single standard
- `go.uber.org/mock` + generate for `entry/repository` and `source/api.EntryReader`
- `entry/service` tests on gomock
- Canonical fixtures: `internal/testkit/source`, `internal/testkit/entry`

## Phase 2 — status

Done (items 1–4 and 6):

1. **Fetch service unit → gomock** — shrink `fetch/service/service_test.go` mega-fakes; generate mocks for injected ports
2. **Auth HTTP ↔ testkit** — align AAA/`testkit.Request`; use Bootstrap when middleware is required
3. **Fetch + sourcetype HTTP** — contract + representative outcomes only (`fxtest.NewApp` + module Fx activations; no worker loops)
4. **Auth sqlite Persistence** — constraints/round-trip with migrations + fixtures
6. **Other service units → gomock** — after fetch; skip pass-through services already covered by HTTP

Remaining opportunistic (item 5 — not claimed finished):

5. **Expand fixtures** — common seeds (e.g. deactivated Push); replace noisy raw SQL; consumer aliases must call canonical fixtures

## Phase 3 — deferred until pain

- Split unit vs integration in CI / build tags when the suite is slow
- Mandatory `-race` in CI when cost is acceptable
- ADR only if a CI split is hard to reverse
- Do **not** start Phase 3 without documented suite pain

## Suite baseline (2026-11-29)

Recorded after Uber Fx composition migration (ticket 06 verify). Commands from `backend/`:

| Check | Result | Wall time (approx.) |
| --- | --- | --- |
| `go test ./...` | pass | ~19s |
| `go test -race ./...` | pass | ~26s |
| `go test -count=3` on fxtest + bootstrap + module HTTP/MCP adapters | pass (no flakes) | ~6s (warm cache) |

HTTP/MCP integration fixtures use `internal/testkit/fxtest.NewApp` with production module Fx packages; the old `testkit/api` harness is gone. Production composition is checked with `fx.ValidateApp` on `bootstrap.ProductionOptions` plus Bootstrap start/stop (`NewWithConfig` / `Close`). See [ADR 0012](../adr/0012-uber-fx-composition.md).

Hermeticity / isolation notes (material, no suite pain found):

- Outbound HTTP in tests is stubbed (`httptest`, custom `RoundTripper` / fixture transports); no live external network dependency observed for a green suite.
- DB isolation stays on temp-file SQLite via the Fx harness / `testkit.NewDatabase(t)` (production Goose migrations, cleanup); parallel-safe per testkit contract.
- Suite runtime (~19–26s local) does **not** justify starting Phase 3.

## Next-session prompt (copy/paste)

```text
Backend testing residuals from docs/runbooks/backend-testing-handoff.md.
Phase 2 items 1–4 and 6 are done; expand-fixtures remains opportunistic only.
Do not blindly “continue Phase 2”. Do not start Phase 3 without documented suite pain.
Do not re-bundle Balanced Feed ranking/pagination Persistence scenarios into one mega-test.
Rules: docs/patterns/testing.md. Local tickets if present: .scratch/backend-testing-follow-up/issues/
```
