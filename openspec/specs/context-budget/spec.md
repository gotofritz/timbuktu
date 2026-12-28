# context-budget Specification

## Purpose

Keeps a prompt within what the model can read, and says what was left out.

## Requirements

### Requirement: The budget
When a context window is set, the whole prompt SHALL fit in the window less the room for the reply. A window in the template SHALL win over that in the config, and with no window there SHALL be no limit.

#### Scenario: It fits
- **WHEN** the prompt is within the budget
- **THEN** nothing is changed

#### Scenario: No window
- **WHEN** none is set
- **THEN** the prompt is sent as it is

#### Scenario: Window in the template
- **WHEN** the template has one
- **THEN** it is the one that counts

#### Scenario: Room for the reply
- **WHEN** the template sets the length of the answer
- **THEN** that is taken off the window

### Requirement: What goes first
A prompt over the budget SHALL lose the oldest turns of the thread, then the filler in the passages, then the lowest-ranked passages, then the last turn, with a warning each time.

#### Scenario: Long thread
- **WHEN** the thread does not fit
- **THEN** its oldest turns are left out before any passage

#### Scenario: Passages with filler
- **WHEN** the passages are a little too long
- **THEN** they are shortened, and none is dropped

#### Scenario: Still too long
- **WHEN** shortening is not enough
- **THEN** the lowest-ranked passages are dropped, and are not among the sources

#### Scenario: Last turn
- **WHEN** dropping passages is not enough
- **THEN** the last turn goes too

#### Scenario: Code in a passage
- **WHEN** a passage with code is shortened
- **THEN** the code stays exactly as it is

### Requirement: When nothing fits
The command SHALL fail and name the settings when the question alone is over the budget, and SHALL warn, or stop with `--require-context`, when no passage is left.

#### Scenario: Question too long
- **WHEN** not even the question fits
- **THEN** the model is not asked, and the error names the settings

#### Scenario: No passage left
- **WHEN** every passage was dropped
- **THEN** there is a warning

#### Scenario: Context required
- **WHEN** every passage was dropped, and `--require-context` is given
- **THEN** the model is not asked
