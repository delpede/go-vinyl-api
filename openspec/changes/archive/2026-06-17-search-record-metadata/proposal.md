## Why

The record API specification declares that `GET /records?q=` searches `title`, `artist`, `label`, and `notes`, but the current implementation only searches `title` and `artist`. This change closes the remaining search drift after metadata fields are persisted.

## What Changes

- Extend record search to match `label` and `notes` in addition to `title` and `artist`.
- Add explicit search scenarios for records matching by `label` and by `notes`.
- Preserve existing behavior for omitted or empty `q` values returning all records.
- Preserve existing behavior for searches that match `title` or `artist`.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `record-api`: Clarifies and implements metadata-aware record search for `label` and `notes`.

## Impact

- Depends on applying and archiving `persist-record-metadata` first, because the search implementation needs `label` and `notes` columns.
- `cmd/api/main.go`: update `GET /records` search SQL.
- Tests: add search hit/miss coverage for metadata fields and preserve existing title/artist search behavior.
