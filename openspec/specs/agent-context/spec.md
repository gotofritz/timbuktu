# agent-context Specification

## Purpose

Explains the tool to a coding agent that has never seen it, from the tool itself.

## Requirements

### Requirement: Guide for agents
`tbuk context` SHALL print a guide to the commands and their settings, need no config, and name only flags that exist.

#### Scenario: No knowledge base
- **WHEN** `tbuk context` runs where there is none
- **THEN** the guide is printed

#### Scenario: Flags
- **WHEN** the guide names a flag
- **THEN** the command has it

#### Scenario: What it covers
- **WHEN** the guide is read
- **THEN** it has the context budget, query planning, expansion and threads
