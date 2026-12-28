## Purpose

Reads the notes of a local Joplin into the knowledge base.

## ADDED Requirements

### Requirement: Ingesting notes
`tbuk ingest --source joplin` SHALL ingest every note of the local Joplin, each as a document at `joplin://<id>`.

#### Scenario: Every note
- **WHEN** Joplin answers with several pages of notes
- **THEN** all of them are ingested

#### Scenario: One bad note
- **WHEN** one note fails
- **THEN** the others are ingested, and the failure is printed

#### Scenario: Unchanged note
- **WHEN** a note is ingested again as it was
- **THEN** it is skipped

#### Scenario: Changed note
- **WHEN** its body has changed
- **THEN** its chunks are replaced

### Requirement: What is kept of a note
A note SHALL keep its title, and its notebook, its tags and the time of its last change as metadata. Metadata the user set SHALL stay.

#### Scenario: Metadata
- **WHEN** a note in the notebook "Cooking" with two tags is ingested
- **THEN** the document has the notebook and both tags

#### Scenario: The user's own
- **WHEN** the user set a key on a note, and it is ingested again
- **THEN** the key is still there

### Requirement: Reaching Joplin
The address SHALL come from `sources.joplin.base_url`, and the token from the environment variable `sources.joplin.token_env` names. The token SHALL NOT be written to a file or printed.

#### Scenario: No token
- **WHEN** the variable is not set
- **THEN** the command fails before any request, and names the variable

#### Scenario: Wrong token
- **WHEN** Joplin refuses the token
- **THEN** the command fails at once with Joplin's message

#### Scenario: Joplin busy
- **WHEN** an answer is a passing server error
- **THEN** the request is tried again

#### Scenario: Interrupted
- **WHEN** the user presses Ctrl-C
- **THEN** it stops and says what it has done
