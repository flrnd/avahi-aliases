#!/bin/bash

# Exercises alias registration and resolution using an unprivileged
# application process and the integration configuration fixtures.

set -euo pipefail

setpriv \
  --reuid=avahi-aliases \
  --regid=avahi-aliases \
  --init-groups \
  /workspace/bin/avahi-aliases \
  --config /workspace/integration/fixtures/aliases.conf &

pid=$!

trap 'kill "$pid" 2>/dev/null || true' EXIT

for alias in test-one test-two test-three; do
  echo "Resolving ${alias}.avahi-test.local"
  avahi-resolve-host-name -4 "${alias}.avahi-test.local"
done

kill -TERM "$pid"
wait "$pid"
trap - EXIT

echo "Graceful shutdown passed"
