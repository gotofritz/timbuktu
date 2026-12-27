#!/usr/bin/env bash
# Behind `make audit`: fails when the code calls a vulnerable function of a
# dependency, which updating it fixes. One in Go's standard library only
# warns: every Go release has new ones, fixed in the next, so failing would
# turn red code that nobody touched. One in a package that is there but not
# called is left out. Needs jq.
set -euo pipefail

# The list of vulnerabilities is always the latest one, whatever the version.
govulncheck="golang.org/x/vuln/cmd/govulncheck@v1.11.0"

command -v jq > /dev/null || { echo "make audit needs jq" >&2; exit 1; }

report="$(mktemp)"
trap 'rm -f "$report"' EXIT
if ! go run "$govulncheck" -format json ./... > "$report" || [ ! -s "$report" ]; then
  echo "govulncheck failed: nothing was audited" >&2
  exit 1
fi

# called <== or !=>: a line for each vulnerability called in a module that is,
# or is not, the standard library.
called() {
  jq -rs "[.[] | .finding // empty | select(.trace[0].function != null and .trace[0].module $1 \"stdlib\")
    | \"\(.osv): \(.trace[0].module) \(.trace[0].version // \"\"), \(if .fixed_version then \"fixed in \" + .fixed_version else \"no fix yet\" end)\"]
    | unique | .[]" "$report"
}
std="$(called ==)"
dep="$(called !=)"

if [ -n "$std" ]; then
  echo "Warning: vulnerabilities in Go's standard library, which only a newer Go fixes:"
  echo "$std"
fi
if [ -n "$dep" ]; then
  echo "Vulnerable dependencies the code calls (see https://pkg.go.dev/vuln/<ID>):"
  echo "$dep"
  exit 1
fi
echo "No vulnerable dependency is called."
