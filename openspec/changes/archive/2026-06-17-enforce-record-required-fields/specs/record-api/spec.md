## MODIFIED Requirements

### Requirement: Create record
The system SHALL allow a client to create a vinyl record. `title` and `artist`
are required non-empty strings; `label`, `format`, `releaseYear`, `country`,
`condition`, and `notes` are optional.

#### Scenario: Valid record is created
- GIVEN a client submits a valid JSON request with non-empty `title` and `artist`
- WHEN the client sends `POST /records`
- THEN the system SHALL persist the record
- AND return `201 Created`
- AND return the created record including `id`, `title`, `artist`, `createdAt`, and `updatedAt`

#### Scenario: Optional metadata is provided
- GIVEN a client submits a request including any of `label`, `format`, `releaseYear`, `country`, `condition`, or `notes`
- WHEN the client sends `POST /records`
- THEN the system SHALL persist the provided optional fields
- AND return them in the created record

#### Scenario: Request body is invalid
- GIVEN a client submits a malformed or non-conforming JSON body
- WHEN the client sends `POST /records`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response

#### Scenario: Request body is missing required fields
- GIVEN a client submits a JSON request without `title` or without `artist`
- WHEN the client sends `POST /records`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response
- AND SHALL NOT persist a record

#### Scenario: Request body has blank required fields
- GIVEN a client submits a JSON request where `title` or `artist` is empty or whitespace-only
- WHEN the client sends `POST /records`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response
- AND SHALL NOT persist a record

### Requirement: Update record
The system SHALL allow a client to update an existing vinyl record. The request
accepts the same fields as record creation: `title` and `artist` are required
non-empty strings; `label`, `format`, `releaseYear`, `country`, `condition`,
and `notes` are optional.

#### Scenario: Record exists
- GIVEN a record exists with a known ID
- WHEN the client sends `PUT /records/{id}` with non-empty `title` and `artist`
- THEN the system SHALL update the record
- AND update `updatedAt`
- AND return `200 OK`
- AND return the updated record

#### Scenario: Record does not exist
- GIVEN no record exists for the requested ID
- WHEN the client sends `PUT /records/{id}`
- THEN the system SHALL return `404 Not Found`

#### Scenario: Request body is invalid
- GIVEN a client submits a malformed or non-conforming JSON body
- WHEN the client sends `PUT /records/{id}`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response

#### Scenario: Request body is missing required fields
- GIVEN a record exists with a known ID
- AND a client submits a JSON request without `title` or without `artist`
- WHEN the client sends `PUT /records/{id}`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response
- AND SHALL NOT update the record

#### Scenario: Request body has blank required fields
- GIVEN a record exists with a known ID
- AND a client submits a JSON request where `title` or `artist` is empty or whitespace-only
- WHEN the client sends `PUT /records/{id}`
- THEN the system SHALL return `400 Bad Request`
- AND return an error response
- AND SHALL NOT update the record
