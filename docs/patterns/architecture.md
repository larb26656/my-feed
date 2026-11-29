# Architecture

## Modular monolith

The Go backend runs as a single process and uses hexagonal architecture to keep business logic behind ports. Source and Entry own their respective domain rules. Fetch owns the Fetch Job lifecycle and coordinates with Source and Entry through API contracts owned by Source and Entry. Bootstrap is the production composition root: it assembles module Fx packages, activates HTTP/MCP/workers, and manages process lifecycle. See [ADR 0001](../adr/0001-architecture.md), [ADR 0002](../adr/0002-in-process-fetch.md), and [ADR 0012](../adr/0012-uber-fx-composition.md).

## Dependency direction

Arrows show package dependencies.

```mermaid
flowchart TD
    CMD["cmd/api"] --> BOOT["bootstrap"]
    BOOT --> MODFX["modules/*/fx"]
    BOOT --> PLATFX["platform/*/fx"]
    MODFX --> HTTP["adapter/http"]
    MODFX --> SERVICE["service"]
    MODFX --> SQLITE["adapter/sqlite"]
    HTTP --> SERVICE
    HTTP --> DOMAIN["domain"]
    SERVICE --> DOMAIN
    SERVICE --> REPO["repository port"]
    SQLITE --> REPO
    SQLITE --> DOMAIN
    REPO --> DOMAIN
    REPO --> TX["platform/database Executor"]
    DOMAIN --> ERR["platform/apperr"]
```

Keep HTTP and SQLite dependencies in adapters. Services depend on repository contracts with explicit operations. Repository adapters use the platform `Executor`, which picks up an ambient transaction from context when one is active. For calls from one module to another, inject the providing module’s API contract. Keep repository access inside the owning module for those calls. Uber Fx composes the implementations; domain, service, repository, and `api` packages stay Fx-free. See [ADR 0004](../adr/0004-module-api-contracts.md), [ADR 0011](../adr/0011-transaction-propagation.md), and [ADR 0012](../adr/0012-uber-fx-composition.md).

### Composition (provide vs activate)

Each feature module owns a thin `internal/modules/<name>/fx` package that declares `Module` (providers only) and named activations such as `HTTP`, `MCP`, or `Workers`. Platform concerns (database pool, HTTP router groups) have their own thin Fx modules. **Provide ≠ activate:** registering providers does not mount routes, register MCP tools, or start workers; the composition root opts into those activations explicitly. Repositories and concrete `*Service` values are `fx.Private`; peers resolve provider `api` interfaces. Sole providers stay honest (Source service for Reader/EntryReader; `sourcelifecycle` for Lifecycle/SourceRemover/SourceDeletionPreview).

`bootstrap.ProductionOptions` is the production graph. Integration tests reuse the same module Fx packages through `internal/testkit/fxtest.NewApp`, listing only the modules and activations each scenario needs. Override external boundaries with `fx.Replace`. Do not maintain a second hand-wired module graph for tests.

Run `make check-arch` to verify module boundaries. The configuration in [backend/.gomodulith.yaml](../../backend/.gomodulith.yaml) discovers every feature module under `internal/modules/` and limits imports between those modules to the provider's `api` packages. Bootstrap, platform, and test helpers live outside the feature module directory. Cross-module use cases such as `sourcelifecycle` live under `internal/modules/` and depend only on other modules' `api` packages; their Fx packages bind the orchestrator as the sole provider of those interfaces.

[backend/.go-arch-lint.yml](../../backend/.go-arch-lint.yml) checks direct imports between layers using the same rules for every feature module. Composition packages (`modules/*/fx`) may depend on that module’s layers and Fx; business layers must not import Fx or composition packages. Platform packages can depend on other platform packages and external libraries. Imports from platform into any feature layer, including its `api` package, fail the check.

## Layer responsibilities

| Layer | Responsibility |
| --- | --- |
| Domain | Own aggregate invariants, initial state, and transitions. Define module-specific application errors. [Domain pattern](./domain.md) |
| Application service | Coordinate domain operations and persistence. Own transaction boundaries for operations that require atomic writes. [Application service pattern](./application.md) |
| Repository port and SQLite adapter | Declare persistence operations in the port. Implement SQL, row mapping, constraints, and storage error translation in the adapter. [Persistence pattern](./persistence.md) |
| HTTP adapter | Register routes, bind request DTOs, invoke services, and map results to response DTOs. [HTTP API pattern](./http.md) |
| Platform | Provide shared database and transaction primitives, typed errors, and HTTP helpers. [Application error pattern](./errors.md) |
| Module Fx (`modules/*/fx`) | Declare providers and named activations; keep business packages Fx-free. [ADR 0012](../adr/0012-uber-fx-composition.md) |
| Bootstrap | Production composition root: assemble module Fx packages, activate HTTP/MCP/workers, manage process lifecycle. [Module scaffold](./module-scaffold.md) |

## Consistency boundaries

An aggregate enforces its own invariants through domain methods. A use case can coordinate changes across aggregates or modules. When those writes must commit together, the use case calls `WithinTransaction`; nested calls join the outer transaction, and repository work on that context shares it automatically. SQLite constraints and conditional updates enforce persistence invariants under concurrent writes.

## Deployment scope

The backend uses Gin, SQLite through `database/sql`, and Goose migrations. The API and fetch workers share the process. See the [SQLite deployment decision](../adr/0003-sqlite-for-self-hosting.md) for storage constraints. Introduce additional infrastructure or patterns such as an outbox, separate read models, or a separate worker process when a concrete requirement calls for them.
