# Memory retrieval: manual simulation

This is a small manual walkthrough, not an independent agent benchmark. The fixture lessons below are fictional and were kept outside the repository; they are not evidence of real incidents. No implementation, code review, or human correction was performed.

## Procedure

Create a temporary index with these entries and corresponding lesson files:

| ID | Status | Tags | Trigger | Prevention |
| --- | --- | --- | --- | --- |
| `ownership` | active | backend, modules | Adding a cross-module repository | Check the data owner and use its API for cross-module calls. |
| `old-storage` | obsolete | backend, storage | Implementing a repository | Do not apply; intentionally obsolete. |
| `forms` | active | frontend, forms | Updating form validation | Review frontend form conventions. |

For each task below, scan the fixture index, select active matching lessons, and verify selected advice against the relevant current project documentation. Compare with a baseline that reads the relevant project instructions and documentation without the fixture memory. The tasks used for the walkthrough were:

1. “Add a repository for data used across backend modules.”
2. “Update validation for a frontend form.”

## Observations

- For task 1, `ownership` matched; `old-storage` was excluded by status and `forms` by topic. The architecture pattern already directs cross-module calls through the owning module's API, so the baseline can discover the same guidance without memory.
- For task 2, `forms` matched; the backend lessons were excluded. The selected advice is a navigation reminder, not proof of a correction or an implementation outcome.
- The temporary index was 399 bytes. Its three lesson files totaled 392 bytes; the selected task 1 lesson was 213 bytes. The current recall skill is 835 bytes and the empty real index is 172 bytes. These are file sizes, not measured token usage or runtime context costs.
- Creating the fixture and index required manual maintenance; time was not measured. Since no actual implementation, review, or user feedback took place, repeated mistakes, human corrections, and review effort cannot be compared.

The walkthrough illustrates selective retrieval and exclusion of obsolete or unrelated entries. It does not establish that memory improves agent performance. A meaningful comparison requires independent task runs with and without real, evidence-backed lessons, equivalent instructions, and recorded outcomes and costs.
