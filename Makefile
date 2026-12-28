BIN := tbuk

include mk/common.mk
include mk/go.mk

.PHONY: scenarios eval-record eval-record-lsa eval-ingest eval-defaults eval-condense-spread \
	 eval-generation eval-generation-spread

qa: scenarios

# Needs the openspec command, so it is behind a build tag and no part of `make test`.
scenarios: ## Check that every scenario in openspec/specs has a test, and that every @openspec reference resolves
	go test -count=1 -tags=openspec -run TestRepository ./internal/scenarios

# Both targets write two files that have to agree: the vectors, and the metrics
# those vectors score. Recording the baseline instead of hand-writing it into a
# test is what makes changing the corpus, the labels or the embedder a
# one-command job — re-record, read the diff, commit it on purpose.
eval-record: ## Record frozen vectors + their baseline (needs the configured embedding server)
	go test -tags=record -count=1 -v -run TestRecordFixtureVectors ./internal/eval
	go test -tags=record -count=1 -v -run TestRecordFixtureBaseline ./internal/cli

# The offline stopgap: TF-IDF + SVD fitted on the fixture corpus itself. No
# server, no weights, real distributional semantics — enough to pin a ranking,
# not enough to decide anything about retrieval quality. The fixture header
# names it, so a number is never mistaken for one a real model produced.
eval-record-lsa: ## Record frozen vectors + their baseline with the offline LSA stopgap
	EVAL_EMBEDDER=lsa go test -tags=record -count=1 -v -run TestRecordFixtureVectors ./internal/eval
	go test -tags=record -count=1 -v -run TestRecordFixtureBaseline ./internal/cli

# Build the corpus docs/eval is labelled against, in a root of its own. Needs
# the embedding server: every chunk is embedded on the way in, whichever sweep
# runs afterwards.
eval-ingest: ## Ingest this repo's docs into ~/.tbuk-eval and run doctor
	./scripts/eval-ingest.sh

# The measurement behind the deferred defaults (#24 condense, #25 expand). Runs
# on a machine with the corpus ingested and a model; CI has neither, which is
# why this is a target and not a test.
eval-defaults: ## Sweep the rewrite/expand defaults over docs/eval (needs a KB and a model)
	./scripts/eval-defaults.sh

# condense is the one knob here whose output comes from a model, so its numbers
# are a sample and not a measurement until the spread across runs is known
# (#173). The window run alongside it is the control: deterministic, so a
# non-zero spread there means the corpus moved under the runs.
eval-condense-spread: ## Sample condense's run-to-run variance over docs/eval (needs a KB and a model)
	./scripts/eval-condense-spread.sh

# The expensive one: a model call to answer each case and another to mark it.
# `eval-generation` writes the baseline a later run is diffed against;
# `eval-generation-spread` runs it three times instead, because a judged score
# is model-written and one run of a model-written number is an anecdote (#173).
eval-generation: ## Score the answers over docs/eval, into results/generation.json (needs a KB and a model)
	./scripts/eval-generation.sh

eval-generation-spread: ## Sample the judge's run-to-run variance over docs/eval (RUNS=3; slow)
	RUNS=3 ./scripts/eval-generation.sh
