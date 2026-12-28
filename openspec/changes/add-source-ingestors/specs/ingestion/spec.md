## ADDED Requirements

### Requirement: Documents that are not files
A document from a source other than the file system SHALL be known by its source and its address there, and SHALL be archived from its content, since no other copy is on the machine.

#### Scenario: Archived
- **WHEN** a note is ingested
- **THEN** its content is in the raw archive, with an extension that fits its type

#### Scenario: Cited
- **WHEN** a search finds a note
- **THEN** the result names its address, such as `joplin://<id>`

#### Scenario: Files as before
- **WHEN** a folder is ingested
- **THEN** the chunks and the metadata are what they were before sources existed
