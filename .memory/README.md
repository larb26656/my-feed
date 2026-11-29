# Coding agent learning memory

Memory captures actionable lessons from actual experience across sessions. It complements the existing skills, project instructions, ADRs, coding standards, and automated checks. Memory is advisory: explicit human decisions and authoritative project documentation take precedence. Report conflicts rather than silently overriding them.

## Use

- Before non-trivial implementation or review, use [recall](../.agents/skills/recall/SKILL.md): scan [index.md](index.md), then read only relevant active lessons and check that they still apply.
- After a meaningful correction or discovery, use [learn](../.agents/skills/learn/SKILL.md) to evaluate and record reusable knowledge. Human feedback takes precedence over agent conclusions.
- Periodically use [consolidate](../.agents/skills/consolidate/SKILL.md) to review duplicates, conflicts, stale lessons, and opportunities for automated enforcement.

Commit memory changes to share them across sessions. An empty index is valid; do not seed lessons with hypothetical examples.

## Lesson format

Create one `.memory/lessons/<id>.md` per actionable lesson, with a stable, descriptive kebab-case ID matching its filename. Use the following format; evidence and references must identify real sources, or explicitly say they are unavailable. Do not claim verification without evidence.

```markdown
---
id: descriptive-lesson-id
tags:
  - relevant-area
status: active
source: human-review
---
# Title
## Trigger
When this lesson is relevant.
## Observation
What actually happened, distinguishing observation from inference.
## Lesson
The reusable insight.
## Prevention
Concrete actions to prevent recurrence, including an automated check when appropriate.
## Evidence
A PR, commit, test, or human feedback; state when unavailable.
## References
Relevant authoritative documentation, or none.
```

Use a truthful source such as `human-review`, `debugging`, or `implementation`. Keep secrets, sensitive information, conversation transcripts, temporary progress, and facts trivially obtainable from source code out of memory. When a standard already exists, capture the failure mode and prevention rather than copying it.

## Lifecycle and index

The index is the retrieval surface: list each lesson's ID as a link, status, tags, and a short trigger. Update it whenever a lesson changes. Only `active` lessons are recalled:

- `active`: applicable to future work.
- `superseded`: replaced by another lesson; link to the replacement in the lesson.
- `promoted`: incorporated into authoritative documentation or an automated check; link to it in the lesson.
- `obsolete`: no longer applicable; explain why in the lesson.

Retain inactive lessons for traceability. Consolidation may propose documentation or enforcement changes, but requires human approval before changing ADRs, coding standards, or other authoritative project documentation. Mark a lesson promoted only after the change exists, with a reference.
