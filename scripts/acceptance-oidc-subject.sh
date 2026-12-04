#!/bin/sh
set -eu

: "${ACTIONS_ID_TOKEN_REQUEST_URL:?missing GitHub OIDC URL}"
: "${ACTIONS_ID_TOKEN_REQUEST_TOKEN:?missing GitHub OIDC request token}"
: "${GITHUB_REPOSITORY_ID:?missing GitHub repository identifier}"
: "${GITHUB_RUN_ID:?missing GitHub run identifier}"
: "${GITHUB_RUN_ATTEMPT:?missing GitHub run attempt}"
case "$ACTIONS_ID_TOKEN_REQUEST_URL" in
	https://*/*) authority=${ACTIONS_ID_TOKEN_REQUEST_URL#https://} ;;
	*)
		echo "Unexpected GitHub OIDC endpoint" >&2
		exit 1
		;;
esac
authority=${authority%%/*}
case "$authority" in
	*@* | *:*)
		echo "Unexpected GitHub OIDC endpoint" >&2
		exit 1
		;;
	pipelines.actions.githubusercontent.com | token.actions.githubusercontent.com | \
		run-actions-*.actions.githubusercontent.com) ;;
	*)
		echo "Unexpected GitHub OIDC endpoint" >&2
		exit 1
		;;
esac
subject=$(curl --fail --silent --show-error --max-time 30 \
	--header "Authorization: bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" \
	"${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=sts.amazonaws.com" \
	| jq -er --arg repository_id "$GITHUB_REPOSITORY_ID" --arg run_id "$GITHUB_RUN_ID" \
		--arg run_attempt "$GITHUB_RUN_ATTEMPT" -f scripts/acceptance-oidc-subject.jq)
printf '%s\n' "$subject"
if [ -n "${GITHUB_ENV:-}" ]; then
	printf 'TF_VAR_run_subject=%s\n' "$subject" >> "$GITHUB_ENV"
fi
