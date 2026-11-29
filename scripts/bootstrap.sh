#!/usr/bin/env bash
# Starts the whole stack in the order SPIRE needs:
#   1. SPIRE server
#   2. Trust bundle + one-time join token for the agent
#   3. SPIRE agent
#   4. Registration entries for the demo workloads
#   5. Control Room and demo workloads
#
# Safe to re-run: existing tokens and entries are reused.
set -euo pipefail

cd "$(dirname "$0")/../deploy"

compose() { docker compose "$@"; }
server()  { compose exec -T spire-server /opt/spire/bin/spire-server "$@" -socketPath /run/spire/server/api.sock; }
step()    { printf '\n==> %s\n' "$*"; }

step "Starting SPIRE server"
compose up -d --wait spire-server

step "Writing trust bundle for the agent"
# Rewritten every run, because the CA changes whenever the server's data is wiped.
compose exec -T spire-server /opt/spire/bin/spire-server bundle show -socketPath /run/spire/server/api.sock > spire/bootstrap.crt

if [[ ! -f .env ]]; then
  step "Creating a one-time join token (saved in deploy/.env)"
  # The alias gives the agent a stable parent ID for registration entries.
  token=$(server token generate -spiffeID spiffe://example.org/agent | awk '{print $2}')
  echo "JOIN_TOKEN=${token}" > .env
fi

step "Starting SPIRE agent"
compose up -d --wait spire-agent

step "Registering demo workloads"
register() {
  local id=$1 uid=$2
  if server entry show -spiffeID "$id" | grep -q "Entry ID"; then
    echo "   $id (already registered)"
  else
    # 60s certificates so rotation is visible in the dashboard.
    server entry create -parentID spiffe://example.org/agent \
      -spiffeID "$id" -selector "unix:uid:${uid}" -x509SVIDTTL 60 >/dev/null
    echo "   $id  <-  unix:uid:${uid}"
  fi
}
register spiffe://example.org/server   1001
register spiffe://example.org/client   1002
register spiffe://example.org/intruder 1003

step "Building and starting Control Room and demo workloads"
compose up -d --build --wait control-room demo-server demo-client

printf '\nReady: http://localhost:8080\n'
