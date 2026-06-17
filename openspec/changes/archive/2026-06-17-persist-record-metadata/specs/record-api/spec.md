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

### Requirement: List records
The system SHALL allow a client to list all vinyl records.

#### Scenario: Records exist
- GIVEN one or more records exist
- WHEN the client sends `GET /records`
- THEN the system SHALL return `200 OK`
- AND return a JSON array of records

#### Scenario: Records with optional metadata exist
- GIVEN one or more records exist with optional metadata values
- WHEN the client sends `GET /records`
- THEN the system SHALL return `200 OK`
- AND return a JSON array of records
- AND each returned record SHALL include any optional fields that have values

#### Scenario: No records exist
- GIVEN no records exist
- WHEN the client sends `GET /records`
- THEN the system SHALL return `200 OK`
- AND return an empty JSON array

### Requirement: Get record by ID
The system SHALL allow a client to retrieve a single vinyl record by ID.

#### Scenario: Record exists
- GIVEN a record exists with a known ID
- WHEN the client sends `GET /records/{id}`
- THEN the system SHALL return `200 OK`
- AND return the matching record

#### Scenario: Record with optional metadata exists
- GIVEN a record exists with a known ID and optional metadata values
- WHEN the client sends `GET /records/{id}`
- THEN the system SHALL return `200 OK`
- AND return the matching record
- AND include any optional fields that have values

#### Scenario: Record does not exist
- GIVEN no record exists for the requested ID
- WHEN the client sends `GET /records/{id}`
- THEN the system SHALL return `404 Not Found`
- AND return an error response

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

#### Scenario: Optional metadata is updated
- GIVEN a record exists with a known ID
- AND a client submits a valid update request including any of `label`, `format`, `releaseYear`, `country`, `condition`, or `notes`
- WHEN the client sends `PUT /records/{id}`
- THEN the system SHALL persist the provided optional fields
- AND update `updatedAt`
- AND return `200 OK`
- AND return them in the updated record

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

### Requirement: Record model
The system SHALL represent records with the following fields. `id`, `title`,
`artist`, `createdAt`, and `updatedAt` are always present; `label`, `format`,
`releaseYear`, `country`, `condition`, and `notes` are optional.

- `id` (UUID)
- `title` (string)
- `artist` (string)
- `label` (string, optional)
- `format` (string, optional, e.g. `LP`)
- `releaseYear` (integer, optional, e.g. `1977`)
- `country` (string, optional)
- `condition` (string, optional, e.g. `Very Good Plus`)
- `notes` (string, optional)
- `createdAt` (date-time)
- `updatedAt` (date-time)

#### Scenario: Record is returned
- GIVEN any endpoint returns a record
- WHEN the response is serialized as JSON
- THEN the response SHALL include `id`, `title`, `artist`, `createdAt`, and `updatedAt`
- AND SHALL include any optional fields that have values
