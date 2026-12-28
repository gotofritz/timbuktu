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
internal/scenarios/               a check of this repository: every scenario has a test
```

Dependencies point inward, and providers depend only on shared interfaces.

Easy to break, and not obvious from any one file:

- **Everything is built in `openApp`** (`internal/cli/app.go`). Commands take what they need from it.
- **A chunk has two texts.** `text` is what people and models read; `search_text`, from
  `searchtext.Reduce`, is what is embedded and indexed. Never show one or search the other.
- **`ReplaceForDocument` swaps a document's chunks in one transaction**, after extraction and
  embedding are done. A failure before it leaves the old ones.
- **Embeddings of two models are never mixed.** `ingest` checks the dimension. `reindex` must not,
  or its first document would stop it.
- **`import` never reads the archive's embeddings or config.** It embeds again, with the config of
  the knowledge base it runs in.
- **Bump `ExtractorVersion` when extraction changes**, or old text is taken for current.
- **A row that is not there is `storage.ErrNotFound`**, so that a failed query is never taken for one.
- **`RetrieveMany` with one query is `Retrieve` exactly.** The evaluation relies on it.
- **`condense` and `expand` never cost the user the answer**: any failure falls back to `window`.
- **A turn is stored only once its answer is complete.** Model answers are not retried.
- **Text from documents and models reaches the terminal only through the sanitizer.**
- **A label of the evaluation names a document, never a chunk**: chunk numbers move whenever chunking
  changes.
- **Tests run on Windows too**: use `setHome`, `docPath` and `wantPerm`.

Not goals: a web page, plugins, encryption at rest, several users, sync.

Before merging a change to the architecture, boundaries or core patterns, update this section.

## Scenarios and tests

What `tbuk` does is in `openspec/specs/<area>/spec.md`: read only the areas you change. A test names
the scenario it covers in a comment above it:

```go
// @openspec ingestion#embedding-fails
func TestIngestFile_embedFailureKeepsOldChunks(t *testing.T) {
```

- The reference is `<area>#<scenario>`, in lower case, every run of other characters one hyphen.
  Use `<area>#<requirement>#<scenario>` when two requirements of an area share a scenario name.
- `make scenarios` (part of `make qa`) fails on a scenario with no test, and on a reference to no
  scenario. It needs `npm install -g @fission-ai/openspec@2.4.1`.
- It does not check `openspec/changes/`: add the references in the PR that archives the change.

## Only here

- `README.md` is the one place that says which Go version is needed, and it matches `go.mod`.
- `cz check` runs on commit messages, and `feat` and `fix` make the release's changelog.
  `CONTRIBUTING.md` has the setup of the hooks.
- The evaluation in `docs/eval/` is labelled against `README.md` and `docs/user-guide.md`: moving one
  of them breaks its labels. Its corpus has `openspec/specs/` too.
- frip manages `mk/`, `infra/` except `main.tf` and `imports.tf`, and its shared workflows, which
  `.fripouille.yml` lists: don't edit them here. This repository's own make targets go in
  `Makefile`.
- The repository's settings are in `infra/main.tf` (Terraform): change them there, not on
  GitHub. A PR that touches it gets a plan, and the merge to `main` applies it.
