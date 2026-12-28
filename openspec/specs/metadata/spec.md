# metadata Specification

## Purpose

Facts about a document as keys and values, some written by tbuk and some by the user, to find it by.

## Requirements

### Requirement: Automatic metadata
Ingesting SHALL write `filename`, `extension`, `mime` and `dir`, refresh them each time, and leave the user's keys alone.

#### Scenario: First time
- **WHEN** a file is ingested
- **THEN** it has the four keys

#### Scenario: Again
- **WHEN** a document with a key of the user's is ingested again
- **THEN** the four keys are refreshed, and the user's stays

### Requirement: Setting
`tbuk meta set FILE key=value…` SHALL write every pair, or none when one is wrong.

#### Scenario: Several pairs
- **WHEN** two pairs are given
- **THEN** both are stored

#### Scenario: One wrong pair
- **WHEN** one of them has no `=`
- **THEN** nothing is stored

#### Scenario: Same key twice
- **WHEN** a key is given twice
- **THEN** the command fails

#### Scenario: Unknown document
- **WHEN** no document has the path
- **THEN** the command says so

### Requirement: Listing metadata
`tbuk meta list FILE` SHALL print the keys and values of a document.

#### Scenario: With metadata
- **WHEN** a document has some
- **THEN** each has a line

#### Scenario: Without
- **WHEN** it has none
- **THEN** the command says so

### Requirement: Finding documents
`tbuk find key=value…` SHALL list the documents that have every pair.

#### Scenario: One pair
- **WHEN** one pair is given
- **THEN** the documents that have it are listed

#### Scenario: Several pairs
- **WHEN** more are given
- **THEN** only documents with all of them are listed

#### Scenario: No pair
- **WHEN** none is given
- **THEN** the command fails
