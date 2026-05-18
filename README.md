# Hermes Platform

A personal web app for spinning up multiple [Hermes](https://github.com/NousResearch/hermes-agent) Slack bot instances on your Mac. Each bot runs in its own Docker container with its own credentials, config, skills, and memory.

## What this is

- **One** React UI (Vite, port 5174) for managing bots.
- **One** Go backend (port 7878) that drives Docker Desktop.
- **N** Hermes containers, one per bot — each isolated, each with its own bind-mounted volume on disk.

```
~/Documents/hermes-platform/
├── data/platform.db                       — SQLite catalog
└── instances/<id>/                        — one per bot, bind-mounted into the container
    ├── .env                               — written by the UI; secrets live here
    ├── config.yaml                        — written by the UI
    ├── skills/learned/                    — written by the bot at runtime
    └── memories/                          — written by the bot at runtime
```

Hermes uses Slack **Socket Mode** (outbound WebSocket), so containers don't need port forwarding or public URLs to be Slack-reachable.

## Prerequisites

- macOS with **Docker Desktop running**
- **Go 1.22+**
- **Node 18+** / npm
- An OpenAI key + one Slack App per bot you want to run (BYO — the platform doesn't provision Slack apps; the UI tells you where to get every token).

## First run

```bash
# 1. Backend (terminal 1) — first run builds the Hermes Docker image (~5 min,
#    ~5 GB; only the first run is slow, subsequent runs are instant).
cd backend
go run ./cmd/server
# → listening on http://localhost:7878

# 2. Frontend (terminal 2)
cd frontend
npm install
npm run dev
# → Local: http://localhost:5174/
```

Open http://localhost:5174 in your browser.

## Day-to-day

- **List & status:** `/`
- **New instance:** `/new` — fill in the form (every secret field has an `i` info icon with a tooltip explaining where to get that token), submit → backend writes the `.env` + `config.yaml`, creates the container, starts it.
- **Detail:** `/instances/:id` — start / stop / restart / delete, edit secrets and config (save → click Restart to pick up changes), live log stream.

## Backup

A backup is a tarball of the volume directory:

```bash
tar czf ~/hermes-platform-$(date +%F).tar.gz -C ~/Documents hermes-platform
```

Restore by extracting back to `~/Documents/`. Bot-authored skills and memories survive.

## Layout

```
hermes-platform-app/
├── README.md
├── docs/superpowers/specs/2026-05-14-hermes-platform-design.md
├── backend/
│   ├── go.mod
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── api/         — HTTP + WebSocket
│   │   ├── docker/      — Docker Engine client wrapper
│   │   ├── instance/    — domain (.env / config.yaml rendering + lifecycle)
│   │   └── store/       — SQLite catalog
│   └── hermes-image/Dockerfile
└── frontend/
    ├── package.json
    └── src/
        ├── pages/       — InstanceList, CreateInstance, InstanceDetail
        ├── components/  — InstanceForm, LogStream, Field, InfoIcon
        ├── api.ts
        └── types.ts
```

## Troubleshooting

- **`docker not reachable`** on backend startup → Docker Desktop isn't running. Start it.
- **First request after `npm run dev` fails** → backend probably still building the Hermes image. Watch the backend terminal; it logs `Hermes image ready` when done.
- **Container exits with `invalid_auth` from Slack** → bot/app token is wrong. Re-check the values in the UI; Save; Restart.
- **Resetting everything:** stop the backend, `docker rm -f $(docker ps -aq --filter name=hermes-platform-)`, `rm -rf ~/Documents/hermes-platform`. Next backend start is fresh.
