# document-management Specification

## Purpose

Shows what the knowledge base holds, and updates or removes a document.

## Requirements

### Requirement: Listing
`tbuk list` SHALL print the documents with their title, number of chunks and date of update, as text or JSON.

#### Scenario: As text
- **WHEN** there are documents
- **THEN** each has a line

#### Scenario: As JSON
- **WHEN** `--format json` is given
- **THEN** the output is JSON

#### Scenario: With a limit
- **WHEN** `--limit N` is given
- **THEN** at most N are printed

#### Scenario: Empty
- **WHEN** there are no documents
- **THEN** it says so

#### Scenario: Unknown format
- **WHEN** another format is given
- **THEN** the command fails

### Requirement: Statistics
`tbuk stats` SHALL print the number of documents and chunks, how many are embedded, and the sizes.

#### Scenario: A knowledge base
- **WHEN** there are documents
- **THEN** the numbers are printed, as text or JSON

#### Scenario: Empty
- **WHEN** there is nothing in it
- **THEN** the numbers are zero

### Requirement: Updating
`tbuk update FILE` SHALL ingest a file again when its content has changed, or with `--force`.

#### Scenario: Changed
- **WHEN** the content has changed
- **THEN** it is ingested again

#### Scenario: Unchanged
- **WHEN** it has not
- **THEN** it is skipped

#### Scenario: Forced
- **WHEN** `--force` is given
- **THEN** it is ingested again anyway

#### Scenario: A folder
- **WHEN** the path is a folder
- **THEN** the command fails and says why

### Requirement: Deleting
`tbuk delete FILE` SHALL remove a document with its chunks, its metadata and its extracted text, after a question that `--yes` skips.

#### Scenario: Confirmed
- **WHEN** the user confirms
- **THEN** the document is gone, and the number of chunks is printed

#### Scenario: Extracted text
- **WHEN** the store has text of it, from any version
- **THEN** that is removed too

#### Scenario: Not there
- **WHEN** no document has the path
- **THEN** the command says so

#### Scenario: Database error
- **WHEN** the database fails
- **THEN** the error is not reported as a missing document
