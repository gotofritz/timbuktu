# import Specification

## Purpose

Takes the documents and templates of an archive into this knowledge base, on this machine's terms.

## Requirements

### Requirement: What is taken
`tbuk import` SHALL take the sources, the user's metadata and the templates of an archive, embed the documents with the local config, and never use the archive's config or embeddings. `import data` and `import templates` SHALL take one half.

#### Scenario: Whole archive
- **WHEN** `tbuk import kb.tar` runs
- **THEN** its documents are embedded here, under the paths they had

#### Scenario: Metadata
- **WHEN** a document has metadata of the user's
- **THEN** it has it here too

#### Scenario: Its config
- **WHEN** the archive has a config
- **THEN** the local one does not change

#### Scenario: Only documents
- **WHEN** `tbuk import data` runs
- **THEN** the templates are left alone

#### Scenario: Only templates
- **WHEN** `tbuk import templates` runs
- **THEN** no embedding server is needed

#### Scenario: No source in the archive
- **WHEN** a document was ingested without a raw copy
- **THEN** it is reported and left out

### Requirement: Documents that are already here
`--on-conflict` SHALL say what happens to a document or template that exists: `skip`, which is the default, `overwrite` or `ask`.

#### Scenario: Skip
- **WHEN** it exists, and the flag is not given
- **THEN** it is left alone

#### Scenario: Overwrite
- **WHEN** the flag is `overwrite`
- **THEN** it is replaced as a whole

#### Scenario: Ask
- **WHEN** the flag is `ask`
- **THEN** there is a question for each

#### Scenario: Unknown value
- **WHEN** another value is given
- **THEN** the command fails

### Requirement: A failed embedding
A document that cannot be embedded SHALL leave no trace, or the local one as it was.

#### Scenario: New document
- **WHEN** its embedding fails
- **THEN** it is not in the knowledge base

#### Scenario: Existing document
- **WHEN** it was to be overwritten
- **THEN** the local one is as it was

### Requirement: Into an empty root
Importing where there is no config SHALL set the knowledge base up and ask about the embedding settings before it uses them. `--yes` SHALL skip the question.

#### Scenario: Confirmed
- **WHEN** the user says yes
- **THEN** the knowledge base is made and filled

#### Scenario: Declined
- **WHEN** the user says no
- **THEN** nothing is embedded, and the new config is there to edit

#### Scenario: Without the question
- **WHEN** `--yes` is given
- **THEN** it is not asked

#### Scenario: Existing config
- **WHEN** there is a config
- **THEN** there is no question

#### Scenario: No raw archive
- **WHEN** `ingest.raw_dir` is empty
- **THEN** the command fails

### Requirement: Bad archives
An archive that is not whole or not a tar SHALL be refused, with what is wrong, before anything is written from it. An entry SHALL NOT be written outside its folder.

#### Scenario: Cut short
- **WHEN** the archive ends early
- **THEN** it is refused as incomplete

#### Scenario: Compressed
- **WHEN** it is a gzip or zip file
- **THEN** the error names the format

#### Scenario: Path outside
- **WHEN** an entry has `..` or an absolute path
- **THEN** it is refused

#### Scenario: No such file
- **WHEN** the archive does not exist
- **THEN** the command fails

### Requirement: Output of an import
It SHALL print what was skipped or failed and a summary, and every document with `--verbose`. A dry run SHALL write nothing.

#### Scenario: Dry run
- **WHEN** `--dry-run` is given
- **THEN** it says what would happen, and nothing is written

#### Scenario: Default
- **WHEN** it runs with no flag
- **THEN** documents that went well are not listed

#### Scenario: Verbose
- **WHEN** `--verbose` is given
- **THEN** every document has a line
