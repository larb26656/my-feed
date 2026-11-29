---
name: learn
description: Capture a reusable project lesson from implementation, debugging, review, or meaningful human correction; use when asked to learn or record a lesson.
---

# Learn

1. Identify the actual experience, correction or discovery, and its evidence. Distinguish human feedback from agent inference; human feedback takes precedence. If the lesson is not reusable, explain why and stop.
2. Search `.memory/index.md` and relevant lesson files for duplicates, including alternate terms. Update an existing lesson when it captures the same failure mode; otherwise create one lesson per actionable insight.
3. Check relevant project instructions, ADRs, and standards. If they already cover the subject, capture the observed failure mode and concrete prevention, linking to the existing guidance rather than copying it.
4. Follow the format and exclusions in `.memory/README.md`. Record real evidence or explicitly state that it is unavailable; do not present assumptions as facts or claim unverified results. Prefer a test, linter, hook, or CI check when practical.
5. Update `.memory/index.md` with the lesson link, status, tags, and trigger. Report what changed and any proposed enforcement.
