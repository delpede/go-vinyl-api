## Context

The `record-api` capability already declares that `GET /records?q=` searches `title`, `artist`, `label`, and `notes`. The current implementation only filters on `title` and `artist`, with a TODO noting that `label` and `notes` should be added once those columns exist.

This change is a dependent follow-up slice after `persist-record-metadata`. It should not be applied until metadata columns are present and returned by the record handlers.

## Goals / Non-Goals

**Goals:**

- Extend `GET /records?q=` to match `label` and `notes`.
- Preserve search matching for `title` and `artist`.
- Preserve current behavior when `q` is omitted or empty.
- Add focused tests for metadata search hits and misses.

**Non-Goals:**

- Add metadata storage columns.
- Change the record model.
- Add full-text indexes, ranking, stemming, or pagination.
- Change search response shape or ordering.

## Decisions

- Continue using parameterized `ILIKE` substring matching.
  - Rationale: This matches the current title/artist search behavior and keeps the change focused on field coverage.
  - Alternative considered: PostgreSQL full-text search. That would be a larger behavioral change and should be proposed separately if needed.

- Search nullable metadata fields directly with `ILIKE`.
  - Rationale: `NULL ILIKE $1` does not match, which is the expected behavior for absent optional metadata.

- Treat this as a dependent slice after `persist-record-metadata`.
  - Rationale: The implementation must reference `label` and `notes` columns created by the metadata persistence change.

## Risks / Trade-offs

- Applying this before `persist-record-metadata` will break queries because `label` and `notes` columns will not exist.
  - Mitigation: Keep the prerequisite as the first task and apply this only after `persist-record-metadata` is archived.

- Broader `ILIKE` conditions may become slower as record count grows.
  - Mitigation: Accept the current simple search behavior for now; propose indexed/full-text search separately if performance becomes an issue.
