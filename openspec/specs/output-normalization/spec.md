# output-normalization Specification

## Purpose

Gives an answer the shape that its template declares, when the model does not keep to it.

## Requirements

### Requirement: Only when declared
A template SHALL be able to declare filters and a shape of records. An answer from a template that declares neither SHALL be printed untouched.

#### Scenario: Declared
- **WHEN** a template declares them
- **THEN** the answer is repaired before it is printed

#### Scenario: Not declared
- **WHEN** it does not
- **THEN** the answer is printed as the model wrote it

#### Scenario: Unknown filter
- **WHEN** a manifest names a filter that does not exist
- **THEN** the template is refused when it is loaded

### Requirement: Records
With a separator and fields declared, every record SHALL have its lines in that order and be followed by the separator where another comes, and chatter before the first SHALL be dropped.

#### Scenario: Drifted output
- **WHEN** the model writes lists or other separators
- **THEN** the records come out in the declared shape

#### Scenario: No note
- **WHEN** the template has a note line, and the model left it out
- **THEN** the line is there, and empty

#### Scenario: Already right
- **WHEN** the answer has the shape
- **THEN** nothing changes

#### Scenario: Chatter
- **WHEN** the model starts with a pleasantry
- **THEN** it is dropped

### Requirement: Clean output for records
With records, standard output SHALL hold only the records, and the sources SHALL go to standard error.

#### Scenario: Piped to a file
- **WHEN** a template with records is used
- **THEN** the file has the records only

#### Scenario: No records
- **WHEN** the answer has none
- **THEN** nothing is printed, not even an empty line

#### Scenario: Only filters
- **WHEN** the template declares filters and no records
- **THEN** the sources follow the answer as usual
