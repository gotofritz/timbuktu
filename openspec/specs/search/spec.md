# search Specification

## Purpose

Finds chunks by their words, by their meaning, or by both together.

## Requirements

### Requirement: Three modes
`tbuk search` SHALL rank chunks by keyword, by vector, or by both, which is the default, and SHALL return at most `--top` of them, the best first.

#### Scenario: By meaning
- **WHEN** the mode is `vector`
- **THEN** the chunks nearest to the query come first

#### Scenario: By words
- **WHEN** the mode is `keyword`
- **THEN** chunks that share more words with the query come first

#### Scenario: By both
- **WHEN** the mode is `hybrid`
- **THEN** a chunk that both rank high comes first

#### Scenario: Same search again
- **WHEN** a search runs twice on the same data
- **THEN** the order is the same

#### Scenario: Unknown mode
- **WHEN** another mode is given
- **THEN** the command fails

### Requirement: Questions
Words of a query SHALL count one by one, so that a chunk need not have all of them, and common English words SHALL be left out unless there is nothing else.

#### Scenario: A whole question
- **WHEN** the query is a sentence
- **THEN** chunks with some of its words are found

#### Scenario: Only common words
- **WHEN** every word is common
- **THEN** they are searched for

#### Scenario: Special characters
- **WHEN** the query has characters of the query syntax
- **THEN** it is searched as text

### Requirement: Phrases and exclusions
`tbuk search` SHALL read words in double quotes as one phrase, and a word that starts with a dash as one to leave out.

#### Scenario: Phrase
- **WHEN** the query has words in quotes
- **THEN** only chunks with that phrase match it

#### Scenario: Exclusion
- **WHEN** the query has `-draft`
- **THEN** chunks with that word are left out, in hybrid mode too

#### Scenario: Dash inside a word
- **WHEN** the query has `check-ci`
- **THEN** it is not an exclusion

#### Scenario: Only an exclusion
- **WHEN** the query has nothing else
- **THEN** there are no results

### Requirement: Names in code
A search for a name SHALL find that name, and a search for its words SHALL find it too where it is written as code.

#### Scenario: Exact name
- **WHEN** the query is `main_consumption`
- **THEN** chunks with the name come first, before those with the two words

#### Scenario: Loose words
- **WHEN** the query is `main consumption`
- **THEN** a chunk with the name in code is found

#### Scenario: Hyphens
- **WHEN** a text has `long-term`, and the query is `long term`
- **THEN** it is found

### Requirement: Results
A result SHALL show the document, the score and the text as it was written, as text or JSON.

#### Scenario: As JSON
- **WHEN** `--format json` is given
- **THEN** the output is JSON

#### Scenario: Long chunk
- **WHEN** a chunk is long
- **THEN** its preview is cut between characters

#### Scenario: Nothing indexed
- **WHEN** the knowledge base is empty
- **THEN** there are no results, and no error

### Requirement: Minimum score
`--min-score` SHALL drop results below a score, and SHALL warn in hybrid mode, whose scores are on another scale.

#### Scenario: Vector mode
- **WHEN** a minimum is given
- **THEN** weaker results are dropped

#### Scenario: Hybrid mode
- **WHEN** a minimum is given
- **THEN** it applies to the combined score, and there is a warning

### Requirement: Embeddings that do not fit
A search SHALL fail when the stored vectors have another dimension than that of the query.

#### Scenario: Model changed
- **WHEN** the config has a model of another dimension, and nothing was reindexed
- **THEN** the search fails
