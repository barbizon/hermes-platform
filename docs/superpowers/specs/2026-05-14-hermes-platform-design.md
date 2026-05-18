# Hermes Platform — Design

**Status:** approved by user 2026-05-14
**Scope:** personal tool, single operator, runs on a Mac with Docker Desktop.

## Goal

A small web app that lets one person spin up and manage multiple Hermes bot
instances. Each instance is a Docker container running the Hermes daemon
(`hermes gateway run`) backed by a per-instance volume on the host so the
bot's memories and learned skills survive container restarts and can be
backed up by a single `tar`.

The reference Hermes project is `~/Documents/hermes_support_agent/`.

## Non-goals (v1)

- Multi-user, auth, RBAC.
- Slack-App provisioning (BYO tokens).
- In-app editor for `memories/*.md` or `skills/*/SKILL.md` (edit with vim).
- CPU/memory limits, scaling, scheduling.
- Cloud deployment.

## Architecture

```
┌──────────────┐   HTTP/WS    ┌──────────────────┐   Docker Engine API
│ React UI     │ <──────────> │ Go backend       │ <─────────────────> Docker Desktop
│ (Vite, 5174) │              │ (HTTP, 7878)     │
└──────────────┘              └──────────────────┘
                                      │
                                      ├── SQLite: ~/Documents/hermes-platform/data/platform.db
                                      │
                                      └── Per-instance bind-mount:
                                          ~/Documents/hermes-platform/instances/<id>/
                                              ├── .env
                                              ├── config.yaml
                                              ├── skills/
                                              └── memories/
                                                  (mounted into container at /root/.hermes/)
```

### Slack reachability
Hermes uses Slack **Socket Mode** — an outbound WebSocket from the bot to
Slack. Containers therefore need only egress; no port exposure, no public
URL, no ingress NAT. This is what makes the "one container per bot, on a
laptop" model actually work.

## Components

### Backend (Go)
- `cmd/server/main.go` — entrypoint; ensures the Hermes image is built on
  first run, opens DB, starts HTTP server.
- `internal/store` — SQLite wrapper. One table `instances` (id, name,
  container_id, created_at, updated_at).
- `internal/instance` — instance domain: list, create, update, start,
  stop, restart, delete; rendering `.env` and `config.yaml` from typed
  structs.
- `internal/docker` — thin wrapper over `github.com/docker/docker/client`
  (run/stop/remove/logs/inspect).
- `internal/api` — chi router, REST handlers, WebSocket log stream.

### Frontend (React + Vite + TypeScript)
- Three pages: instance list, create/edit form, instance detail.
- Each secret field has an **info icon** that opens a tooltip explaining
  where to obtain that token (Slack app dashboard, OpenAI key page, etc.).
- Live log tail via WebSocket on the detail page.

### Hermes Docker image
- Base: `python:3.11-slim` + `git`, `curl`, `ca-certificates`, `bash`.
- Runs the upstream NousResearch installer at build time.
- Entrypoint: `hermes gateway run`.
- Reads `/root/.hermes/.env` and `/root/.hermes/config.yaml` (the
  bind-mounted volume).

## Data model

```
instances (
  id          TEXT PRIMARY KEY,    -- short slug, also used as container name suffix and volume dir
  name        TEXT NOT NULL,       -- human label
  container_id TEXT,               -- last known docker container id (may be empty)
  created_at  DATETIME,
  updated_at  DATETIME
)
```

Secrets and config are NOT stored in SQLite. They live on disk in
`instances/<id>/.env` and `instances/<id>/config.yaml`. SQLite is just a
catalog.

## Lifecycle operations

| Action  | Effect |
|---------|--------|
| Create  | Insert row, write `.env` + `config.yaml` + create `skills/`, `memories/` dirs, build+start container, save container id |
| Update  | Re-write `.env` / `config.yaml`. Caller restarts container if needed. |
| Start   | `docker start <container_id>` (recreate if missing) |
| Stop    | `docker stop <container_id>` |
| Restart | stop + start |
| Delete  | docker rm -f, then `rm -rf instances/<id>/` (UI shows backup-first warning) |
| Logs    | `docker logs --follow --tail=200` streamed via WebSocket |

## HTTP API

```
GET    /api/instances              list
POST   /api/instances              create
GET    /api/instances/:id          detail (with rendered env + config)
PATCH  /api/instances/:id          update (env and/or config)
POST   /api/instances/:id/start    start
POST   /api/instances/:id/stop     stop
POST   /api/instances/:id/restart  restart
DELETE /api/instances/:id          delete (volume too)
GET    /api/instances/:id/status   container status
GET    /api/instances/:id/logs/ws  websocket log stream
```

## Form sections (per instance)

1. **Identity**: name, instance id (auto from name)
2. **OpenAI**: `OPENAI_API_KEY`
3. **Slack** (required): bot token, app token, allowed users, home channel id, home channel name
4. **Coralogix** (optional): api key, endpoint
5. **Zendesk / Groove BO / Company API / Platform Client / Code root** (all optional)
6. **Hermes config**: model, `reasoning_effort`, `max_turns`, `memory_char_limit`, channel skill bindings, disabled toolsets

Every secret field has an info-icon tooltip. Required fields are validated
client-side before submit.

## Error handling

- Docker engine unreachable on startup → backend exits with a clear
  message ("is Docker Desktop running?").
- Container fails to start → instance is created in DB but marked as
  stopped; user can inspect logs and Retry.
- Volume directory write fails (e.g., perms) → return 500 with the
  underlying error; UI surfaces it.
- Editing an instance while running does not auto-restart; the UI shows a
  "restart needed" banner.

## Testing

- Backend: go test for store + instance file rendering. Docker integration
  is exercised by the manual end-to-end smoke (no CI).
- Frontend: hand-tested in browser.

## Open follow-ups (deferred)

- Slack App Manifest one-click installer (was option C in brainstorming).
- In-UI memory editor.
- Resource limits per container.
- Backup button in UI.
