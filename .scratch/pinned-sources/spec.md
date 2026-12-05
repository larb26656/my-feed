# Pinned Sources

Status: Implemented; tickets resolved and reviews passed. Pull request: https://github.com/larb26656/my-feed/pull/28

## Purpose

Replace the automatic Your Sources sidebar list with sources explicitly pinned by the reader. Pins are navigation shortcuts and do not change fetching or which Entries appear in My Feed.

## Agreed behavior

- Rename the sidebar section to Pinned Sources on mobile and desktop.
- Allow at most 10 pinned Sources, including the manual Saved links Source.
- Provide pin/unpin actions in Manage Sources, including for Saved links.
- Reject an eleventh pin with an explanatory message asking the reader to unpin another Source first. Do not replace an existing pin automatically.
- Append newly pinned Sources to the end. Unpinning and pinning again appends the Source to the end.
- Store the selection and order on the server and share them across all devices of the single Reader.
- Start with no pins when the feature is introduced; do not automatically pin the previous sidebar Sources.
- Show an empty-state message with a shortcut to Manage Sources when no Sources are pinned.
- Deactivating a Source removes its pin and frees its slot. Reactivating does not restore its pin. Deleting a Source removes its pin.

## Sidebar editing

- Require entering Edit mode through an Edit button beside the section title before reordering.
- In Edit mode, show drag handles, unpin controls, and Save / Cancel actions.
- Support drag reordering on mobile and desktop, with press-and-hold on the mobile drag handle and move-up/move-down alternatives.
- Disable Source navigation while editing.
- Keep order changes and unpins as a local draft until Save. Cancel discards the complete draft.
- Add new pins through Manage Sources.
- On Save, if the shared pin collection has changed since editing began, reject the stale draft, explain the conflict, and load the latest collection for the reader to edit again. Do not overwrite concurrent changes.

## Current implementation context

- `frontend/src/hooks/queries/useSources.ts` currently requests the first 10 active Sources; backend default ordering is creation time ascending.
- `frontend/src/components/layout/AppSidebar.tsx` renders that automatic list on mobile and desktop.
- Source models currently have no pin state or order, and no server-backed preference module exists.
- `frontend/src/features/sources/SourceActions.tsx` currently excludes the manual Source from its action menu; Saved links must gain pin controls.

## Implementation constraints

- Preserve the single-Reader domain; multiple devices are Sessions, not separate Users.
- Follow the backend architecture, HTTP, typed error, and testing patterns when implementation begins.
- Enforce the limit and concurrent-edit protection on the server, including simultaneous pin requests.
- Keep API contracts and generated frontend types consistent.

## Acceptance examples

1. A fresh rollout shows an empty Pinned Sources section with a Manage Sources shortcut.
2. Pinning Saved links and nine other Sources fills the quota; another pin is rejected without changing the collection.
3. A newly pinned Source appears last on both mobile and desktop.
4. Reordering and unpinning in Edit mode followed by Cancel leaves persisted pins unchanged.
5. Saving an edited collection makes its order and removals visible on the reader's other devices.
6. A stale edit cannot overwrite a pin, unpin, reorder, deactivation, or deletion made elsewhere.
7. Deactivating a pinned Source frees one slot; reactivation does not automatically pin it again.

## Persistence decision

Use a dedicated source_pins table for source_id and position, and a singleton source_pin_state table for collection revision. Source module owns the collection; all membership/order updates and lifecycle cleanup are atomic with revision changes.
