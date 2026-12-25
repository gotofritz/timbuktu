#!/usr/bin/env bash
# Coverage gate behind `make test-cov`: coverage of at least COVERAGE_MIN
# percent (85 unless set) in total AND in every package under internal/ (one
# with no test files also fails). Every test in the module runs, so a failing
# test outside internal/ fails the gate too.
set -euo pipefail

min="${COVERAGE_MIN:-85}"

go test -coverpkg=./... ./... -coverprofile=coverage.out -count=1
COVERAGE=$(go tool cover -func=coverage.out | grep "^total:" | awk '{print $3}' | tr -d '%')
rm -f coverage.out
echo "Total coverage: ${COVERAGE}%"
awk -v cov="${COVERAGE}" -v min="$min" 'BEGIN {
  if (cov + 0 < min + 0) { print "FAIL: coverage " cov "% is below " min "%"; exit 1 }
  else { print "PASS: coverage " cov "% >= " min "%" }
}'

echo "Per-package coverage:"
go test ./internal/... -cover -count=1 | awk -v min="$min" '
  /coverage:/ { for (i = 1; i <= NF; i++) if ($i ~ /%$/) { c = $i; sub(/%$/, "", c) };
                printf "  %-55s %s%%\n", $2, c;
                if (c + 0 < min + 0) { bad = 1; fail = fail "  " $2 " (" c "%)\n" } }
  /\[no test files\]/ { printf "  %-55s no tests\n", $2; bad = 1; fail = fail "  " $2 " (no test files)\n" }
  END { if (bad) { printf "FAIL: packages below %s%%:\n%s", min, fail; exit 1 }
        else print "PASS: every package >= " min "%" }'
