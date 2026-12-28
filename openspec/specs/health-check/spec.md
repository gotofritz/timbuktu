# health-check Specification

## Purpose

`tbuk doctor` says what works, what does not and what to do about it, above all for the faults that otherwise show only as bad answers.

## Requirements

### Requirement: Config and database
`tbuk doctor` SHALL say whether the config is valid and the database opens, and SHALL count documents, chunks and threads.

#### Scenario: Healthy
- **WHEN** the config and the database are good
- **THEN** both are marked so, with the counts

#### Scenario: Bad config
- **WHEN** the config is missing or does not parse
- **THEN** doctor says which

#### Scenario: Bad database
- **WHEN** the database cannot be opened
- **THEN** doctor says so

### Requirement: Servers
Doctor SHALL ask a local server whether it is up, at the address that the other commands use, and SHALL NOT probe a hosted provider.

#### Scenario: Server down
- **WHEN** the server does not answer, or answers with an error
- **THEN** doctor says so

#### Scenario: Server up
- **WHEN** the server answers
- **THEN** it is marked healthy

#### Scenario: No address in the config
- **WHEN** `base_url` is empty
- **THEN** doctor probes the provider's default address and prints it

#### Scenario: One server for both
- **WHEN** the model and the embeddings have the same address
- **THEN** the embedding line has the status of the other

#### Scenario: Two servers
- **WHEN** the addresses differ
- **THEN** each has a line with its own status

#### Scenario: Hosted provider
- **WHEN** the provider is `claude` or `openai`
- **THEN** doctor says that it did not probe it

#### Scenario: Which model answers
- **WHEN** the server lists its models
- **THEN** doctor names the one that is loaded, or else the one in the config

### Requirement: Index
Doctor SHALL check the full-text index whatever the state of the embedding server, and SHALL name the script that repairs a knowledge base made by an older build.

#### Scenario: Embedding server down
- **WHEN** the server does not answer
- **THEN** the index is checked all the same

#### Scenario: No search text
- **WHEN** the database has no `search_text` column
- **THEN** doctor names the script to run

#### Scenario: Old tokenizer
- **WHEN** the index splits or joins words in an older way
- **THEN** doctor names the script to run

#### Scenario: No thread tables
- **WHEN** the database predates conversation threads
- **THEN** doctor names the script to run

### Requirement: Stored embeddings and chunks
Doctor SHALL compare the stored embeddings and the longest chunks with the config, and SHALL name `tbuk reindex` when they do not fit it.

#### Scenario: Other dimension
- **WHEN** the stored vectors have another dimension than the config
- **THEN** doctor reports the mismatch

#### Scenario: Same dimension
- **WHEN** they have the same, or nothing is stored
- **THEN** doctor reports no problem

#### Scenario: Chunks too long
- **WHEN** chunks hold more tokens than `chunking.size`
- **THEN** doctor counts them and names `tbuk reindex`

#### Scenario: Chunks that fit
- **WHEN** every chunk is within the size, or there are none
- **THEN** doctor reports no problem

### Requirement: Prompts
Doctor SHALL list the templates and SHALL say which leave no room for a prompt, which rewrite the question with a model and which ask for extra wordings.

#### Scenario: Installed templates
- **WHEN** there are templates
- **THEN** doctor lists them

#### Scenario: Context budget
- **WHEN** a context window is set
- **THEN** doctor prints it with the room for the reply

#### Scenario: Guard off
- **WHEN** no context window is set
- **THEN** doctor says that the guard is off

#### Scenario: No room for a prompt
- **WHEN** a template's reply takes its whole window
- **THEN** doctor names the template

#### Scenario: Extra model calls
- **WHEN** a template condenses or expands
- **THEN** doctor names it, and how many wordings it asks for

#### Scenario: No extra calls
- **WHEN** no template condenses or expands
- **THEN** doctor says so

### Requirement: Home folder
Doctor SHALL print the platform and the home folder, and SHALL flag that there is none.

#### Scenario: Home folder found
- **WHEN** the system knows the home folder
- **THEN** doctor prints it

#### Scenario: No home folder
- **WHEN** the system does not know it
- **THEN** doctor says that the data would follow the working folder

### Requirement: Label sets
Doctor SHALL check the evaluation sets: that they parse, and that their labels name documents of this knowledge base.

#### Scenario: A label names nothing
- **WHEN** a label names a document that is not indexed
- **THEN** doctor reports it

#### Scenario: Sets of the knowledge base
- **WHEN** there are label sets
- **THEN** each is parsed and reported
