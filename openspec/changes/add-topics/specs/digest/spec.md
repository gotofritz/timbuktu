## Purpose

Writes an overview of all that the knowledge base holds on a topic.

## ADDED Requirements

### Requirement: Everything under a topic
`tbuk digest --topic` SHALL write an overview from every chunk of the topic's documents, not from the best matches, and SHALL list the documents.

#### Scenario: Small topic
- **WHEN** the chunks fit the model's limit
- **THEN** one request is made

#### Scenario: Large topic
- **WHEN** they do not fit
- **THEN** parts are summarised first, and the overview is written from the summaries

#### Scenario: Too large
- **WHEN** even the summaries do not fit
- **THEN** it fails with the numbers, and suggests fewer documents

#### Scenario: No topic given
- **WHEN** it runs without `--topic`
- **THEN** it fails and names the flag

### Requirement: Template
The overview SHALL come from the template `digest`, which `tbuk init` writes, or from the one `--template` names.

#### Scenario: Own template
- **WHEN** `--template brief` is given
- **THEN** that one is used
