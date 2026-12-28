# chat Specification

## Purpose

A conversation in the terminal, one question a line, with everything that a single question has.

## Requirements

### Requirement: A conversation
`tbuk chat` SHALL answer each line as `tbuk ask` would in a thread, until `/exit` or the end of the input.

#### Scenario: Second question
- **WHEN** a question follows another
- **THEN** the first and its answer are sent with it

#### Scenario: Leaving
- **WHEN** the user types `/exit`, or the input ends
- **THEN** the chat ends

#### Scenario: Empty line
- **WHEN** a line is empty
- **THEN** nothing is asked

#### Scenario: An error
- **WHEN** an answer fails
- **THEN** the error is printed, and the chat goes on

### Requirement: Saved only with a name
A chat SHALL store nothing unless `--session` names a thread, and SHALL say which it is when it starts.

#### Scenario: No name
- **WHEN** `tbuk chat` runs without `--session`
- **THEN** no thread is stored

#### Scenario: With a name
- **WHEN** `--session NAME` is given
- **THEN** each turn is stored in it

### Requirement: Commands
A chat SHALL have `/sources`, `/new [name]`, `/forget`, `/help` and `/exit`, and SHALL say so when another is typed.

#### Scenario: Sources
- **WHEN** `/sources` is typed after an answer
- **THEN** the sources of the last answer are printed

#### Scenario: New chat
- **WHEN** `/new` is typed
- **THEN** an empty conversation starts, and with a name it is stored

#### Scenario: Forget
- **WHEN** `/forget` is typed
- **THEN** what was said so far is not sent again

#### Scenario: Help
- **WHEN** `/help` is typed
- **THEN** the commands are listed

#### Scenario: Unknown
- **WHEN** another command is typed
- **THEN** it says so, and nothing is asked
