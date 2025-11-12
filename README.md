# StandupFlow

Privacy-first, self-hosted automated standup generator. Backend: Go (Fiber + Gorm + SQLite). Frontend: Nuxt 3. Integrates with GitHub, Jira Cloud, Linear. No external AI.

## Features
 - GitHub aggregation: merged PRs, reviewed PRs, commits in last 24h
 - Jira and Linear updates
 - Deterministic draft template with edit before posting
 - Slack posting via incoming webhook and copy to clipboard
 - Tokens encrypted at rest (AES-GCM, 32-byte key)
 - Drafts auto-pruned after 7 days

## Quickstart
1. Clone repo and create `.env` from `.env.example` at project root. Set:
   - `ENCRYPTION_KEY`: base64-encoded 32 bytes (e.g., run `openssl rand -base64 32`)
   - `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`: from your GitHub OAuth App
   - `GITHUB_OAUTH_CALLBACK_URL`: `http://localhost:8080/api/auth/github/callback`
   - `SLACK_WEBHOOK_URL`: optional
2. Copy `backend/.env.example` to `backend/.env` if running backend standalone.
3. Run `docker-compose up --build`.
4. Open `http://localhost:3000`. Go to Integrations and click GitHub login, then add Jira/Linear tokens.
5. Generate and edit a draft, then post to Slack or copy to clipboard.

## GitHub OAuth App Setup
1. Go to GitHub Settings → Developer settings → OAuth Apps → New OAuth App.
2. Set Homepage URL to `http://localhost:3000`.
3. Set Authorization callback URL to `http://localhost:8080/api/auth/github/callback`.
4. Save Client ID and Client Secret to `.env`.

## Development (optional)
Backend:
 - `cd backend && go run ./cmd/server`
 - `go test ./...`

Frontend:
 - `cd frontend && npm i && npm run dev`

## Architecture
 - Fiber app exposes `/api` endpoints for auth, integrations, drafts, output.
 - Gorm with SQLite stores users, encrypted tokens, drafts.
 - AES-GCM key from `ENCRYPTION_KEY` encrypts provider tokens.
 - Nuxt 3 consumes backend via `API_BASE`.

## Deployment
 - Docker images build for backend and frontend.
 - Works on Render, Fly.io, Railway with free tiers.