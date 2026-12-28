## ADDED Requirements

### Requirement: Everything on an entity
`tbuk digest --entity` SHALL write an overview from every chunk that names the entity and those behind its relations. Exactly one of `--topic` and `--entity` SHALL be given.

#### Scenario: An entity
- **WHEN** it runs with `--entity "Dogger Bank"`
- **THEN** the overview comes from the chunks that name it, in every document

#### Scenario: Both
- **WHEN** both flags are given
- **THEN** it fails and names them
