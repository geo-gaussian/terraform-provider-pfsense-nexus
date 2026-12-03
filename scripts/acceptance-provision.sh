#!/bin/sh
set -eu

umask 077
password=$(openssl rand -hex 24)
printf '::add-mask::%s\n' "$password"
printf 'TF_VAR_password=%s\n' "$password" >> "$GITHUB_ENV"
printf 'PFSENSE_ACC_PASSWORD=%s\n' "$password" >> "$GITHUB_ENV"
printf 'TF_VAR_expires_at=%s\n' "$(date -u -d '+3 hours' '+%Y-%m-%dT%H:%M:%SZ')" >> "$GITHUB_ENV"
