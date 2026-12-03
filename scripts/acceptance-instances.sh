#!/bin/sh
set -eu

dir=tests/acceptance/aws/instances
terraform -chdir="$dir" init -input=false -lockfile=readonly
terraform -chdir="$dir" apply -auto-approve -input=false -no-color
printf 'PFSENSE_RELAY_ID=%s\n' "$(terraform -chdir="$dir" output -raw relay_id)" >> "$GITHUB_ENV"
printf 'PFSENSE_RELAY_IP=%s\n' "$(terraform -chdir="$dir" output -raw relay_private_ip)" >> "$GITHUB_ENV"
printf 'PFSENSE_FIREWALL_IP=%s\n' "$(terraform -chdir="$dir" output -raw firewall_private_ip)" >> "$GITHUB_ENV"
