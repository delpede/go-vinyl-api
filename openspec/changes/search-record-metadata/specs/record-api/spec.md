## MODIFIED Requirements

### Requirement: Search records
The system SHALL allow a client to search records using a `q` query parameter
that matches against `title`, `artist`, `label`, and `notes`.

#### Scenario: Matching records exist
- GIVEN one or more records match the search term
- WHEN the client sends `GET /records?q={term}`
- THEN the system SHALL return `200 OK`
- AND return a JSON array containing only records whose `title`, `artist`, `label`, or `notes` match the term

#### Scenario: Record matches by label
- GIVEN one or more records have a `label` that matches the search term
- WHEN the client sends `GET /records?q={term}`
- THEN the system SHALL return `200 OK`
- AND return a JSON array containing those matching records

#### Scenario: Record matches by notes
- GIVEN one or more records have `notes` that match the search term
- WHEN the client sends `GET /records?q={term}`
- THEN the system SHALL return `200 OK`
- AND return a JSON array containing those matching records

#### Scenario: No records match
- GIVEN no records match the search term
- WHEN the client sends `GET /records?q={term}`
- THEN the system SHALL return `200 OK`
- AND return an empty JSON array

#### Scenario: No search term provided
- GIVEN the `q` parameter is omitted
- WHEN the client sends `GET /records`
- THEN the system SHALL return all records
