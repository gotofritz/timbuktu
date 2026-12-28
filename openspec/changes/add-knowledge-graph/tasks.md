The sections are one pull request each (#153, #154, #155).

## 1. Vocabulary and names

- [ ] 1.1 `internal/ontology`: load and check `ontology.yaml`
- [ ] 1.2 `label_mentions` and `extraction_runs` in `schemaSQL`, with a throwaway script for an existing database
- [ ] 1.3 The gazetteer: a full-text shortlist, then the exact places
- [ ] 1.4 `tbuk graph init`, `build`, `stats` and `suggest`; the check in `tbuk doctor`
- [ ] 1.5 `tbuk entity list`, `show`, `alias` and `merge`; mentions in `tbuk topic list`
- [ ] 1.6 `tbuk digest --entity`

## 2. Relations

- [ ] 2.1 `triples` and `triple_evidence`; walking them with a limit
- [ ] 2.2 The extractor that asks a model, with every answer checked against the file
- [ ] 2.3 `tbuk graph build --llm`, and relations in `tbuk entity show`

## 3. Expansion

- [ ] 3.1 The expander in `internal/retrieval`, behind `--expand-entities`
- [ ] 3.2 Measure it with `tbuk eval` on a corpus with relations
- [ ] 3.3 Keep it only if recall@10 improves and precision@5 loses at most 5 points; otherwise delete it, and drop the `entity-expansion` spec
- [ ] 3.4 User guide, and `internal/ontology` in `AGENTS.md`
