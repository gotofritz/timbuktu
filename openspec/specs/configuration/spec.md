# configuration Specification

## Purpose

Settings in one YAML file, checked before a command does anything, so that a mistake is named and not met halfway.

## Requirements

### Requirement: Missing file or keys
A setting that is not in the file SHALL have its default, and a missing file SHALL mean every default.

#### Scenario: No file
- **WHEN** there is no `config.yaml`
- **THEN** the defaults are used

#### Scenario: Some keys
- **WHEN** the file has only some settings
- **THEN** the others have their defaults

### Requirement: Relative and absolute paths
A relative data path SHALL be taken from the root, an absolute one SHALL be used as it is, and an empty one SHALL stay empty.

#### Scenario: Archive on another disk
- **WHEN** `ingest.raw_dir` is absolute and the other paths are relative
- **THEN** only the raw archive is outside the root

### Requirement: Rejecting a bad config
Every command SHALL stop, before it does any work, on a key that does not exist, YAML that does not parse, or a value that cannot work.

#### Scenario: Unknown key
- **WHEN** the file has a key that does not exist
- **THEN** the command fails and names it

#### Scenario: Impossible value
- **WHEN** the overlap is not smaller than the chunk size, or a provider does not exist
- **THEN** the command fails before it opens the knowledge base

#### Scenario: Not YAML
- **WHEN** the file does not parse, or is a folder
- **THEN** the command fails

#### Scenario: No room for a prompt
- **WHEN** `llm.context_tokens` does not exceed `llm.max_tokens`
- **THEN** the command fails

#### Scenario: Negative session limits
- **WHEN** `session.history_turns` or `session.max_turns` is negative
- **THEN** the command fails

### Requirement: Usage only for misuse
A command SHALL print its usage when it was called wrongly, and SHALL NOT when it ran and failed. It SHALL report an error once, and exit with a status other than 0.

#### Scenario: Wrong arguments
- **WHEN** a command is called with a wrong argument
- **THEN** the error comes with the usage

#### Scenario: Failure
- **WHEN** a command runs and fails
- **THEN** the error is printed once, and the exit status is not 0

#### Scenario: Success
- **WHEN** a command succeeds
- **THEN** the exit status is 0
