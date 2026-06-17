## 1. Prerequisite

- [x] 1.1 Confirm `enforce-record-required-fields` has been archived before applying this change

## 2. Database

- [x] 2.1 Add forward migration with nullable `label`, `format`, `release_year`, `country`, `condition`, and `notes` columns
- [x] 2.2 Add rollback migration removing the metadata columns

## 3. Handler Persistence

- [x] 3.1 Update `POST /records` SQL to insert optional metadata fields and return them
- [x] 3.2 Update `PUT /records/{id}` SQL to update optional metadata fields and return them
- [x] 3.3 Update `GET /records` SQL and scan path to return optional metadata fields
- [x] 3.4 Update `GET /records/{id}` SQL and scan path to return optional metadata fields

## 4. Contract Check

- [x] 4.1 Confirm `api/openapi.yaml` declares all optional metadata fields on request and response models
- [x] 4.2 Regenerate OpenAPI generated code only if the schema changes during implementation

## 5. Tests

- [x] 5.1 Add create-record test coverage for persisting and returning optional metadata
- [x] 5.2 Add update-record test coverage for persisting and returning optional metadata
- [x] 5.3 Add list-records test coverage for returning metadata fields when present
- [x] 5.4 Add get-record-by-id test coverage for returning metadata fields when present
- [x] 5.5 Preserve coverage for records that omit optional metadata

## 6. Verification

- [x] 6.1 Run `go test ./...`
- [x] 6.2 Run `go vet ./...`
- [x] 6.3 Run `openspec validate --all`
