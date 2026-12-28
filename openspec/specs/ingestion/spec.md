# ingestion Specification

## Purpose

Puts files into the knowledge base, once each, without ever leaving a document half indexed.

## Requirements

### Requirement: Ingesting a file
`tbuk ingest FILE` SHALL extract, split and embed a file and store it under its absolute path.

#### Scenario: New file
- **WHEN** a file is not in the knowledge base
- **THEN** it is stored with its chunks

#### Scenario: Relative path
- **WHEN** the path is given relative to the folder
- **THEN** the document has the absolute one

#### Scenario: No such file
- **WHEN** the path does not exist
- **THEN** the command fails

#### Scenario: Text already extracted
- **WHEN** the store has the text of this file
- **THEN** it is used

### Requirement: Unchanged and changed files
A file whose content has not changed SHALL be skipped, unless `--force` is given. A changed one SHALL replace its chunks.

#### Scenario: Unchanged
- **WHEN** a file is ingested again as it was
- **THEN** it is skipped

#### Scenario: Changed
- **WHEN** its content has changed
- **THEN** its chunks are replaced

#### Scenario: Forced
- **WHEN** it is ingested again with `--force`
- **THEN** its chunks are replaced although nothing changed

### Requirement: All or nothing
When ingesting a file fails, the knowledge base SHALL keep what it had of that file.

#### Scenario: Embedding fails
- **WHEN** the server fails while a changed file is ingested
- **THEN** the old chunks stay

#### Scenario: Storing fails
- **WHEN** the new chunks cannot be stored
- **THEN** the document still counts as changed, so the next run tries again

#### Scenario: Wrong number of vectors
- **WHEN** the server returns fewer vectors than texts
- **THEN** the file fails with an error

#### Scenario: Database error
- **WHEN** looking the document up fails
- **THEN** the file fails, and is not taken for new

### Requirement: Other embedding dimension
Ingesting SHALL refuse vectors of another dimension than those stored, unless they replace every one of them.

#### Scenario: Model changed
- **WHEN** the config names a model with another dimension
- **THEN** ingesting a second file fails

#### Scenario: Only document
- **WHEN** the knowledge base has one document, and it is ingested again
- **THEN** the new dimension is accepted

### Requirement: Folders
`tbuk ingest DIR` SHALL ingest every supported file below a folder and go on after a file that fails. It SHALL print the files that failed and a summary, and every file with `--verbose`.

#### Scenario: A folder
- **WHEN** a folder has supported and other files
- **THEN** the supported ones are ingested

#### Scenario: One bad file
- **WHEN** one file fails
- **THEN** the others are ingested, and the failure is printed

#### Scenario: Verbose
- **WHEN** it runs with `--verbose`
- **THEN** every file has a line

#### Scenario: Interrupted
- **WHEN** the user presses Ctrl-C
- **THEN** it stops and says what it has done

### Requirement: Raw archive
Ingesting SHALL keep a copy of the source under `ingest.raw_dir`, named by its SHA-256, and record where it is. It SHALL NOT with `--no-raw`, or when that setting is empty.

#### Scenario: Copy kept
- **WHEN** a file is ingested
- **THEN** an exact copy is in the archive, and the document has its path

#### Scenario: No copy wanted
- **WHEN** it runs with `--no-raw`, or the archive is turned off
- **THEN** there is no copy

#### Scenario: Copy already there
- **WHEN** the same content is ingested again
- **THEN** the copy is left alone

### Requirement: Parallel embedding
The batches of a file SHALL be embedded in parallel, up to `ingest.embed_concurrency`, and its chunks SHALL be stored in their order.

#### Scenario: Large file
- **WHEN** a file has several batches
- **THEN** they are embedded at once, and the chunks are in order
