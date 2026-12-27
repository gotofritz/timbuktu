# AGENTS.md

Read these first. They apply here, and frip manages them: don't edit them in this
repository.

@.agents/rules/common.md
@.agents/rules/tdd.md
@.agents/rules/openspec.md
@.agents/rules/go.md
@.agents/rules/cli.md

## Status: proof of concept

One user, and no installs to keep working. Backwards compatibility is not a goal, so do not
spend design effort on upgrade paths.

When a change breaks a local database, index or cache, do not add a versioned migration.
Write a throwaway script under `scripts/`, say in the PR how to run it, and delete it once it
has done its job. The migration framework in `internal/storage/migrate.go` stays for the
schema it records; it is no reason to hold back a change or carry compatibility code.
Extracting, indexing or building again from scratch is an acceptable answer, and so is telling
the user to delete the data root.

Revisit this section once the project has other users.

## Architecture

`tbuk` is a local-first RAG knowledge base for the command line: Go and SQLite, no web UI, no
framework. Documents are extracted, split into chunks, embedded and stored; a question is
turned into queries, the best chunks are retrieved, and a model answers from them.

```
cmd/tbuk/                         entry point
internal/cli/                     cobra commands
internal/{preprocess,chunking,searchtext,ingest}/       document -> chunks
internal/{embeddings,llm}/        provider interfaces, a factory and the adapters
internal/{search,retrieval,rewrite,squeeze}/            question -> chunks
internal/{prompts,conversation,normalize}/  templates, threads, repairing what a model wrote
internal/{export,importer}/       a snapshot of a knowledge base, out and in
internal/eval/                    scores retrieval and answers
internal/storage/                 SQLite: schema and repositories
```

Dependencies point inward, and providers depend only on shared interfaces.

`docs/initial-context.md` has the design of each part, and is long. Find the section with
`grep -n '^## ' docs/initial-context.md`, and read only what your change touches. Update it
before merging a change to the architecture, boundaries or core patterns.

## Plans

- `docs/plans/` holds the plans from before OpenSpec that are not built yet, with the roadmap in
  `next-steps.md`. Read only the one you work on. A new change goes through OpenSpec.
- A finished plan moves to `docs/archive/` in the same PR, as
  `YYYY-MM-DD-HHMM-<shortsha>-<name>.md`, with the date and SHA of the commit that archives it.

## Only here

- `README.md` is the one place that says which Go version is needed, and it matches `go.mod`.
- `cz check` runs on commit messages, and `feat` and `fix` make the release's changelog.
  `CONTRIBUTING.md` has the setup of the hooks.
- The evaluation in `docs/eval/` is labelled against `README.md`, `docs/user-guide.md`,
  `docs/initial-context.md` and `docs/plans/`: moving or removing one of them breaks its labels.
- frip manages `mk/`, `infra/` except `main.tf` and `imports.tf`, and its shared workflows, which
  `.fripouille.yml` lists: don't edit them here. This repository's own make targets go in
  `Makefile`.
- The repository's settings are in `infra/main.tf` (Terraform): change them there, not on
  GitHub. A PR that touches it gets a plan, and the merge to `main` applies it.
