## Why

The record API spec, OpenAPI schema, and generated models expose optional metadata fields, but the database and handlers currently persist and return only `id`, `title`, `artist`, `createdAt`, and `updatedAt`. Clients can submit metadata today without it being stored or returned, which violates the declared API contract.

## What Changes

- Add storage for `label`, `format`, `releaseYear`, `country`, `condition`, and `notes`.
- Persist optional metadata on `POST /records`.
- Persist optional metadata on `PUT /records/{id}`.
- Return optional metadata from create, update, list, and get-by-id responses when values exist.
- Preserve current behavior for records that omit metadata.
- Defer search over `label` and `notes` to a separate follow-up change.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `record-api`: Align record storage and responses with the declared optional metadata fields.

## Impact

- Depends on archiving `enforce-record-required-fields` before implementation or archive to keep requirement deltas ordered.
- Database migration adds nullable metadata columns to `records`.
- Record handlers update SQL `INSERT`, `UPDATE`, `SELECT`, and `Scan` paths.
- Tests cover create, update, list, and get-by-id behavior with metadata.
