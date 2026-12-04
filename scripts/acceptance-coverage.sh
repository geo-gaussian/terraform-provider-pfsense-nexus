#!/bin/sh
set -eu

: "${RUNNER_TEMP:?missing runner temporary directory}"
raw="$RUNNER_TEMP/acceptance-coverage.out"
go tool covdata textfmt -i="$RUNNER_TEMP/acceptance-coverage" -o="$raw"
go run ./tools/coverage acceptance "$raw" coverage-report
