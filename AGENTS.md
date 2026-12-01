## Agent skills

### Issue tracker

Issues live as markdown under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: root `GLOSSARY.md` + `docs/adr/`. See `docs/agents/domain.md`.

## Backend architecture

Before designing, implementing, or reviewing backend changes, read and follow the [backend architecture pattern](docs/patterns/architecture.md). Preserve its dependency direction, module boundaries, and transaction ownership.

### Backend API pattern

When adding or changing Gin endpoints, request/response DTOs, error envelopes, or cursor pagination, see the [HTTP API pattern](docs/patterns/http.md).

When defining or wrapping typed backend errors, see the [application error pattern](docs/patterns/errors.md).

### Backend testing

When writing or changing backend tests, follow the [testing pattern](docs/patterns/testing.md).
Use the `Test layers` and `Scenario ownership` tables there first to decide where a test belongs before creating files.

### Frontend testing

When writing or changing frontend tests, follow the [frontend testing pattern](docs/patterns/frontend-testing.md). Use its Test layers and Scenario ownership tables before choosing tests.

### Git hooks

This repository uses `lefthook.yml` for local git hooks. When adding or changing hook automation, update Lefthook jobs instead of introducing `.pre-commit-config.yaml`.

### Learning memory

Before non-trivial implementation or review, follow [recall](.agents/skills/recall/SKILL.md). After meaningful human corrections, consider using [learn](.agents/skills/learn/SKILL.md) to record reusable lessons. Continue following all existing project instructions.
