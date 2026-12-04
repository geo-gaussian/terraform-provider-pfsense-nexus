#!/bin/sh
set -eu

: "${TF_VAR_run_id:?missing acceptance run identifier}"
: "${TF_VAR_run_subject:?missing run-specific OIDC subject}"
: "${TF_VAR_expires_at:?missing expiry}"
: "${ACCEPTANCE_VPC_ID:?missing acceptance VPC identifier}"
: "${PFSENSE_RELAY_ID:?missing relay identifier}"
: "${PFSENSE_FIREWALL_IP:?missing firewall address}"
: "${PFSENSE_ACC_PASSWORD:?missing appliance password}"
: "${RUNNER_TEMP:?missing temporary directory}"
: "${GITHUB_OUTPUT:?missing workflow output}"
document="pfsense-nexus-acceptance-branch-$TF_VAR_run_id"
parameter="/pfsense-nexus-acceptance/branch/$TF_VAR_run_id"
content="$RUNNER_TEMP/acceptance-session-document.json"
trap 'rm -f "$content"' 0 HUP INT TERM
jq -n --arg host "$PFSENSE_FIREWALL_IP" -f scripts/acceptance-ssm-document.jq > "$content"
aws ssm create-document --name "$document" --document-type Session --document-format JSON \
	--content "file://$content" \
	--tags "Key=Project,Value=pfsense-nexus-acceptance" "Key=AcceptanceVpc,Value=$ACCEPTANCE_VPC_ID" \
	"Key=RunId,Value=$TF_VAR_run_id" "Key=RunSubject,Value=$TF_VAR_run_subject" \
	"Key=ExpiresAt,Value=$TF_VAR_expires_at" --no-cli-pager > /dev/null
aws ssm put-parameter --name "$parameter" --type SecureString --value "$PFSENSE_ACC_PASSWORD" \
	--tags "Key=Project,Value=pfsense-nexus-acceptance" "Key=AcceptanceVpc,Value=$ACCEPTANCE_VPC_ID" \
	"Key=RunId,Value=$TF_VAR_run_id" "Key=RunSubject,Value=$TF_VAR_run_subject" \
	"Key=ExpiresAt,Value=$TF_VAR_expires_at" --no-cli-pager > /dev/null
printf 'relay=%s\ndocument=%s\nparameter=%s\n' "$PFSENSE_RELAY_ID" "$document" "$parameter" >> "$GITHUB_OUTPUT"
