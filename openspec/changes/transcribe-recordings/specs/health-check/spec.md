## ADDED Requirements

### Requirement: Transcription
`tbuk doctor` SHALL say whether the chosen engine has what it needs, and SHALL NOT call a hosted service.

#### Scenario: Missing model
- **WHEN** the whisper.cpp model is not at its path
- **THEN** the check fails and names the path

#### Scenario: Hosted
- **WHEN** the engine is a hosted service
- **THEN** the line says that it was not tried
