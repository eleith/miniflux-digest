#!/bin/sh

set -eu

# Default to package view, but allow function view
MODE="packages"
if [ "${1:-}" = "--mode=functions" ]; then
  MODE="functions"
fi

# Always get the coverage threshold from the last argument
COVERAGE_THRESHOLD=$(echo "$@" | awk '{print $NF}')

# --- Test Execution ---
EXCLUDED_PACKAGES="miniflux-digest/internal/testutil miniflux-digest/scripts"
COVERAGE_PACKAGES_COMMA=$(./scripts/list-packages.sh $EXCLUDED_PACKAGES)
COVERAGE_PACKAGES_SPACE=$(echo $COVERAGE_PACKAGES_COMMA | tr ',' ' ')

# The test run prints package coverage and keeps failure output visible.
go test -mod=vendor -coverprofile=coverage.out -coverpkg="$COVERAGE_PACKAGES_COMMA" $COVERAGE_PACKAGES_SPACE

# --- Reporting ---
COVERAGE_DETAILS=$(go tool cover -func=coverage.out)
if [ "$MODE" = "functions" ]; then
  printf '%s\n' "$COVERAGE_DETAILS"
fi

# --- Threshold Check ---
COVERAGE=$(printf '%s\n' "$COVERAGE_DETAILS" | awk '$1 == "total:" { sub(/%$/, "", $3); print $3 }')
if [ -z "$COVERAGE" ]; then
    echo "Error: Go did not report total coverage" >&2
    exit 1
fi

printf '\nTotal test coverage: %s%%\n' "$COVERAGE"

if awk -v cov="$COVERAGE" -v min="$COVERAGE_THRESHOLD" 'BEGIN {exit (cov < min)}'; then
    echo "Success: Test coverage is at or above the ${COVERAGE_THRESHOLD}% threshold."
else
    echo "Error: Test coverage is below the ${COVERAGE_THRESHOLD}% threshold."
    exit 1
fi