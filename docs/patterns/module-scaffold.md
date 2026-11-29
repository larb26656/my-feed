# Module scaffold

Use this layout when adding a module under `backend/internal/modules/`. Add packages and files as their responsibilities appear.

## Directory layout

```text
internal/modules/{module}/
  api/                   # Provider-owned contracts for other modules
  domain/
    {entity}.go          # Aggregate state, invariants, and transitions
    {entity}_test.go     # Domain tests with no database dependency
    error.go             # Module-specific application error definitions
  repository/
    {entity}.go          # Repository port and query types
  service/
    {entity}.go          # Application operations and service inputs
  adapter/
    http/
      handler.go         # Gin routes and request handling
      request.go         # Request DTOs, query options, and binding tags
      response.go        # Response DTOs and domain-to-response mapping
    sqlite/
      {entity}.go        # SQL implementation of the repository port
  fx/
    module.go            # Module providers + named HTTP/MCP/worker activations
```

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `domain` | Own aggregate invariants and transitions. Define custom errors in `error.go` after checking the shared definitions. See [Application error pattern](./errors.md). |
| `repository` | Declare the persistence operations and query types that the module uses. See [Persistence pattern](./persistence.md). |
| `service` | Orchestrate domain operations through repository ports. Declare typed operation inputs here. See [Application service pattern](./application.md). |
| `adapter/http` | Register routes in `handler.go`, bind transport inputs defined in `request.go`, and serialize DTOs defined in `response.go`. See [HTTP API pattern](./http.md). |
| `adapter/sqlite` | Implement the repository port, map rows to domain values, and translate recognized storage errors. |
| `fx` | Composition only: provide repositories/services/API bindings; export named activations (`HTTP`, `MCP`, …). Domain, service, repository, and `api` must not import Fx. See [ADR 0012](../adr/0012-uber-fx-composition.md). |

Use domain terms for entity types and filenames. Name the port `repository.Repository` for a module with a single repository. Use unexported HTTP DTOs such as `createProductRequest` and `productResponse`.

## Composition wiring

Declare construction in `internal/modules/{module}/fx`. Production bootstrap includes that module’s `Module` plus the activations it needs via `bootstrap.ProductionOptions`. Do not hand-wire a second graph in tests or bootstrap.

1. In `fx.Module`, provide the SQLite repository (private), construct the service (private), and bind provider-owned `api` interfaces peers need.
2. Export named activations (`HTTP`, `MCP`, workers) as separate Fx options that invoke route/tool/lifecycle registration. Providing the module alone must not start work.
3. For module-to-module calls, inject the provider’s `api` interface in the caller’s constructor; the provider’s Fx package is the sole binder for that interface (or the owning orchestrator’s Fx package when that orchestrator is the real implementation). See the [application service pattern](./application.md#module-to-module-calls).
4. Keep cross-module behavior in an orchestration service rather than bootstrap. See [cross-module use cases](./application.md#cross-module-use-case).

## Migrations

Add Goose SQL migrations under `migrations/` when the module introduces or changes persisted data. Include the applicable `-- +goose Up` and `-- +goose Down` sections. Use primary keys and unique constraints to enforce identity and uniqueness, and use `CHECK` constraints for invariants such as nonnegative stock. Apply and inspect migrations with `make migrate` and `make migrate-status`.
