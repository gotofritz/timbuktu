## ADDED Requirements

### Requirement: Only some topics
`tbuk ask --topic` SHALL answer only from documents with at least one of the topics.

#### Scenario: One topic
- **WHEN** a question is asked with `--topic go`
- **THEN** every source has that topic

#### Scenario: Nothing there
- **WHEN** the topic has nothing on the question
- **THEN** it is treated as any question with nothing found
