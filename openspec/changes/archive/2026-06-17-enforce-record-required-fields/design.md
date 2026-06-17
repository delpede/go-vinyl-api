## Context

`record-api` declares `title` and `artist` as required fields for create and update requests. The generated Go request type uses plain `string` fields, so missing JSON fields decode to empty strings and currently reach the insert/update paths unless explicit validation is added.

## Goals / Non-Goals

**Goals:**

- Enforce required `title` and `artist` values for `POST /records`.
- Enforce required `title` and `artist` values for `PUT /records/{id}`.
- Treat missing, empty, and whitespace-only required fields as invalid.
- Return `400 Bad Request` with the existing JSON error response shape.
- Keep validation behavior covered by focused tests.

**Non-Goals:**

- Add optional metadata persistence.
- Change the record database schema.
- Normalize, trim, or otherwise transform valid submitted values before persistence.
- Redesign the project error response format beyond documenting the current shape.

## Decisions

- Validate required fields in the handler layer after JSON decoding and before database writes.
  - Rationale: The drift exists at the API boundary, and validation must happen before `INSERT` or `UPDATE`.
  - Alternative considered: rely on generated OpenAPI structs or database constraints. Generated structs currently lack binding tags, and database `NOT NULL` constraints do not reject empty strings.

- Use `strings.TrimSpace(value) == ""` to classify blank required values.
  - Rationale: This rejects both empty strings and whitespace-only input while keeping the rule simple and deterministic.
  - Alternative considered: reject only missing fields. That would still allow useless blank records and would not match the proposed non-empty field contract.

- Keep valid value preservation unchanged.
  - Rationale: This change is about validation, not data normalization. Any trimming or canonicalization should be a separate contract decision.

## Risks / Trade-offs

- Existing clients that send missing or blank `title`/`artist` will start receiving `400 Bad Request` instead of successful writes.
  - Mitigation: This matches the existing API contract that already declares those fields required.

- The current OpenAPI schema marks fields as required but does not express whitespace-only rejection.
  - Mitigation: Document `400 Bad Request` responses now; richer schema-level validation can be considered separately if needed.
