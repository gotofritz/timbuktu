# terminal-safety Specification

## Purpose

Keeps text from a document or a model from controlling the terminal it is printed in.

## Requirements

### Requirement: No control characters
Text from a document or a model SHALL be printed without control characters other than new line and tab.

#### Scenario: Escape codes in an answer
- **WHEN** an answer has escape codes
- **THEN** they are not printed

#### Scenario: In a thread
- **WHEN** a stored question or name has them
- **THEN** they are not printed

#### Scenario: Accents and emoji
- **WHEN** the text has characters of several bytes
- **THEN** they are printed whole
