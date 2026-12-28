## ADDED Requirements

### Requirement: Only some topics
`tbuk export --topic` SHALL write an ordinary archive that holds only the documents of the topics, with their files, metadata and topics, and every template.

#### Scenario: Contents
- **WHEN** a topic with 12 of 240 documents is exported
- **THEN** the archive has those 12 and none of the files of the others

#### Scenario: Imported
- **WHEN** that archive is imported
- **THEN** the 12 documents are there, and searches find them

#### Scenario: Unknown topic
- **WHEN** the topic does not exist
- **THEN** it fails, and no archive is made
