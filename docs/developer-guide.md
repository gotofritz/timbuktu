# Developer guide

[CONTRIBUTING.md](../CONTRIBUTING.md) says how to report a problem, and what a pull request needs.
[AGENTS.md](../AGENTS.md) has the working rules, and what is easy to break.

## Set up

You need:

- Go 1.26+
- `golangci-lint` v2 — needed only for `make lint` and `make qa`, and
  installed automatically the first time you run either of them (`make lint`
  depends on `make lint-install`). To install it up front, run `make
  lint-install`. It builds the pinned version from source **with this module's
  Go toolchain** — a linter built with an older Go refuses to lint a newer
  module. `mk/go/install-golangci-lint.sh` holds the version, and CI runs
  `make qa` too, so local and CI never drift. Re-runs are a no-op once the right
  binary is present.
- [OpenSpec](https://github.com/Fission-AI/OpenSpec), for `make scenarios`:
  `pnpm install -g @fission-ai/openspec@2.4.1`

```bash
git clone https://github.com/gotofritz/timbuktu.git
cd timbuktu
make install             # installs to $(go env GOPATH)/bin, which is ~/go/bin unless you changed it
```

If `tbuk` is not found after that, add Go's bin folder to your shell profile:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

To try things without touching your own knowledge base, give every command another folder, such as
`--root /tmp/kb`.

### The commit hooks

[pre-commit](https://pre-commit.com) hooks check formatting, linting, tests and commit messages. They
run these tools as system commands, so all of them must be on your `PATH`. Once after cloning:

```bash
uv tool install pre-commit
uv tool install commitizen
go install golang.org/x/tools/cmd/goimports@latest

pre-commit install --install-hooks   # both the pre-commit and the commit-msg hooks
```

The `commit-msg` hook refuses a subject that is not a
[Conventional Commit](https://www.conventionalcommits.org), such as
`fix(ingest): guard against embedding count mismatch`.

## Layout

```
cmd/tbuk/           entry point

internal/
  cli/              cobra root + subcommands; ask/chat share one RunAsk path, session/* read the thread store
  config/           Config struct, Load(), Defaults()
  storage/          SQLite: Open, migrations, DocumentRepo, ChunkRepo, MetadataRepo, SessionRepo
  preprocess/       Extractor interface; Markdown, plain-text, HTML, PDF backends; SHA256 helpers
  chunking/         Chunker.Split — sentence-boundary search, rune-safe, configurable size/overlap
  embeddings/       Embedder interface; MLX, llama.cpp, Ollama, OpenAI adapters
  ingest/           Ingester: SHA256 dedup, extract → chunk → embed → store pipeline; Reindex* — re-embed from raw/
  llm/              LLM interface; MLX, Claude, OpenAI, Ollama adapters (SSE + JSON-lines streaming)
  search/           Searcher: Vector (cosine), Keyword (FTS5 BM25), Metadata, Hybrid (RRF); FuseRRF; query parser (phrases, exclusions)
  searchtext/       Reduce — the encoding stored in chunks.search_text and handed to the embedder
  retrieval/        Retriever: hybrid search → RetrievedChunk with Citation string; RetrieveMany fuses several queries
  conversation/     Thread, Turn, Replay, Messages — how a thread is replayed into a prompt (pure)
  rewrite/          Planner interface; Window (deterministic), Condense (one LLM call), Expand (N wordings) — turn (thread, question) into the queries retrieval runs
  prompts/          TemplateDir, Manifest, Template.Render — disk-based text/template system
  eval/             Set, Case, Label; Score/Aggregate (retrieval), ScoreAnswer/Judge (generation), Report, Diff, Spread — scoring a change against a labelled set, and sampling what varies between runs
  export/           Create — tar snapshot of config + data folders (portable, path-commented config)
  importer/         Extract — take a tar snapshot's raw sources, templates and index; ignores config and extracted cache
```

Dependencies point inward. Providers depend only on shared interfaces defined in `internal/llm` and `internal/embeddings`.

What `tbuk` does is in `openspec/specs/`, and what is planned in `openspec/changes/`. The database is
described in the [reference](reference.md#storage-schema). How retrieval and answers are measured is
in [eval/README.md](eval/README.md).

## Checks

Run `make` (or `make help`) to list every target with a description. The
targets every Go repository shares are in `mk/common.mk` and `mk/go.mk`, kept
in step by [frip](https://github.com/gotofritz/fripouille); only the `eval-*`
targets in `Makefile` are this repository's own.

Common ones during development:

```bash
make test          # run all tests
make test-race     # tests with race detector
make lint          # golangci-lint
make test-cov      # tests, failing under 85% coverage (total or in a package)
make qa            # everything before a PR: lint + build + test-cov
```

CI runs the full suite on `ubuntu-latest`, `macos-latest` and `windows-latest` —
every platform a release binary is published for. The store is keyed by absolute
path, so separators, drive letters and home-directory resolution are only ever
wrong on Windows, and cross-compiling alone would never catch it. Tests must
therefore stay platform-neutral:

- Build paths with `filepath.Join`, never by concatenating `/`.
- A document path in a fixture goes through the `docPath` helper. Commands
  normalise their path argument with `filepath.Abs`, which on Windows resolves
  `/tmp/a.md` against the current drive — a row seeded with the bare literal is
  then never found.
- Set a fake home with `setHome`, which sets `HOME` *and* `USERPROFILE`.
- Take a "not found" message from the OS (`notFoundText`) rather than hardcoding
  one platform's wording.
- Only a path with a drive letter is absolute on Windows, so a config fixture
  asserting that an absolute path overrides the data root has to build one.
- POSIX-only assertions — the `0o600`/`0o700` modes — go through `wantPerm`,
  which still checks the path exists off Unix. A test is build-tagged out only
  when the case it covers cannot exist on the platform at all: the two
  `export` tests turning on an ENOTDIR stat error live in `export_unix_test.go`,
  because Windows answers the same stat with `ERROR_PATH_NOT_FOUND`, which Go
  maps to `fs.ErrNotExist`.

## Release

Releases are cut from a git **tag**. Pushing a `v*` tag triggers the
[Release workflow](../.github/workflows/release.yml), which runs
[GoReleaser](https://goreleaser.com) to build binaries for Linux/macOS/Windows
(amd64 + arm64) and publish them, plus checksums and auto-generated release
notes, to the [Releases page](https://github.com/gotofritz/timbuktu/releases).

### Automatic releases

Merging to `main` triggers an automatic release when the commits since the last
tag include at least one releasable type. The
[Auto Release workflow](../.github/workflows/auto-release.yml) runs after CI passes
and applies these bump rules:

| Commit prefix | Version bump |
|---------------|-------------|
| `feat!:` | major |
| `feat:` / `fix!:` / `refactor!:` / `perf!:` | minor |
| `fix:` / `style:` / `refactor:` / `perf:` | patch |
| `docs:` / `chore:` / `ci:` / `test:` | — (no release) |

The workflow creates the next `vX.Y.Z` tag, which fires the release pipeline
(GoReleaser). If no releasable commits exist since the last tag, no tag is
created.

### Cutting a release manually

The `make` helpers remain available when you need to cut a release by hand
(hotfix, dry-run, or automation skip):

```bash
make release-patch   # bug fixes only:        v0.1.0 -> v0.1.1
make release-minor   # backwards-compatible:  v0.1.1 -> v0.2.0
make release-major   # breaking changes:      v0.2.0 -> v1.0.0
```

Each pushes the new tag, and CI does the rest. To do it by hand instead:

```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

### Versioning

The version is **not** stored in source — it comes from the git tag. GoReleaser
(and `make build` / `make install`) inject it into the binary via `ldflags`, so
`tbuk version` reports the tag it was built from. Between tags or on a dirty
tree, `make build` reports a `git describe` value like `v0.1.0-3-gabc1234`;
outside a git checkout it falls back to `dev`.

### Release notes / changelog

Release notes are generated by GoReleaser from the commit subjects since the
previous tag. Commits are grouped into **Features** (`feat:`) and **Bug fixes**
(`fix:`); `docs:`, `test:`, `chore:`, `ci:`, and merge commits are excluded.
Writing [Conventional Commit](https://www.conventionalcommits.org) subjects
therefore produces clean, categorised release notes automatically. Preview a
release locally without tagging or publishing:

```bash
make release-snapshot   # builds into dist/, no tag, no push
```
