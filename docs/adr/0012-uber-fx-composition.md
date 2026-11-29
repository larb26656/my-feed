# ADR 0012 — Uber Fx for application composition

## Status

Accepted

## Context

Production bootstrap and the HTTP integration harness each hand-wire the same module graph. Adding a cross-module dependency or overriding an external boundary for a test means editing multiple composition roots. Background workers and process lifecycle make that duplication harder to keep honest. Hexagonal module boundaries and provider API contracts ([ADR 0004](./0004-module-api-contracts.md)) stay; only the composition mechanism needs to change.

## Decision

- Use Uber Fx (`go.uber.org/fx`) for dependency composition, selective activation, lifecycle, and integration-test assembly
- Keep constructor injection; domain, application services, repository ports, and `api` packages must not import Fx
- Declare each feature module’s providers in `internal/modules/<name>/fx`; platform pieces get their own thin Fx modules; `bootstrap` remains the production composition root
- A module `Provide`s only; HTTP/MCP/workers/listen activate via explicit named options (for example `entry.HTTP`), never as a side effect of registering providers
- Repositories and concrete `*Service` values are `fx.Private`; peers resolve provider `api` interfaces. Where an orchestrator is the real implementation (for example `sourcelifecycle` for Source lifecycle/removal/preview), that orchestrator is the sole Fx provider of those interfaces
- Integration tests compose through a shared Fx harness (`fxtest`) that reuses production module providers; unit tests stay direct construction. Override external boundaries with `fx.Replace`, not a custom DI layer
- Do not change domain models, business behavior, Gin/SQLite/gomock, or transaction propagation ([ADR 0011](./0011-transaction-propagation.md)) as part of adopting Fx

## Consequences

- Source (and similar seams) must take cross-module ports in constructors rather than post-`New` setters so the graph and overrides stay honest
- Module HTTP fixtures can keep omitting auth and fetch workers; full assembly remains a Bootstrap concern
- Arch-lint must allow `modules/*/fx` as composition-only packages and forbid business layers from depending on them or on Fx
