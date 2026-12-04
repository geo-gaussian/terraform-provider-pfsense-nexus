#!/bin/sh
set -eu

if [ "$1" != test ]; then
	exit 0
fi

previous=
for argument; do
	if [ "$previous" = "-run" ]; then
		printf '%s\n' "$argument" >> "$MOCK_TEST_SELECTORS"
	fi
	previous=$argument
	target=$argument
done
printf '%s\n' "$target" >> "$MOCK_TEST_CALLS"
if [ "$target" = "." ]; then
	exit 1
fi
