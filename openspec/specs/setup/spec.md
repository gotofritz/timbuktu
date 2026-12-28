# setup Specification

## Purpose

Creates a knowledge base on this machine, with everything it needs in one folder that can be moved, copied or kept apart from another.

## Requirements

### Requirement: One root for everything
Every data path SHALL hang off one root, `~/.tbuk` by default: the database, the extracted text, the raw archive, the prompt templates and `config.yaml`. The global `--root DIR` SHALL choose another, and `--config FILE` alone SHALL make the folder of the file the root.

#### Scenario: Default root
- **WHEN** neither `--root` nor `--config` is given
- **THEN** the root is `.tbuk` in the home folder

#### Scenario: Another root
- **WHEN** a command runs with `--root DIR`
- **THEN** every path it uses is under `DIR`

#### Scenario: Only a config file
- **WHEN** a command runs with `--config DIR/config.yaml`
- **THEN** `DIR` is the root

### Requirement: Creating a knowledge base
`tbuk init` SHALL create the folders, a commented `config.yaml` with relative paths, and the built-in templates `qa`, `brief` and `anki`.

#### Scenario: First run
- **WHEN** `tbuk init` runs where there is nothing
- **THEN** the folders, the config and the templates are there

#### Scenario: In another folder
- **WHEN** `tbuk init --root DIR` runs
- **THEN** everything is under `DIR`

#### Scenario: With a config of its own
- **WHEN** `tbuk init` runs with `--config FILE`
- **THEN** the config is written there

### Requirement: Running init again
`tbuk init` SHALL add what is missing and SHALL NOT change a value, a comment or a template that is there.

#### Scenario: New setting
- **WHEN** a config lacks a setting that this version has
- **THEN** it is added with its default, and the rest stays as it was

#### Scenario: Nothing missing
- **WHEN** the config has every setting
- **THEN** the file is left untouched

#### Scenario: Changed template
- **WHEN** a built-in template was edited
- **THEN** it is kept

#### Scenario: Missing template
- **WHEN** a built-in template is not there
- **THEN** it is installed

### Requirement: Private files
The folders, the config, the database and the extracted text SHALL be readable by their owner only.

#### Scenario: After init
- **WHEN** `tbuk init` has run
- **THEN** the folders have mode 0700 and the config 0600

#### Scenario: Database
- **WHEN** a database is opened
- **THEN** its file has mode 0600

### Requirement: Version
`tbuk version` SHALL print the version of the binary.

#### Scenario: Asking for the version
- **WHEN** `tbuk version` runs
- **THEN** it prints the version
