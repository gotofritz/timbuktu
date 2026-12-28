## Purpose

Changes a text with a model before it is indexed.

## ADDED Requirements

### Requirement: Applying them
`tbuk ingest --transform` and a clip's `transforms` SHALL send the text through the named templates in order, up to `transform.max_chain`, and SHALL index the result.

#### Scenario: One
- **WHEN** a file is ingested with `--transform translate --transform-var lang=German`
- **THEN** the German text is indexed, and the metadata names the transform

#### Scenario: Several
- **WHEN** two are named
- **THEN** the second gets what the first wrote

#### Scenario: Too many
- **WHEN** more are named than the limit
- **THEN** it fails before the model is asked

#### Scenario: Unknown
- **WHEN** no such transform is there
- **THEN** it fails and names those that are

#### Scenario: Model fails
- **WHEN** the model does not answer
- **THEN** nothing is indexed

### Requirement: Too long
A text that does not fit the model SHALL be refused, never cut.

#### Scenario: Long text
- **WHEN** the text is over the model's limit
- **THEN** it fails and says so

### Requirement: Both texts kept
The archive SHALL have the original and the result. `tbuk reindex` SHALL use the result, and SHALL NOT ask the model.

#### Scenario: Reindexed
- **WHEN** a transformed document is reindexed
- **THEN** the same text is embedded again, with no request to the language model

### Requirement: Templates
`tbuk init` SHALL write `translate`, `summarise` and `strip-code` under `transforms/`, apart from the templates of `ask`. The user SHALL be able to add more.

#### Scenario: Own
- **WHEN** the user adds a folder with a template
- **THEN** it can be named like the others
