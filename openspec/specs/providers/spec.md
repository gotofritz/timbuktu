# providers Specification

## Purpose

The servers that embed texts and write answers: local ones by default, hosted ones when the user asks for them.

## Requirements

### Requirement: Choice of provider
The embeddings SHALL come from `mlx`, `llama`, `ollama` or `openai`, and the answers from one of these or `claude`. `mlx` SHALL be the default for both.

#### Scenario: Embedding
- **WHEN** a provider is set
- **THEN** the texts are embedded with its API

#### Scenario: Answering
- **WHEN** a provider is set
- **THEN** its answer arrives piece by piece

#### Scenario: Unknown provider
- **WHEN** another is named
- **THEN** it is refused

#### Scenario: Defaults
- **WHEN** nothing is set
- **THEN** both are `mlx`

### Requirement: Address
An empty `base_url` SHALL mean the provider's usual address.

#### Scenario: Empty address
- **WHEN** `base_url` is empty
- **THEN** the usual local or hosted address is used

### Requirement: Keys
Keys SHALL come from the environment and never from the config, and SHALL be sent only over HTTPS or to this machine.

#### Scenario: Hosted provider without a key
- **WHEN** `openai` or `claude` is set, and its key is not in the environment
- **THEN** it is refused

#### Scenario: Plain HTTP to another machine
- **WHEN** a key would go over plain HTTP
- **THEN** it is refused

#### Scenario: Key for a local server
- **WHEN** `MLX_API_KEY` is set
- **THEN** it is sent

### Requirement: Trying again
An embedding request to `mlx`, `openai` or `ollama` SHALL be tried again, three times in all, when the server is busy or fails, and after the wait that it asks for. An answer SHALL NOT be.

#### Scenario: Busy server
- **WHEN** the server answers 429 or 5xx, and then works
- **THEN** the texts are embedded

#### Scenario: Still failing
- **WHEN** it fails three times
- **THEN** the last error is reported

#### Scenario: Wait asked for
- **WHEN** the server sends `Retry-After`
- **THEN** the wait is that long

### Requirement: Errors of a server
An error SHALL have the message that the server sent, not only its status.

#### Scenario: Model not found
- **WHEN** the server answers with an error and a text
- **THEN** the text is in the error

### Requirement: Thinking
What a reasoning model thinks SHALL be kept apart from its answer.

#### Scenario: Reasoning model
- **WHEN** the server streams both
- **THEN** only the answer is taken for the answer
