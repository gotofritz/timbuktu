# ask Specification

## Purpose

Answers a question from the documents, with the passages that the answer rests on.

## Requirements

### Requirement: Answer from the documents
`tbuk ask` SHALL retrieve the best chunks, put them in a template with the question, and print the model's answer as it arrives.

#### Scenario: A question
- **WHEN** the knowledge base has something on it
- **THEN** the answer is printed as the model writes it

#### Scenario: Not as it arrives
- **WHEN** `--no-stream` is given
- **THEN** the answer is printed when it is complete

#### Scenario: No question
- **WHEN** the question is missing
- **THEN** the command fails

#### Scenario: One newline
- **WHEN** an answer is printed
- **THEN** the output ends with exactly one

### Requirement: Sources
The answer SHALL be followed by the passages that the model was given, as `path §index`.

#### Scenario: With sources
- **WHEN** chunks were found
- **THEN** they are listed after the answer

### Requirement: Nothing found
When no chunk is found, the command SHALL warn and still ask the model, or stop with `--require-context`.

#### Scenario: Warning
- **WHEN** nothing is found
- **THEN** there is a warning, and the model answers

#### Scenario: Context required
- **WHEN** nothing is found, and `--require-context` is given
- **THEN** the model is not asked

### Requirement: Failures and empty answers
An error of the search or of the model SHALL end the command with that error. An answer with no text SHALL be a warning that says why, when that is known.

#### Scenario: Search fails
- **WHEN** the search returns an error
- **THEN** the command fails with it

#### Scenario: Model fails
- **WHEN** the model fails, before or during the answer
- **THEN** the command fails with it

#### Scenario: Only thinking
- **WHEN** a reasoning model used its tokens before it answered
- **THEN** the warning says so

#### Scenario: Empty
- **WHEN** the model returns nothing
- **THEN** the warning does not mention thinking
