## ADDED Requirements

### Requirement: Only some topics
`tbuk reindex --topic` SHALL reindex only documents with at least one of the topics.

#### Scenario: One topic
- **WHEN** it runs with `--topic go`
- **THEN** the other documents are untouched
