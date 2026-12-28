# storage Specification

## Purpose

One SQLite file that outlives a crash and refuses to be read wrongly.

## Requirements

### Requirement: Schema version
The database SHALL record the version of its schema, and a program SHALL refuse one that is newer than it knows.

#### Scenario: Newer database
- **WHEN** the database was made by a newer program
- **THEN** it is refused

#### Scenario: Opened again
- **WHEN** a database is opened twice
- **THEN** nothing changes the second time

#### Scenario: Crash halfway
- **WHEN** a change of schema fails
- **THEN** the database is as it was

### Requirement: Replacing chunks
The chunks of a document SHALL be replaced all at once, together with the full-text index.

#### Scenario: Replaced
- **WHEN** a document has new chunks
- **THEN** the old ones are gone from the index too
