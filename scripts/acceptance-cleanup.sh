#!/bin/sh
set -eu

: "${TF_VAR_run_id:?missing acceptance run identifier}"
: "${ACCEPTANCE_VPC_ID:?missing acceptance VPC identifier}"
: "${TF_VAR_account_id:?missing acceptance AWS account identifier}"
account=$(aws sts get-caller-identity --query "$(cat scripts/acceptance-aws-account.jmespath)" --output text)
if [ "$account" != "$TF_VAR_account_id" ]; then
	echo "AWS credentials do not match the acceptance account" >&2
	exit 1
fi
dir=tests/acceptance/aws/instances
result=0
if [ "${ACCEPTANCE_TAG_CLEANUP_ONLY:-0}" != 1 ] && [ -d "$dir/.terraform" ]; then
	terraform -chdir="$dir" destroy -auto-approve -input=false -no-color || result=1
fi
ids=$(aws ec2 describe-instances \
	--filters "Name=vpc-id,Values=$ACCEPTANCE_VPC_ID" "Name=tag:Project,Values=pfsense-nexus-acceptance" \
	"Name=tag:AcceptanceVpc,Values=$ACCEPTANCE_VPC_ID" "Name=tag:RunId,Values=$TF_VAR_run_id" \
	"Name=instance-state-name,Values=pending,running,stopping,stopped" \
	--query "$(cat scripts/acceptance-instance-ids.jmespath)" --output text) || exit 1
if [ -n "$ids" ] && [ "$ids" != None ]; then
	# AWS returns whitespace-separated instance IDs; no user input is evaluated as shell code.
	set -- $ids
	aws ec2 terminate-instances --instance-ids "$@" --no-cli-pager > /dev/null || result=1
	aws ec2 wait instance-terminated --instance-ids "$@" || result=1
fi
exit "$result"
