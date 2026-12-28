# chunking Specification

## Purpose

Splits a text into pieces that the embedding server accepts and that hold whole sentences where possible.

## Requirements

### Requirement: Size in tokens
A chunk SHALL hold at most `chunking.size` tokens, by an estimate that counts dense scripts for what they cost.

#### Scenario: Long text
- **WHEN** a text is longer than the size
- **THEN** every chunk is within it, in Latin or in Chinese

#### Scenario: Short text
- **WHEN** a text fits in one chunk
- **THEN** there is one

#### Scenario: Nothing to split
- **WHEN** a text is empty or only blanks
- **THEN** there are no chunks

### Requirement: Overlap
A chunk SHALL start with the last `chunking.overlap` tokens of the one before.

#### Scenario: Two chunks
- **WHEN** a text is split in two
- **THEN** the second starts with the end of the first

#### Scenario: Order
- **WHEN** a text is split
- **THEN** the chunks are numbered in order, and the last reaches the end

### Requirement: Where to cut
A chunk SHALL end at the last sentence or paragraph end that fits, or else at the size, and SHALL NOT cut a character.

#### Scenario: Sentence ends
- **WHEN** several sentence ends fit
- **THEN** the cut is at the last

#### Scenario: No sentence end
- **WHEN** none fits
- **THEN** the cut is at the size

#### Scenario: Accents and emoji
- **WHEN** a text has characters of several bytes
- **THEN** every chunk is valid text

#### Scenario: Bad input
- **WHEN** a text is not valid UTF-8, or the size is tiny
- **THEN** splitting ends all the same
