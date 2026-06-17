## 1. Validation Behavior

- [x] 1.1 Add a shared request validation helper for record `title` and `artist`
- [x] 1.2 Reject `POST /records` before database insertion when `title` or `artist` is missing, empty, or whitespace-only
- [x] 1.3 Reject `PUT /records/{id}` before database update when `title` or `artist` is missing, empty, or whitespace-only
- [x] 1.4 Return `400 Bad Request` with the existing JSON error response shape for required-field validation failures

## 2. API Contract

- [x] 2.1 Document `400 Bad Request` for `POST /records` in `api/openapi.yaml`
- [x] 2.2 Document `400 Bad Request` for `PUT /records/{id}` in `api/openapi.yaml`
- [x] 2.3 Regenerate OpenAPI generated code if schema changes require it

## 3. Tests

- [x] 3.1 Add create-record tests for missing `title`, missing `artist`, and blank required fields
- [x] 3.2 Add update-record tests for missing `title`, missing `artist`, and blank required fields
- [x] 3.3 Add or preserve tests showing valid create and update requests still succeed
- [x] 3.4 Run `go test ./...`, `go vet ./...`, and OpenSpec validation
