> Not accepted yet. This was plan 32, from before OpenSpec (#115, #116, #117).

## Why

The user cannot say which shelf a document sits on, search only that shelf, or ask for everything on
it. A metadata key holds one value, and does not narrow a search.

## What Changes

- A document has any number of topics, given at ingestion with `--topic`, from its folders with
  `--infer-topics`, or later with `tbuk topic add`.
- `search`, `ask` and `reindex` take `--topic`. Several topics mean any of them.
- `tbuk topic` lists, shows, adds, removes, renames and deletes.
- `tbuk digest --topic go` writes an overview of everything under a topic.
- `tbuk export --topic go` makes an archive of only those documents, which `tbuk import` reads.
- Without a flag, nothing changes.

Topics are stored as labels, in tables that `add-knowledge-graph` builds on.

Not included: documents that have all of several topics, topics inside topics, and tagging by a model.

## Capabilities

### New Capabilities

- `topics`: giving documents topics, and managing them.
- `digest`: an overview of a topic, written from all of it.

### Modified Capabilities

- `search`, `ask`, `reindexing`, `export`: only the documents of some topics.
