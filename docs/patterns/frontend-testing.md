# Frontend testing pattern

Test observable user behavior as independent business scenarios. Use the domain vocabulary in `GLOSSARY.md`. Prefer readable tests to coverage targets. Do not change product behavior merely to satisfy tests.

## Test layers

| Change | Default test kind | Boundary |
| --- | --- | --- |
| Pure transforms, validation, small isolated component logic | Vitest unit/component | Public function or component |
| Navigation, page interaction, loading, errors, user-visible state | Browser integration | Playwright with HTTP API mocked |
| Production frontend, backend and persistence working together | Real E2E | Real system; designed separately |
| Domain selection, persistence and watermark correctness | Backend tests | See [backend testing](testing.md) |

Browser integration is the primary frontend regression layer. Mock HTTP, not React hooks, queries, or state. It cannot prove real API compatibility, authentication, or persistence. Keep mocks aligned with the OpenAPI contract and generated types where practical.

## Scenario ownership

| Scenario | Owns the proof |
| --- | --- |
| Source Story selection and Seen watermark rules | Backend tests |
| Displaying Story responses and navigating to Source Feed | Browser integration |
| Sending the loaded watermark, and UI after success or failure | Browser integration |
| Full system contract and persistence | Real E2E, when introduced |

A second layer should prove a distinct concern, not repeat a scenario matrix. Existing tests can evolve opportunistically; do not migrate everything at once.

## Browser test structure

Specs describe one primary behavior per case with `// Arrange`, `// Act`, and `// Assert`; multiple assertions may prove one outcome. Keep important user actions and assertions visible. Page Objects own locators and interactions; reusable UI can be composed as Component Objects. Bind static locators to public `readonly` properties in constructors; use methods for parameterized locators. Keep mock API concerns separate so Page Objects can serve future E2E tests. Provide shared dependencies via Playwright fixtures and fresh mutable data per test.

Prefer role and accessible name, then label or meaningful text, then test IDs where needed. Avoid selectors coupled to CSS or DOM structure. Mock only expected application API calls and fail clearly on unexpected calls. Use explicit deterministic data, auto-wait and retrying assertions; do not use fixed sleeps. Keep traces on failure. Cover mobile behavior when relevant without duplicating the entire matrix.

## Running

From `frontend/`: `pnpm test` runs Vitest, `pnpm typecheck` checks TypeScript including browser tests, and `pnpm test:browser` runs browser integration. Install Chromium first with `pnpm exec playwright install chromium`. CI installs browser dependencies and runs the browser suite on PRs; Lefthook runs it on frontend changes before push. Browser integration does not require a backend.
