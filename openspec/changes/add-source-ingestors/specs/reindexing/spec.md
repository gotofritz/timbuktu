## ADDED Requirements

### Requirement: Documents that are not files
`tbuk reindex` SHALL read a document that is not a file from the raw archive, and SHALL extract it by the type stored with it, not by the end of its name.

#### Scenario: A note
- **WHEN** the embedding model has changed, and the user reindexes
- **THEN** the notes are embedded again, and none is skipped

#### Scenario: No extension
- **WHEN** the archived copy has no extension
- **THEN** the stored type decides how it is read
