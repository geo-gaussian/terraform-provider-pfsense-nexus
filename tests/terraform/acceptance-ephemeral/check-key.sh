#!/bin/sh
set -eu
exec "$PFSENSE_EPHEMERAL_TEST_BINARY" -test.run=^TestEphemeralKeyHelper$
