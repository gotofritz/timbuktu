#!/usr/bin/env bash
# Runs the failed jobs of a workflow run again while the reason is that GitHub had no runner for one of them:
# it cancels a job that has waited 15 minutes, which happens often for macOS. Three retries at most. A check
# that really failed is left alone, and so is a run that was stopped by hand or that a newer one replaced.
#
#   retry-without-runner.sh <run id>
#
# Needs gh and jq, GITHUB_REPOSITORY, and a token that may write Actions. It waits for each retry to end, because
# the workflow that calls it ignores the end of a run that it started again itself.
set -euo pipefail

run="$1"
repo="repos/$GITHUB_REPOSITORY"
retries=3
poll="${POLL_SECONDS:-60}"

# What a job without a runner looks like: cancelled, and never given one.
no_runner='[.jobs[] | select(.conclusion == "cancelled" and .runner_id == 0)] | length > 0'
# A job that GitHub made only once that one had ended, such as the last one of a CI, which sums up the others,
# failed because of it. Any other that failed is a check that really failed.
failed='([.jobs[] | select(.conclusion == "cancelled" and .runner_id == 0) | .completed_at] | max) as $ended
  | [.jobs[] | select(.conclusion == "failure" or .conclusion == "timed_out")
    | select($ended == null or .created_at < $ended)] | length > 0'

for ((retry = 0; ; retry++)); do
  state="$(gh api "$repo/actions/runs/$run")"
  attempt="$(jq -r .run_attempt <<<"$state")"
  conclusion="$(jq -r .conclusion <<<"$state")"
  if [[ "$conclusion" != failure ]]; then
    echo "The run ended with: $conclusion."
    exit 0
  fi
  jobs="$(gh api "$repo/actions/runs/$run/jobs?per_page=100")"
  if [[ "$(jq "$failed" <<<"$jobs")" == true || "$(jq "$no_runner" <<<"$jobs")" != true ]]; then
    echo "The run failed for another reason than a missing runner: not retried."
    exit 0
  fi

  # Running an old one again would cancel the newer run of the same branch.
  workflow="$(jq -r .workflow_id <<<"$state")"
  query="$(jq -r '"branch=\(.head_branch | @uri)&event=\(.event)&per_page=1"' <<<"$state")"
  newest="$(gh api "$repo/actions/workflows/$workflow/runs?$query" | jq -r '.workflow_runs[0].id')"
  if [[ "$newest" != "$run" ]]; then
    echo "A newer run has replaced this one: not retried."
    exit 0
  fi

  if ((retry == retries)); then
    echo "Still no runner after $retries retries. Run the failed jobs again by hand later."
    exit 1
  fi
  echo "No runner: retry $((retry + 1)) of $retries."
  gh api -X POST "$repo/actions/runs/$run/rerun-failed-jobs" >/dev/null

  # The old attempt can still be shown for a moment, so wait for a newer one to end. A failed request is
  # asked again: the job's time limit ends the wait.
  until state="$(gh api "$repo/actions/runs/$run")" &&
    jq -e --argjson old "$attempt" '.run_attempt > $old and .status == "completed"' <<<"$state" >/dev/null; do
    sleep "$poll"
  done
done
