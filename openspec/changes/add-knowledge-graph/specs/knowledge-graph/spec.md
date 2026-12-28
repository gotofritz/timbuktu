## Purpose

Records what the documents name and how those things are related.

## ADDED Requirements

### Requirement: The vocabulary
The kinds, relations and names SHALL come from `ontology.yaml` in the root, which only the user edits. `tbuk graph init` SHALL write a commented example, and SHALL NOT replace a file.

#### Scenario: No file
- **WHEN** the root has no `ontology.yaml`
- **THEN** every command works, with topics only

#### Scenario: A bad file
- **WHEN** a relation names a kind that is not in it
- **THEN** loading fails and names both

#### Scenario: File there
- **WHEN** `tbuk graph init` runs again
- **THEN** it fails, and the file is unchanged

### Requirement: Finding names
`tbuk graph build` SHALL record where each name or alias appears in the chunks, on whole words and without regard to case, and SHALL ask no model.

#### Scenario: Alias
- **WHEN** a chunk has an alias
- **THEN** it counts for the name

#### Scenario: Part of a word
- **WHEN** the name is `Go`, and a chunk has `Google`
- **THEN** it does not count

#### Scenario: Longest
- **WHEN** two aliases overlap
- **THEN** the longest counts

#### Scenario: Built before
- **WHEN** it runs again
- **THEN** chunks already done are skipped, unless `--force` is given

### Requirement: Finding relations
`tbuk graph build --llm` SHALL keep a relation only when the file has it and allows its two kinds, and both names are known. It SHALL say how many it dropped.

#### Scenario: Not allowed
- **WHEN** the model gives a relation the file does not have
- **THEN** it is dropped and counted

#### Scenario: Unreadable answer
- **WHEN** the model's answer is not the format asked for
- **THEN** that chunk gives no relation, and the build goes on

### Requirement: Evidence
Every relation SHALL have the chunks that state it, and SHALL go with the last of them.

#### Scenario: Document deleted
- **WHEN** the only document that states a relation is deleted
- **THEN** the relation is gone after the next build

### Requirement: Browsing
`tbuk entity list` SHALL print the names by kind with their counts, and `tbuk entity show` one with its aliases, relations and passages, up to `--hops` relations away.

#### Scenario: One entity
- **WHEN** `tbuk entity show "Dogger Bank"` runs
- **THEN** its relations are printed with the passages behind them

#### Scenario: A circle
- **WHEN** two things are related to each other
- **THEN** each is shown once

### Requirement: Same thing, two names
`tbuk entity alias` SHALL add a name to an entity, and `tbuk entity merge` SHALL make two into one, after asking.

#### Scenario: Merged
- **WHEN** two entities are merged
- **THEN** the one kept has the passages, relations and topics of both

### Requirement: Suggestions and drift
`tbuk graph suggest` SHALL print frequent names that the vocabulary lacks and write nothing. `tbuk graph stats` and `tbuk doctor` SHALL report rows whose kind or relation has left the file.

#### Scenario: Suggest
- **WHEN** a name is in many chunks and not in the file
- **THEN** it is printed, ready to paste

#### Scenario: Kind removed
- **WHEN** the user deletes a kind that has entities
- **THEN** the report counts them, and they can still be read
