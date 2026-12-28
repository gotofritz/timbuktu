# search-encoding Specification

## Purpose

A second form of each chunk, made for finding it, so that code is found by its names and comments and not by its syntax.

## Requirements

### Requirement: Prose and code
The search form SHALL leave prose as it is. In code it SHALL keep comments, the words of strings and names, and SHALL drop keywords, operators and numbers.

#### Scenario: Only prose
- **WHEN** a chunk has no code
- **THEN** its search form is the same text

#### Scenario: A code block
- **WHEN** a chunk has a fenced block
- **THEN** its comments, strings and names are kept, and its syntax is not

#### Scenario: Both
- **WHEN** a chunk has prose and code
- **THEN** each is treated in its own way

#### Scenario: Cut block
- **WHEN** a chunk ends inside a code block
- **THEN** the rest of it is still code

### Requirement: Names
A name in code SHALL be kept as written and followed by the words it is made of.

#### Scenario: Snake case and camel case
- **WHEN** the code has `main_consumption` or `readMeter`
- **THEN** the search form has the name and its words

#### Scenario: Name in a sentence
- **WHEN** a sentence has a name in backticks
- **THEN** it is treated like a name in code

#### Scenario: One letter
- **WHEN** the code has a variable `i`
- **THEN** it is dropped

### Requirement: Language of a block
The language tag of a block SHALL be kept as a word and SHALL choose which keywords are dropped.

#### Scenario: Tagged block
- **WHEN** a block is tagged `go`
- **THEN** `go` is in the search form, and Go's keywords are not

### Requirement: Both forms stored
A chunk SHALL be stored as written and in its search form. The index and the embedding SHALL use the search form, and what is shown SHALL be the text as written.

#### Scenario: Ingesting code
- **WHEN** a document with code is ingested
- **THEN** both forms are stored, and the embedding is of the search form

#### Scenario: Nothing left
- **WHEN** the search form of a chunk is empty
- **THEN** the text as written is used for it
