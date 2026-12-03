#!/bin/sh
set -eu

curl --fail --silent --show-error --location \
	--output "$RUNNER_TEMP/session-manager-plugin.deb" \
	https://s3.amazonaws.com/session-manager-downloads/plugin/latest/ubuntu_64bit/session-manager-plugin.deb
sudo -A dpkg -i "$RUNNER_TEMP/session-manager-plugin.deb"
