## Purpose

Adds passages to a search because of what they are about, not how they read.

## ADDED Requirements

### Requirement: Related passages
`search` and `ask` with `--expand-entities` SHALL add the passages that state relations of the things in the question, below the results found without it, up to a limit.

#### Scenario: Off
- **WHEN** the flag is not given, and the config does not turn it on
- **THEN** the results are the same as without a graph

#### Scenario: On
- **WHEN** a question names an entity with a relation
- **THEN** the passage that states it is added, with its source

#### Scenario: Limit
- **WHEN** more passages are related than the limit
- **THEN** only that many are added

#### Scenario: With a filter
- **WHEN** a topic or metadata filter is given
- **THEN** the added passages fit it too
