The sections are one pull request each (#113, #114).

## 1. Sources

- [ ] 1.1 `internal/source`: `Source`, `SourceDoc`, and `FileSource` over today's folder walk
- [ ] 1.2 `source_type` and `source_uri` on `documents`, in `schemaSQL`, with a throwaway script for an existing database
- [ ] 1.3 `Ingester.IngestSource`; `IngestFile` and `IngestDir` call it. The same files give the same chunks and rows
- [ ] 1.4 Archive from the content, not from a path; record `raw_path`
- [ ] 1.5 `reindex` and `import` extract by the stored type, and `import` matches on `source_uri`

## 2. Joplin

- [ ] 2.1 `JoplinSource`, tested against `httptest`: pages, notebooks, tags, retries, a refused token
- [ ] 2.2 `sources.joplin` in the config, and its checks
- [ ] 2.3 `tbuk ingest --source joplin`
- [ ] 2.4 User guide, and `internal/source` in `AGENTS.md`
