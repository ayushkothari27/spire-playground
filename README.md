# SPIRE Control Room

A live web dashboard for a [SPIFFE](https://spiffe.io)/[SPIRE](https://github.com/spiffe/spire) deployment.
It runs a real SPIRE server, agent, and demo workloads in Docker, and shows what's happening in your browser.

## Features

- **Agents:** every attested agent, its attestation type, and when its certificate expires
- **Registration entries:** which selectors map to which SPIFFE ID, with SVID lifetimes
- **Live updates:** refreshes every 2 seconds; shows a clear banner if SPIRE becomes unreachable
- **Demo workloads:** a client and server talking over mTLS with 60-second certificates, plus an optional intruder

## Quick start

**Requirements:** Docker with Compose v2, and `make`. On macOS: `brew install colima docker docker-compose && colima start`.

```sh
make up        # build and start everything (about 2 minutes the first time)
open http://localhost:8080
make down      # stop and delete all state
```

Other commands: `make help`.

| Command | What it does |
|---|---|
| `make up` | Start SPIRE, register demo workloads, start the dashboard |
| `make down` | Stop everything and wipe SPIRE's data |
| `make logs` | Follow logs from all containers |
| `make intruder` | Start a workload the demo server rejects |
| `make test` | Run Go and frontend tests |
| `make lint` | Check formatting, `go vet`, and TypeScript types |

## How it works

```
 Browser ──HTTP──► control-room (Go) ──gRPC over unix socket──► SPIRE server admin API
                       │
                       └─ serves the React app embedded in the binary

 SPIRE agent ──Workload API──► demo-server / demo-client / demo-intruder
```

- The **Control Room** reads agents and entries through the SPIRE server's admin API, using the
  official [`spire-api-sdk`](https://github.com/spiffe/spire-api-sdk). It never shells out to the CLI.
- The **demo workloads** get X.509 SVIDs from the agent. The agent identifies them by Unix UID.

## Repository layout

```
cmd/control-room/     Entry point: loads config, wires dependencies, runs the HTTP server
internal/config/      Settings from environment variables, with validation
internal/spire/       SPIRE admin API client and the JSON types it returns
internal/api/         HTTP handlers, error handling, security headers, frontend serving
web/                  React + TypeScript frontend (embedded into the Go binary)
demo/cmd/workload/    Demo mTLS client/server that uses go-spiffe
deploy/               Dockerfile, docker-compose.yml, SPIRE server and agent configs
scripts/bootstrap.sh  Starts the stack in the order SPIRE needs
```

## Configuration

The Control Room reads environment variables. Defaults match `deploy/docker-compose.yml`.

| Variable | Default | Purpose |
|---|---|---|
| `CONTROL_ROOM_ADDR` | `:8080` | HTTP listen address |
| `SPIRE_SERVER_SOCKET` | `/run/spire/server/api.sock` | SPIRE server admin API socket |
| `CONTROL_ROOM_REQUEST_TIMEOUT` | `5s` | Timeout for each call to SPIRE |

## Security

This is a **local development tool**. It has read access to every identity in the SPIRE server and must
not be exposed to a network. The port is bound to `127.0.0.1` only.

## Troubleshooting

| Symptom | Fix |
|---|---|
| Red banner: "SPIRE server is unreachable" | Check `make logs`; run `make up` again |
| Agent logs `join token does not exist` | `make down && make up` |
| `Cannot connect to the Docker daemon` | Start Docker (`colima start` on macOS) |
