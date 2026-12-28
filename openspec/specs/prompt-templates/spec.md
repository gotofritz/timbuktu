# prompt-templates Specification

## Purpose

Lets the user decide how the model is asked, in files that can be edited, listed and shared.

## Requirements

### Requirement: A template
A template SHALL be a folder under `prompts/` with `manifest.yaml`, `system.tmpl` and `user.tmpl`. `tbuk ask --template NAME` SHALL use it, and `qa` SHALL be the default.

#### Scenario: Rendering
- **WHEN** a question is asked
- **THEN** the template has the question and the chunks

#### Scenario: Unknown template
- **WHEN** no template has that name
- **THEN** the command fails

#### Scenario: Broken template
- **WHEN** the manifest does not parse, or a file has a mistake
- **THEN** the command fails and says so

### Requirement: Variables
`--var name=value` SHALL give a value to a variable of the template.

#### Scenario: A variable
- **WHEN** `--var lang=German` is given
- **THEN** the template has the value

#### Scenario: No equals sign
- **WHEN** the pair has no `=`
- **THEN** the command fails

### Requirement: Settings of a template
The manifest SHALL be able to set the model, the temperature, the length of the answer and how much is retrieved. A temperature of 0 SHALL count as set.

#### Scenario: Model settings
- **WHEN** the manifest sets them
- **THEN** the model is called with them

#### Scenario: Limit on the passages
- **WHEN** `retrieval.max_tokens` is set
- **THEN** the last chunks are left out to fit it, and at least one is kept

#### Scenario: Nothing set
- **WHEN** the manifest leaves them out
- **THEN** the defaults are used

#### Scenario: Impossible value
- **WHEN** a manifest names an unknown rewrite or a negative number
- **THEN** the template is refused before the model is called

### Requirement: Managing templates
`tbuk template` SHALL list the templates, show one, and open its manifest in `$EDITOR`.

#### Scenario: List
- **WHEN** `tbuk template list` runs
- **THEN** the templates are listed, or it says that there are none

#### Scenario: Show
- **WHEN** `tbuk template show qa` runs
- **THEN** its manifest and files are printed

#### Scenario: Edit
- **WHEN** `tbuk template edit qa` runs
- **THEN** the editor opens on the manifest

#### Scenario: Editor fails
- **WHEN** the editor returns an error
- **THEN** the command fails
