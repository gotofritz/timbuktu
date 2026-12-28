The sections are one pull request each.

## 1. The server

- [ ] 1.1 `server` in the config, its checks, and a token from `tbuk init`
- [ ] 1.2 `internal/server`: token, origins, body limit, timeouts, `GET /v1/health`
- [ ] 1.3 `tbuk serve`: loopback only, a clean stop on Ctrl-C

## 2. Clips

- [ ] 2.1 `Ingester.IngestContent`, with the `clip://` address and the archive from content
- [ ] 2.2 `POST /v1/clips`, ingesting at once
- [ ] 2.3 Tests: a title made of SQL, a script in the HTML, escape codes, and that no route takes a path

## 3. The queue

- [ ] 3.1 `clip_jobs` in `schemaSQL`, with a throwaway script; `ClipJobRepo`
- [ ] 3.2 One worker, `202` with the job, `GET /v1/jobs/{id}`, and unfinished jobs at the start
- [ ] 3.3 Old jobs removed; a line in `tbuk doctor`

## 4. Transforms

- [ ] 4.1 `internal/transform`: templates, chain, the limit check
- [ ] 4.2 The three built-in ones, written by `tbuk init`
- [ ] 4.3 `tbuk ingest --transform` and `--transform-var`
- [ ] 4.4 `GET /v1/transforms`, and `transforms` in a clip
- [ ] 4.5 The original and the result in the archive; `reindex` asks no model
- [ ] 4.6 Golden files of every request and answer, for the extension to test against

## 5. Documents

- [ ] 5.1 User guide, `SECURITY.md`, and the new packages in `AGENTS.md`
