## 1. Prerequisite

- [ ] 1.1 Confirm `persist-record-metadata` has been implemented and archived before applying this change

## 2. Search Implementation

- [ ] 2.1 Update `GET /records` search SQL to match `label` in addition to `title` and `artist`
- [ ] 2.2 Update `GET /records` search SQL to match `notes` in addition to `title`, `artist`, and `label`
- [ ] 2.3 Preserve current behavior when `q` is omitted or empty
- [ ] 2.4 Preserve current title and artist search behavior

## 3. Tests

- [ ] 3.1 Add search test coverage for records matching by `label`
- [ ] 3.2 Add search test coverage for records matching by `notes`
- [ ] 3.3 Add search test coverage for no metadata search matches
- [ ] 3.4 Preserve or add search test coverage for omitted or empty `q`

## 4. Verification

- [ ] 4.1 Run `go test ./...`
- [ ] 4.2 Run `go vet ./...`
- [ ] 4.3 Run `openspec validate --all`
