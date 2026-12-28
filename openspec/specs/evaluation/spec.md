# evaluation Specification

## Purpose

Scores searches and answers against questions with known answers, so that a change is judged by numbers.

## Requirements

### Requirement: Label sets
A set SHALL be a YAML file of cases, each with a question and what should be found or said. A set with a mistake SHALL be refused before anything runs.

#### Scenario: A good set
- **WHEN** the file is well formed
- **THEN** its cases are read

#### Scenario: A typo
- **WHEN** a key does not exist, or a case lacks something
- **THEN** the set is refused

#### Scenario: Label
- **WHEN** a label names a document by the end of its path, and perhaps a text in it
- **THEN** it matches chunks of that document with that text

### Requirement: Two stages
`tbuk eval` SHALL score the search, the answers or both, by `--stage`, with the search as the default, and SHALL write nothing to the knowledge base.

#### Scenario: The search
- **WHEN** it runs with no stage
- **THEN** hit rate, recall, precision, MRR and nDCG are printed

#### Scenario: The answers
- **WHEN** the stage is `generation`
- **THEN** the answers are made as `tbuk ask` makes them, and scored

#### Scenario: Both
- **WHEN** the stage is `both`
- **THEN** each half has its own numbers

#### Scenario: Case with one half
- **WHEN** a case has nothing for a stage
- **THEN** it is left out of that half, and is not a zero

#### Scenario: Unknown stage
- **WHEN** another is named
- **THEN** the command fails

### Requirement: Scores of an answer
An answer SHALL be scored on the texts it must include, on sources that exist, and on how many of its words are in the passages it was given.

#### Scenario: Required texts
- **WHEN** a case says what the answer must include
- **THEN** the share that is there is the score

#### Scenario: Sources
- **WHEN** the template asks for sources
- **THEN** those that are no document count against it, and `--verbose` names them

#### Scenario: Words of the passages
- **WHEN** the answer has words that are in no passage
- **THEN** the score is lower

### Requirement: Judge
`--judge` SHALL have a model compare each answer with the one in the set, beside the other scores. A case that it cannot judge SHALL be unjudged, not zero.

#### Scenario: Judged
- **WHEN** a case has an answer to compare with
- **THEN** it has a score for correctness

#### Scenario: Judge fails
- **WHEN** the model fails or its verdict makes no sense
- **THEN** the case is unjudged, with the reason

#### Scenario: What it was asked
- **WHEN** it runs with `--verbose`
- **THEN** the instructions for the judge are printed

#### Scenario: Without answers
- **WHEN** `--judge` is given for the search alone
- **THEN** the command fails

### Requirement: Runs that measure nothing
A run SHALL be refused when no label names an indexed document, or when no case has what the stage needs. One where some do SHALL run and name the rest.

#### Scenario: Wrong knowledge base
- **WHEN** no label names a document of it
- **THEN** the command fails and names the labels

#### Scenario: Some labels
- **WHEN** some name one
- **THEN** it runs, and the report counts the others

#### Scenario: No answers in the set
- **WHEN** the answers are to be scored, and no case has any
- **THEN** the command fails

### Requirement: Report
The report SHALL have the scores, the time for planning and for searching, and the settings and models they came from, as text or JSON.

#### Scenario: Settings and models
- **WHEN** a run ends
- **THEN** the report names them

#### Scenario: Time
- **WHEN** the question is rewritten by a model
- **THEN** that time is apart from the time of the search

#### Scenario: Rewrite failed
- **WHEN** a rewrite fell back
- **THEN** the report counts it

#### Scenario: One case
- **WHEN** `--case ID` is given
- **THEN** only that case runs

### Requirement: Best possible search
`--gold` SHALL search for the ideal question that a case gives, as a ceiling to compare with.

#### Scenario: Ceiling
- **WHEN** cases have an ideal question
- **THEN** the search is for it, and other cases are left out

### Requirement: Comparing two runs
`--baseline FILE` SHALL print the differences from an earlier report, SHALL refuse one of another set, and SHALL warn when the two are not alike in more than the setting under test.

#### Scenario: Same set
- **WHEN** the earlier report is of the same set
- **THEN** each score has its difference

#### Scenario: Other set
- **WHEN** it is of another
- **THEN** the command fails

#### Scenario: Other model or machine
- **WHEN** the model, the judge or the machine differ
- **THEN** there is a warning

### Requirement: Repeated runs
`--repeat N` SHALL run a set N times, at least two, and print how far the scores spread and which cases moved.

#### Scenario: Three runs
- **WHEN** N is 3
- **THEN** the mean, the extremes and the deviation are printed

#### Scenario: Case that moved
- **WHEN** a case is found in one run and not in another
- **THEN** it is named

#### Scenario: One run
- **WHEN** N is 1
- **THEN** the command fails
