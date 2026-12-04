#!/bin/sh
set -eu

if [ "$1" != test ]; then
	exit 0
fi

for argument; do
	target=$argument
done
printf '%s\n' "$target" >> "$MOCK_TEST_CALLS"
if [ "$target" = "." ]; then
	exit 1
fi
