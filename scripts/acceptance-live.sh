#!/bin/sh
set -eu

pid=
plugin_pid=
stop_forward() {
	if [ -n "$plugin_pid" ]; then
		set -- $plugin_pid
		kill "$@" 2> /dev/null || true
		plugin_pid=
	fi
	if [ -n "$pid" ]; then
		kill "$pid" 2> /dev/null || true
		wait "$pid" 2> /dev/null || true
		pid=
	fi
}
trap stop_forward 0 HUP INT TERM

attempt=0
while [ "$attempt" -lt 60 ]; do
	status=$(aws ssm describe-instance-information \
		--filters "Key=InstanceIds,Values=$PFSENSE_RELAY_ID" \
		--query "$(cat scripts/acceptance-ssm-status.jmespath)" --output text)
	[ "$status" = Online ] && break
	attempt=$((attempt + 1))
	sleep 10
done
if [ "$status" != Online ]; then
	echo "SSM relay did not become available" >&2
	exit 1
fi

start_forward() {
	remote_port=$1
	local_port=$2
	aws ssm start-session --target "$PFSENSE_RELAY_ID" \
		--document-name AWS-StartPortForwardingSessionToRemoteHost \
		--parameters "host=$PFSENSE_FIREWALL_IP,portNumber=$remote_port,localPortNumber=$local_port" \
		> "$RUNNER_TEMP/acceptance-ssm.log" 2>&1 &
	pid=$!
	attempt=0
	while [ "$attempt" -lt 60 ]; do
		plugin_pid=$(pgrep -P "$pid" || true)
		[ -n "$plugin_pid" ] && return 0
		if ! kill -0 "$pid" 2> /dev/null; then
			echo "SSM port forwarding stopped unexpectedly" >&2
			return 1
		fi
		attempt=$((attempt + 1))
		sleep 1
	done
	echo "Session Manager plugin did not start" >&2
	return 1
}

wait_for_endpoint() {
	port=$1
	attempt=0
	while [ "$attempt" -lt 60 ]; do
		if ! kill -0 "$pid" 2> /dev/null; then
			echo "SSM port forwarding stopped unexpectedly" >&2
			return 1
		fi
		if curl --insecure --silent --output /dev/null --max-time 5 "https://127.0.0.1:$port/"; then
			return 0
		fi
		attempt=$((attempt + 1))
		sleep 10
	done
	echo "Appliance endpoint did not become available on local port $port" >&2
	return 1
}

start_forward 443 18443
wait_for_endpoint 18443
export PFSENSE_GUI_URL=https://127.0.0.1:18443
go run ./tools/acceptance-bootstrap
stop_forward

if [ "${ACCEPTANCE_BOOTSTRAP_ONLY:-0}" = 1 ]; then
	exit 0
fi

start_forward 8443 18444
wait_for_endpoint 18444
export TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 PFSENSE_ACC_USERNAME=admin PFSENSE_ACC_INSECURE=true
export PFSENSE_ACC_URL=https://127.0.0.1:18444
go run ./tools/acceptance-setup
export PFSENSE_ACC_COVERAGE=1 GOCOVERDIR="$RUNNER_TEMP/acceptance-coverage"
mkdir -p "$GOCOVERDIR"
result=0
selector='^TestAcc(FirewallAliasLifecycle|FirewallScheduleLifecycle|FirewallLimiterLifecycle|WireGuardLifecycle|'
selector="${selector}MDNSLifecycle|DataSources|EphemeralKeyPair|IsolatedLifecycles|FirewallALTQLifecycle)$"
go test -count=1 -run "$selector" -v . \
	|| result=1
go test -count=1 -run '^TestAccListResources$' -v ./internal/provider || result=1
exit "$result"
