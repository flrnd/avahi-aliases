#!/bin/bash

# The integration container runs without a service manager, we initialize D-Bus manually by ensuring a machine ID and runtime
# directory exist. Both D-Bus and Avahi run in the background, allowing the test runner to execute against them.

set -euo pipefail

dbus-uuidgen --ensure
mkdir -p /run/dbus
dbus-daemon --system --fork

avahi-daemon --daemonize

exec "$@"
