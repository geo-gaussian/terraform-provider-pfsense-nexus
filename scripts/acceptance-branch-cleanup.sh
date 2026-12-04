#!/bin/sh
set -eu

: "${TF_VAR_run_id:?missing acceptance run identifier}"
: "${TF_VAR_account_id:?missing acceptance AWS account identifier}"
: "${RUNNER_TEMP:?missing temporary directory}"
case "$TF_VAR_run_id" in
	*[!0-9-]* | -* | *- | *--* | *-*-*)
		echo "Invalid acceptance run identifier" >&2
		exit 1
		;;
	*-*) ;;
	*)
		echo "Invalid acceptance run identifier" >&2
		exit 1
		;;
esac
account=$(aws sts get-caller-identity --query "$(cat scripts/acceptance-aws-account.jmespath)" --output text)
if [ "$account" != "$TF_VAR_account_id" ]; then
	echo "AWS credentials do not match the acceptance account" >&2
	exit 1
fi
result=0
ACCEPTANCE_TAG_CLEANUP_ONLY=1 scripts/acceptance-cleanup.sh || result=1
document="pfsense-nexus-acceptance-branch-$TF_VAR_run_id"
parameter="/pfsense-nexus-acceptance/branch/$TF_VAR_run_id"
error_file="$RUNNER_TEMP/acceptance-cleanup-error"
trap 'rm -f "$error_file"' 0 HUP INT TERM
if ! aws ssm delete-document --name "$document" --no-cli-pager 2> "$error_file"; then
	if ! grep -q '(InvalidDocument)' "$error_file"; then
		cat "$error_file" >&2
		result=1
	fi
fi
if ! aws ssm delete-parameter --name "$parameter" --no-cli-pager 2> "$error_file"; then
	if ! grep -q '(ParameterNotFound)' "$error_file"; then
		cat "$error_file" >&2
		result=1
	fi
fi
exit "$result"
