#!/bin/bash
# Hermes container entrypoint.
#
# Lifecycle model:
#   • DASHBOARD is the primary process. Container lives as long as the
#     dashboard lives. If dashboard exits, container exits and Docker's
#     restart policy brings it back.
#   • GATEWAY is best-effort. It runs Slack/Discord/etc. listeners. If
#     Slack tokens are blank or invalid the gateway exits — we IGNORE
#     that and keep the dashboard alive. The in-app chat works without
#     a messaging platform.
#
# Why this matters: with both processes treated as primary (`wait -n`),
# a missing Slack config killed the gateway, which killed the entrypoint,
# which killed the container — and dashboard was unreachable.

set -uo pipefail

cleanup() {
    [[ -n "${DASH_PID:-}" ]] && kill "$DASH_PID" 2>/dev/null || true
    [[ -n "${GW_PID:-}" ]]   && kill "$GW_PID" 2>/dev/null || true
    exit 0
}
trap cleanup TERM INT

# Best-effort gateway. Backgrounded; we don't wait on it.
hermes gateway run &
GW_PID=$!
echo "[entrypoint] gateway pid=$GW_PID (best-effort)"

# Primary dashboard. Backgrounded so we can wait on its PID specifically
# (so a dying gateway doesn't take us out via wait -n).
# --insecure: required to bind 0.0.0.0 (Hermes refuses non-loopback otherwise).
# --skip-build: web/dist is baked into the image; never npm-build at runtime.
hermes dashboard \
    --host 0.0.0.0 --port 9119 \
    --no-open --skip-build --tui --insecure &
DASH_PID=$!
echo "[entrypoint] dashboard pid=$DASH_PID on :9119 (primary)"

# Wait for dashboard ONLY. If gateway crashes we don't care.
wait "$DASH_PID"
EXIT=$?
echo "[entrypoint] dashboard exited with status $EXIT; container shutting down"
exit "$EXIT"
