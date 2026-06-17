## 1. Prerequisite

- [x] 1.1 Confirm `persist-record-metadata` has been implemented and archived before applying this change

## 2. Search Implementation

- [x] 2.1 Update `GET /records` search SQL to match `label` in addition to `title` and `artist`
- [x] 2.2 Update `GET /records` search SQL to match `notes` in addition to `title`, `artist`, and `label`
- [x] 2.3 Preserve current behavior when `q` is omitted or empty
- [x] 2.4 Preserve current title and artist search behavior

## 3. Tests

- [x] 3.1 Add search test coverage for records matching by `label`
- [x] 3.2 Add search test coverage for records matching by `notes`
- [x] 3.3 Add search test coverage for no metadata search matches
- [x] 3.4 Preserve or add search test coverage for omitted or empty `q`

## 4. Verification

- [x] 4.1 Run `go test ./...`
- [x] 4.2 Run `go vet ./...`
- [x] 4.3 Run `openspec validate --all`
