#!/bin/sh
set -eu

if [ "$1" = run ] && [ "$2" = ./tools/acceptance-setup ]; then
	exit 42
fi
if [ "$1" = test ]; then
	printf '%s\n' "$*" >> "$MOCK_TEST_CALLS"
fi
