## Why

The record API currently declares `title` and `artist` as required, but the implementation can accept missing values because generated request structs decode absent fields as empty strings. This change closes that contract gap before expanding the API surface with additional metadata fields.

## What Changes

- Reject create-record requests when `title` or `artist` is missing, empty, or whitespace-only.
- Reject update-record requests when `title` or `artist` is missing, empty, or whitespace-only.
- Return `400 Bad Request` with an error response for these validation failures.
- Preserve existing successful create/update behavior for requests with valid required fields.
- Document the validation behavior in the API contract and add focused tests.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `record-api`: Clarifies required-field validation semantics for create and update record requests.

## Impact

- `cmd/api/main.go`: request validation before insert/update.
- `api/openapi.yaml`: document `400 Bad Request` responses for create and update.
- Tests: add coverage for missing and blank required fields on `POST /records` and `PUT /records/{id}`.
