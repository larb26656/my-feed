## Agent skills

### Issue tracker

Issues live as markdown under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: root `GLOSSARY.md` + `docs/adr/`. See `docs/agents/domain.md`.

## Backend architecture

Before designing, implementing, or reviewing backend changes, read and follow the [backend architecture pattern](docs/patterns/architecture.md). Preserve its dependency direction, module boundaries, and transaction ownership.

Composition uses Uber Fx ([ADR 0012](docs/adr/0012-uber-fx-composition.md)): each feature module owns `internal/modules/<name>/fx` with `Module` (providers only) and named activations (`HTTP`, `MCP`, workers). Provide ≠ activate. Business packages stay Fx-free. Production enters through `bootstrap`; do not hand-wire a second module graph.

### Backend API pattern

When adding or changing Gin endpoints, request/response DTOs, error envelopes, or cursor pagination, see the [HTTP API pattern](docs/patterns/http.md).

When defining or wrapping typed backend errors, see the [application error pattern](docs/patterns/errors.md).

### Backend testing

When writing or changing backend tests, follow the [testing pattern](docs/patterns/testing.md).

HTTP/MCP integration fixtures compose with `internal/testkit/fxtest.NewApp`, reusing production module Fx packages and listing only needed activations. Override external boundaries with `fx.Replace`. Domain and service unit tests stay on direct construction / gomock.