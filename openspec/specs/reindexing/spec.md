# reindexing Specification

## Purpose

Makes the chunks and embeddings again for every document, after a change of model or of chunk size.

## Requirements

### Requirement: Every document
`tbuk reindex` SHALL split and embed every document again under the present config, whether or not its content changed, and accept a new dimension.

#### Scenario: New model
- **WHEN** the config names another embedding model
- **THEN** every document has new vectors

#### Scenario: Empty knowledge base
- **WHEN** there are no documents
- **THEN** the command says so and succeeds

#### Scenario: Arguments
- **WHEN** a path is given
- **THEN** the command fails, because it takes none

### Requirement: Where the text comes from
Reindexing SHALL use the extracted text, or else the archived copy, or else the file at its path, or else text extracted by an older version.

#### Scenario: Originals gone
- **WHEN** the files are no longer at their paths
- **THEN** the text comes from the store or the archive

#### Scenario: No archived copy
- **WHEN** there is no copy, but the file is at its path
- **THEN** the file is used

#### Scenario: Older extractor
- **WHEN** the stored text is from an older version
- **THEN** it is extracted again, or used when nothing else can be read

#### Scenario: Another archive
- **WHEN** `--source-dir DIR` is given
- **THEN** copies are read from there

#### Scenario: Copy not recorded
- **WHEN** a document has a copy that its row does not name
- **THEN** the row is given its path

### Requirement: Nothing to read
A document with no text anywhere SHALL be left as it is and reported with the places that were tried.

#### Scenario: Everything gone
- **WHEN** neither text nor file is found
- **THEN** the document is skipped, with the paths

### Requirement: Failures
A document that fails SHALL keep its old chunks, and the others SHALL still be done. The command SHALL then fail.

#### Scenario: One fails
- **WHEN** the server fails for one document
- **THEN** it keeps its chunks, and the rest are done

#### Scenario: Interrupted
- **WHEN** the user presses Ctrl-C
- **THEN** it stops

### Requirement: Output
It SHALL print skipped and failed documents and a summary, and every document with `--verbose` or `--dry-run`. A dry run SHALL change nothing.

#### Scenario: Dry run
- **WHEN** `--dry-run` is given
- **THEN** every document is listed with its source, and nothing changes

#### Scenario: Default
- **WHEN** it runs with no flag
- **THEN** only problems and the summary are printed

#### Scenario: Verbose
- **WHEN** `--verbose` is given
- **THEN** every document has a line
