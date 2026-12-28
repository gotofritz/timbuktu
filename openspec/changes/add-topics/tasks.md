The sections are one pull request each (#115, #116, #117).

## 1. Topics

- [ ] 1.1 `labels`, `label_documents` and `label_aliases` in `schemaSQL`, with a throwaway script for an existing database
- [ ] 1.2 `LabelRepo`: names, links, counts, rename, delete
- [ ] 1.3 The filter in vector and keyword search, with `EXISTS`; `retrieval.Filters`
- [ ] 1.4 `--topic` on `ingest`, `search`, `ask` and `reindex`; `--infer-topics`
- [ ] 1.5 `tbuk topic`
- [ ] 1.6 User guide: topics, and when to use metadata instead

## 2. Digest

- [ ] 2.1 `RunDigest` with an injected `ChunkSelector`: one request, or parts first
- [ ] 2.2 The `digest` template, and `tbuk digest --topic`

## 3. Export

- [ ] 3.1 A staging root with only the topics' rows and files, then the existing export
- [ ] 3.2 `tbuk export --topic`, and a test that imports the archive
