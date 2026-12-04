#!/bin/sh
set -eu
case "$1 $2" in
	"ssm describe-instance-information") echo Online ;;
	"ssm start-session")
		# Reap the mock plugin before the parent exits on SIGTERM.
		trap 'wait || :; exit 0' TERM
		sleep 300 &
		printf '%s\n' "$!" >> "$MOCK_PLUGIN_PIDS"
		wait "$!"
		;;
	*)
		echo "Unexpected AWS command" >&2
		exit 1
		;;
esac
