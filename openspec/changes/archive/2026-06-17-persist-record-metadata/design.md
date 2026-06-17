## Context

The public record model already includes optional metadata fields in OpenSpec, OpenAPI, and generated Go types. The current database table and handler SQL only store and return the core fields, so submitted metadata is silently ignored.

This change should be applied after `enforce-record-required-fields` is archived so the updated create/update requirement text preserves the non-empty `title` and `artist` semantics already implemented there.

## Goals / Non-Goals

**Goals:**

- Add nullable storage for `label`, `format`, `releaseYear`, `country`, `condition`, and `notes`.
- Persist optional metadata during record creation.
- Persist optional metadata during record update.
- Return optional metadata from create, update, list, and get-by-id responses when values exist.
- Preserve existing behavior when optional metadata is omitted.

**Non-Goals:**

- Extend `GET /records?q=` search to `label` and `notes`.
- Add validation rules for optional metadata values.
- Change required-field validation for `title` and `artist`.
- Introduce a new persistence abstraction or repository layer.

## Decisions

- Store optional metadata in nullable columns on the existing `records` table.
  - Rationale: The fields are simple scalar attributes of a record and already belong to the public record model.
  - Alternative considered: store metadata in a JSON column. That would reduce migration churn for future fields but would make typed query/update behavior less explicit for the current API.

- Map `releaseYear` to a `release_year` integer database column.
  - Rationale: Keep JSON camelCase at the API boundary and snake_case in SQL, matching existing timestamp naming.

- Select and scan all record model fields anywhere a `Record` is returned.
  - Rationale: The `Record model` requirement applies to every endpoint that serializes a record.

- Keep search unchanged in this change.
  - Rationale: Search over `label` and `notes` depends on metadata storage, but it is a distinct behavior with its own hit/miss scenarios and should be implemented as a focused follow-up.

## Risks / Trade-offs

- Existing databases need a migration before the updated handlers run.
  - Mitigation: Add forward and rollback migrations and keep all new columns nullable.

- Handler SQL and scan lists become more repetitive.
  - Mitigation: Keep the change scoped to current patterns; introduce helper mapping only if tests show the repetition creates errors.

- Applying or archiving this before `enforce-record-required-fields` could overwrite overlapping create/update requirement text.
  - Mitigation: Archive `enforce-record-required-fields` first, then apply/archive this change.
