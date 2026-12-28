> Not accepted yet. This was plan 18, from before OpenSpec (#113, #114).

## Why

Ingestion takes a path to a file. A Joplin note is an answer from an HTTP API, and has none, so the
user has to export notes to files before `tbuk` can read them.

## What Changes

- A document comes from a source, which gives it a stable address: the path of a file, or
  `joplin://<id>` for a note.
- `tbuk ingest --source joplin` ingests every note, through Joplin's local API.
- Such a document is archived when it is ingested, so `tbuk reindex` and `tbuk import` work on it.
- Files are ingested as before, with the same chunks and rows.

Not included: Evernote and YouTube, which use the same seam later.

## Capabilities

### New Capabilities

- `joplin`: which notes are ingested, and what is kept of them.

### Modified Capabilities

- `ingestion`: documents that are not files.
- `reindexing`: reading them again from the archive.
