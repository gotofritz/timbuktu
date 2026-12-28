## ADDED Requirements

### Requirement: Only some topics
`tbuk search --topic` SHALL search only documents with at least one of the topics, in every mode, and together with a metadata filter SHALL need both.

#### Scenario: Any of them
- **WHEN** `--topic go,food` is given
- **THEN** results come from documents with either

#### Scenario: Both topics
- **WHEN** a document has both
- **THEN** none of its chunks is repeated

#### Scenario: Unknown topic
- **WHEN** the topic does not exist
- **THEN** the command fails and names those that do

#### Scenario: No flag
- **WHEN** no topic is given
- **THEN** the results are what they were before topics existed
