# conversation-threads Specification

## Purpose

Keeps a conversation under a name, so that a question can build on the ones before it.

## Requirements

### Requirement: Asking in a thread
`tbuk ask --session NAME` SHALL continue the thread with that name, or start it, and `--continue` SHALL take the one used last. Without either, the question SHALL stand alone.

#### Scenario: New name
- **WHEN** no thread has the name
- **THEN** it is made, and the question is its first turn

#### Scenario: Continue
- **WHEN** `--continue` is given
- **THEN** the thread used last goes on

#### Scenario: Nothing to continue
- **WHEN** there are no threads
- **THEN** the command fails

#### Scenario: Both
- **WHEN** `--session` and `--continue` are given
- **THEN** the command fails

#### Scenario: Neither
- **WHEN** neither is given
- **THEN** nothing is remembered

#### Scenario: Same name in capitals
- **WHEN** the name is typed in other letters or with blanks around it
- **THEN** it is the same thread

### Requirement: What the model sees
The model SHALL get the last `session.history_turns` questions and answers as messages, and not the passages that they were answered from.

#### Scenario: Second question
- **WHEN** a thread has a turn
- **THEN** the question and its answer come before the new one

#### Scenario: Long thread
- **WHEN** it has more turns than the setting
- **THEN** only the last are sent

### Requirement: What is stored
A turn SHALL be stored when its answer is complete, with the question, what was searched for, the answer as the user saw it and its sources. At most `session.max_turns` SHALL be kept.

#### Scenario: Complete answer
- **WHEN** the model finishes
- **THEN** the turn is stored

#### Scenario: Failed or empty answer
- **WHEN** the model fails, or returns nothing
- **THEN** nothing is stored

#### Scenario: Many turns
- **WHEN** a thread is over the limit
- **THEN** its oldest turns are removed

#### Scenario: Document deleted
- **WHEN** a document that a turn names is deleted
- **THEN** the turn stays

### Requirement: Managing threads
`tbuk session` SHALL list the threads, the last used first, show one, rename one and delete one. It SHALL NOT make one.

#### Scenario: List
- **WHEN** there are threads
- **THEN** each has a line, or it says that there are none

#### Scenario: Show
- **WHEN** `tbuk session show NAME` runs
- **THEN** the questions, answers and sources are printed

#### Scenario: What was searched for
- **WHEN** it runs with `--verbose`
- **THEN** what each turn searched for is printed too

#### Scenario: Unknown name
- **WHEN** no thread has the name
- **THEN** the command fails and names those there are

#### Scenario: Rename
- **WHEN** a thread gets a free name
- **THEN** its turns stay with it

#### Scenario: Name taken
- **WHEN** another thread has the new name
- **THEN** the command fails, and nothing is merged

#### Scenario: Delete
- **WHEN** the user confirms, or `--yes` is given
- **THEN** the thread and its turns are gone

#### Scenario: Not confirmed
- **WHEN** the user says no
- **THEN** the thread stays

### Requirement: Older knowledge bases
A command that needs threads SHALL name the script to run when the knowledge base has no tables for them.

#### Scenario: No tables
- **WHEN** the knowledge base predates threads
- **THEN** the error names the script
