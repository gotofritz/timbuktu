# query-planning Specification

## Purpose

Decides what to search for, since a question as typed is often not a good search.

## Requirements

### Requirement: Three ways
`--rewrite`, or else the template, SHALL choose how the search is made: `off` searches for the question as typed, `window` puts the last questions of the thread before it, and `condense` has the model write one that stands alone. `window` SHALL be the default.

#### Scenario: Follow-up question
- **WHEN** "and maps?" follows a question about slices
- **THEN** the search has both questions

#### Scenario: Off
- **WHEN** the rewrite is `off`
- **THEN** the search is for the question as typed

#### Scenario: Condense
- **WHEN** the rewrite is `condense`
- **THEN** the search is for the model's version

#### Scenario: Flag and template
- **WHEN** both name one
- **THEN** the flag wins

#### Scenario: Unknown way
- **WHEN** another is named
- **THEN** the command fails

#### Scenario: No thread
- **WHEN** a single question is asked with the default
- **THEN** the model is called once, for the answer

### Requirement: Condensing never costs the answer
When the model fails, takes too long, or writes nothing usable, the search SHALL be that of `window`, with a warning.

#### Scenario: Model fails
- **WHEN** the call for the rewrite fails
- **THEN** the question is answered all the same, with a warning

#### Scenario: Too slow
- **WHEN** it does not answer in time
- **THEN** the search goes on without it

#### Scenario: Only thinking
- **WHEN** a reasoning model never reaches the rewrite
- **THEN** the warning says so

### Requirement: More wordings
`--expand N`, or else the template, SHALL have the model write up to N other wordings, search for all of them and combine the results. 0 SHALL turn it off.

#### Scenario: Three wordings
- **WHEN** `--expand 3` is given
- **THEN** the search is for the question and up to three more

#### Scenario: Same wording twice
- **WHEN** the model repeats itself
- **THEN** it is searched for once

#### Scenario: With a rewrite
- **WHEN** the question is also condensed
- **THEN** the wordings are of the condensed question

#### Scenario: Model fails
- **WHEN** the call for the wordings fails
- **THEN** the search goes on without them, with a warning

#### Scenario: Turned off once
- **WHEN** a template expands, and `--expand 0` is given
- **THEN** there are no other wordings

#### Scenario: Negative
- **WHEN** N is negative
- **THEN** the command fails

### Requirement: Combining several searches
Several searches SHALL be combined into one list that has each chunk once, and one search SHALL be left as it is.

#### Scenario: Several
- **WHEN** two searches find the same chunk
- **THEN** it is listed once, and higher

#### Scenario: One
- **WHEN** there is one search
- **THEN** its results and scores are unchanged

### Requirement: What was searched for is kept
A turn of a thread SHALL store every search that it ran.

#### Scenario: Expanded turn
- **WHEN** a turn ran several searches
- **THEN** all are stored
