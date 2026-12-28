## Purpose

Lets the user put documents on shelves, and work on one shelf at a time.

## ADDED Requirements

### Requirement: Giving topics
`tbuk ingest --topic` and `tbuk topic add` SHALL give a document topics. A document SHALL have any number of them, and a topic that is new SHALL be made.

#### Scenario: While ingesting
- **WHEN** a folder is ingested with `--topic go,programming`
- **THEN** every document ingested has both

#### Scenario: Later
- **WHEN** `tbuk topic add notes.md history` runs
- **THEN** the document has the topic too

#### Scenario: Ingested again
- **WHEN** a changed file is ingested without `--topic`
- **THEN** it keeps its topics

#### Scenario: Not ingested
- **WHEN** a file fails or is skipped
- **THEN** it gets no topic from that run

#### Scenario: Unknown document
- **WHEN** `tbuk topic add` names a path that is not in the knowledge base
- **THEN** it fails and names the path

### Requirement: Topics from folders
`tbuk ingest DIR --infer-topics` SHALL give each document the names of the folders between DIR and the file, beside those of `--topic`.

#### Scenario: Nested
- **WHEN** `docs` holds `food/recipe/soup.md` and is ingested so
- **THEN** the document has `food` and `recipe`

#### Scenario: Not asked for
- **WHEN** the flag is not given
- **THEN** no topic comes from a folder

### Requirement: Names
A name SHALL be compared without regard to case and to spaces around it. An empty name, or one with a comma, SHALL be refused.

#### Scenario: Case
- **WHEN** `Go` and `go` are given
- **THEN** they are one topic

### Requirement: Listing
`tbuk topic list` SHALL print every topic with its number of documents, and `tbuk topic show` the documents of one.

#### Scenario: No documents
- **WHEN** a topic has lost its last document
- **THEN** it is still listed, with none

#### Scenario: One topic
- **WHEN** `tbuk topic show go` runs
- **THEN** its documents are printed with their title and number of chunks

### Requirement: Changing
`tbuk topic rm`, `rename` and `delete` SHALL never change a document. Deleting a topic SHALL ask first, unless `--yes` is given.

#### Scenario: Removed from one
- **WHEN** `tbuk topic rm notes.md go` runs
- **THEN** the document loses the topic, and the topic stays

#### Scenario: Name taken
- **WHEN** a topic is renamed to one that exists
- **THEN** it fails, and nothing changes

#### Scenario: Deleted
- **WHEN** the user confirms
- **THEN** the topic is gone, and its documents stay
