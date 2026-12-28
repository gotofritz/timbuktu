# export Specification

## Purpose

Copies a knowledge base into one file, for a backup or for another machine.

## Requirements

### Requirement: The archive
`tbuk export` SHALL write a plain tar with the config, the database, the extracted text, the raw archive and the templates, and leave out what is not there. The paths in the config SHALL be commented out, so that it fits another root.

#### Scenario: A knowledge base
- **WHEN** `tbuk export kb.tar` runs
- **THEN** the archive has all of it

#### Scenario: Something missing
- **WHEN** a part does not exist or is turned off
- **THEN** the archive has the rest

#### Scenario: Config for another machine
- **WHEN** the archive is unpacked under another root
- **THEN** the config points at that root

#### Scenario: Data outside the root
- **WHEN** a folder is outside the root
- **THEN** its entries have no `..` in their names

### Requirement: Where it goes
A folder as target SHALL get a file named with the date and time, and a file SHALL be used as given, with missing folders made. An existing file SHALL be replaced only after a question, or with `--force`.

#### Scenario: Into a folder
- **WHEN** the target is a folder
- **THEN** the file has the date and time in its name

#### Scenario: To a file
- **WHEN** the target does not exist
- **THEN** the archive has that name

#### Scenario: Existing file
- **WHEN** the target exists, and the user says no
- **THEN** it is left as it was

#### Scenario: Replacing it
- **WHEN** the user says yes, or gives `--force`
- **THEN** it is replaced

### Requirement: Never a broken archive
The archive SHALL be read back and checked before it gets its name.

#### Scenario: Complete
- **WHEN** the archive is written
- **THEN** it is accepted, and gets its name

#### Scenario: Cut short
- **WHEN** an archive ends early
- **THEN** the check refuses it
