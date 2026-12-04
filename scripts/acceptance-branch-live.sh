#!/bin/sh
set -eu

: "${PFSENSE_RELAY_ID:?missing relay identifier}"
: "${ACCEPTANCE_DOCUMENT:?missing session document}"
: "${ACCEPTANCE_PARAMETER:?missing password parameter}"
: "${RUNNER_TEMP:?missing temporary directory}"
pid=
plugin_pid=
stop_forward() {
	if [ -n "$plugin_pid" ]; then
		set -- $plugin_pid
		kill "$@" 2> /dev/null || true
	fi
	if [ -n "$pid" ]; then
		kill "$pid" 2> /dev/null || true
		wait "$pid" 2> /dev/null || true
	fi
}
trap stop_forward 0 HUP INT TERM
PFSENSE_ACC_PASSWORD=$(aws ssm get-parameter --name "$ACCEPTANCE_PARAMETER" --with-decryption \
	--query "$(cat scripts/acceptance-parameter-value.jmespath)" --output text)
if [ -z "$PFSENSE_ACC_PASSWORD" ] || [ "$PFSENSE_ACC_PASSWORD" = None ]; then
	echo "The disposable appliance password is missing" >&2
	exit 1
fi
printf '::add-mask::%s\n' "$PFSENSE_ACC_PASSWORD"
export PFSENSE_ACC_PASSWORD
aws ssm start-session --target "$PFSENSE_RELAY_ID" --document-name "$ACCEPTANCE_DOCUMENT" \
	--parameters localPortNumber=18444 > "$RUNNER_TEMP/acceptance-ssm.log" 2>&1 &
pid=$!
attempt=0
while [ "$attempt" -lt 60 ]; do
	plugin_pid=$(pgrep -P "$pid" || true)
	if [ -n "$plugin_pid" ] \
		&& curl --insecure --silent --output /dev/null --max-time 5 https://127.0.0.1:18444/; then
		break
	fi
	if ! kill -0 "$pid" 2> /dev/null; then
		echo "SSM port forwarding stopped unexpectedly" >&2
		exit 1
	fi
	attempt=$((attempt + 1))
	sleep 5
done
if [ "$attempt" -ge 60 ]; then
	echo "Nexus endpoint did not become available" >&2
	exit 1
fi
export TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 PFSENSE_ACC_USERNAME=admin PFSENSE_ACC_INSECURE=true
export PFSENSE_ACC_URL=https://127.0.0.1:18444
cd target
available=$(go test -list '^TestAcc' .)
for name in TestAccFirewallAliasLifecycle TestAccFirewallScheduleLifecycle TestAccFirewallLimiterLifecycle \
	TestAccWireGuardLifecycle TestAccMDNSLifecycle TestAccDataSources TestAccEphemeralKeyPair; do
	if ! printf '%s\n' "$available" | grep -Fxq "$name"; then
		echo "Required acceptance test $name is missing from the target branch" >&2
		exit 1
	fi
done
available=$(go test -list '^TestAccListResources$' ./internal/provider)
if ! printf '%s\n' "$available" | grep -Fxq TestAccListResources; then
	echo "Required list-resource acceptance test is missing from the target branch" >&2
	exit 1
fi
result=0
selector='^TestAcc(FirewallAliasLifecycle|FirewallScheduleLifecycle|FirewallLimiterLifecycle|WireGuardLifecycle|'
selector="${selector}MDNSLifecycle|DataSources|EphemeralKeyPair)$"
go test -count=1 -run "$selector" -v . || result=1
go test -count=1 -run '^TestAccListResources$' -v ./internal/provider || result=1
exit "$result"
