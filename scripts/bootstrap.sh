#!/usr/bin/env bash
# Starts the whole stack in the order SPIRE needs:
#   1. SPIRE server
#   2. Trust bundle + one-time join token for the agent
#   3. SPIRE agent
#   4. Control Room
#
# Safe to re-run: an existing join token is reused.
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

step "Building and starting Control Room"
compose up -d --build --wait control-room

printf '\nReady: http://localhost:8080\n'
