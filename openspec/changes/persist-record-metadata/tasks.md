## 1. Prerequisite

- [ ] 1.1 Confirm `enforce-record-required-fields` has been archived before applying this change

## 2. Database

- [ ] 2.1 Add forward migration with nullable `label`, `format`, `release_year`, `country`, `condition`, and `notes` columns
- [ ] 2.2 Add rollback migration removing the metadata columns

## 3. Handler Persistence

- [ ] 3.1 Update `POST /records` SQL to insert optional metadata fields and return them
- [ ] 3.2 Update `PUT /records/{id}` SQL to update optional metadata fields and return them
- [ ] 3.3 Update `GET /records` SQL and scan path to return optional metadata fields
- [ ] 3.4 Update `GET /records/{id}` SQL and scan path to return optional metadata fields

## 4. Contract Check

- [ ] 4.1 Confirm `api/openapi.yaml` declares all optional metadata fields on request and response models
- [ ] 4.2 Regenerate OpenAPI generated code only if the schema changes during implementation

## 5. Tests

- [ ] 5.1 Add create-record test coverage for persisting and returning optional metadata
- [ ] 5.2 Add update-record test coverage for persisting and returning optional metadata
- [ ] 5.3 Add list-records test coverage for returning metadata fields when present
- [ ] 5.4 Add get-record-by-id test coverage for returning metadata fields when present
- [ ] 5.5 Preserve coverage for records that omit optional metadata

## 6. Verification

- [ ] 6.1 Run `go test ./...`
- [ ] 6.2 Run `go vet ./...`
- [ ] 6.3 Run `openspec validate --all`
