# text-extraction Specification

## Purpose

Turns a file into plain text that keeps the terms people search for.

## Requirements

### Requirement: Supported files
The type of a file SHALL come from its extension: Markdown, plain text, PDF or HTML. Any other SHALL be refused.

#### Scenario: Known type
- **WHEN** a file ends in `.md`, `.txt`, `.pdf`, `.html` or `.htm`
- **THEN** its text is extracted

#### Scenario: Unknown type
- **WHEN** a file has another extension
- **THEN** extraction fails and names the type

#### Scenario: Missing file
- **WHEN** the file does not exist
- **THEN** extraction fails

### Requirement: Markdown
Extraction SHALL drop the frontmatter and the markers of headings and emphasis, and SHALL keep everything inside backticks and fences as written, markers included.

#### Scenario: Frontmatter
- **WHEN** a note starts with frontmatter
- **THEN** it is not in the text

#### Scenario: Emphasis
- **WHEN** words are in bold or italics
- **THEN** only the words are left

#### Scenario: Code
- **WHEN** a note has a fenced block
- **THEN** the block and its fences are kept as written

#### Scenario: Names with punctuation
- **WHEN** the text has `main_consumption` or `__init__`
- **THEN** the name is kept whole

### Requirement: HTML
Extraction SHALL drop the tags and decode the entities.

#### Scenario: A page
- **WHEN** a page has tags and entities
- **THEN** the text has neither

### Requirement: Bad files
A file that is too large, or that makes a parser crash, SHALL be an error for that file and SHALL NOT end the program.

#### Scenario: Too large
- **WHEN** a file is over the size limit
- **THEN** it is refused

#### Scenario: Broken PDF
- **WHEN** a parser panics
- **THEN** the file has an error, and the program goes on

### Requirement: Extracted text on disk
Extracted text SHALL be saved under a name made of the SHA-256 of the source and the version of the extractor, so that text from an older version is not taken for current.

#### Scenario: Saving
- **WHEN** a file is extracted to the store
- **THEN** the name has its SHA-256 and the version

#### Scenario: No folder yet
- **WHEN** the store does not exist
- **THEN** it is made

#### Scenario: Older text
- **WHEN** the store has text from an older version
- **THEN** it can still be found by its older names

### Requirement: Preview
`tbuk preprocess` SHALL save the extracted text, and with `--dry-run` SHALL print it and save nothing.

#### Scenario: Save
- **WHEN** `tbuk preprocess notes.md` runs
- **THEN** the text is in the store

#### Scenario: Dry run
- **WHEN** it runs with `--dry-run`
- **THEN** the text is printed, and nothing is saved
