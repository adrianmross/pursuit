# Pursuit

Simple yet powerful job-application tracker. Get started at [hirepursuit.app](https://hirepursuit.app) or self-host if you're built like that. Best leveraged with always-on/personal agents.

SQLite is the default auto-created database for local storage. Switch to postgres when you run more than one replica which is overkill for individual use.

OSS and under MIT. Copyright Adrian Ross. See [LICENSE](LICENSE).

## Quick start

```bash
brew install adrianmross/tap/pursuit
pursuit serve
```

Linux and Windows binaries, and the browser extension zip, are on [GitHub Releases](https://github.com/adrianmross/pursuit/releases). To build from source you need Go 1.26 and Node 22: `make build` builds the embedded dashboard and docs, then `bin/pursuit`.

With no database URL the daemon creates `~/.local/share/pursuit/pursuit.db` and listens on `:8787`. The first start logs a bootstrap token once. Save it. It is not written to disk.

In `devenv shell`, `pursuit-dev` runs it through [portless](https://github.com/portless-dev/portless) instead, giving it a stable `https://pursuit.localhost` URL (`$PORT` overrides the listen address; `PURSUIT_ADDR` still wins if both are set). To work on the dashboard, `pursuit-preview` runs `next dev` with hot reload in front of the Go API instead, at `https://<branch>.pursuit.localhost` for a worktree (portless adds the branch itself), so edits show up without rebuilding the embedded export. `pursuit-preview up` runs it detached and prints the URL once the dashboard and API answer; `down` stops it, `status` lists every preview on the machine, and `logs` follows this one. Each worktree has its own, so several run at once. The detach, wait and stop part is `scripts/devserver.sh`, which has nothing pursuit-specific in it: for any Next.js app, `devserver.sh up -- portless run next dev` gives the same, and a worktrunk alias (`preview = "bash scripts/devserver.sh up -- portless run next dev"` under `[aliases]` in `.config/wt.toml`) makes it `wt preview`.

```bash
export PURSUIT_TOKEN=pst_...
export PURSUIT_SERVER=http://127.0.0.1:8787
pursuit import seed
pursuit list --status to_apply --fields id,company,title,status
```

Or sign the CLI in through the dashboard instead of exporting a token. `pursuit auth login` opens the dashboard's `/authorize` page; sign in, check the scopes, and approve. On a machine with no browser (SSH, no display) or with `--device`, it prints a short code; type it at `/device` yourself (links never pre-fill it). The token is stored per server in the OS keyring (macOS Keychain or Linux Secret Service) or, without one, in `~/.config/pursuit/credentials.json` (mode 0600). It gets `read` and `write`, or less with `--scope read`. It never gets `approve`: approving stays in the dashboard, or in an approve token you mint yourself and pass as `PURSUIT_TOKEN`. `PURSUIT_TOKEN` and `--token` still win over a stored login. Any process running as you that calls the CLI without them, an agent included, uses the stored login; that is at most `read,write`, the same as an agent token. A Keychain item written by `/usr/bin/security` can be read back by any process running as your user, so on macOS it protects no better than the 0600 file against a local agent.

```bash
pursuit auth login --server http://127.0.0.1:8787
pursuit auth status
pursuit auth logout
```

A Vercel deployment behind Deployment Protection redirects the CLI to Vercel's login before it reaches Pursuit. Create a Protection Bypass for Automation secret (Project Settings, Deployment Protection) and give it to the CLI as `PURSUIT_VERCEL_BYPASS` or `"vercel_bypass"` in `~/.config/pursuit/config.json`. The CLI sends it only alongside a Pursuit token, or on the `/v1/auth/*` calls that mint one, so the secret alone never reaches the dashboard as the `PURSUIT_TRUST_PROXY_AUTH` owner. Every request still needs a token, so it gets that token's scopes.

Applicant answers and the résumé file stay outside the repo:

```bash
export PURSUIT_PROFILE=$HOME/.config/pursuit/profile.json
export PURSUIT_RESUME_FILE=$HOME/.config/pursuit/resume.pdf
export PURSUIT_CONTACT_EMAIL=you@example.com
```

`profile.json` is `{"answers": {"email": "...", "work_authorization": "..."}}`. Keys match form questions after lowercasing and turning other characters into underscores (`why_us`, `cover_letter`).

On a server with no local disk (Vercel), upload the résumé instead. Prepare attaches the newest `base_resume` document and only falls back to `PURSUIT_RESUME_FILE`. The dashboard does the same on its Profile page.

```bash
pursuit documents add --kind base_resume --file resume.pdf
```

To keep notes files in an Obsidian vault on the same computer, set `PURSUIT_OBSIDIAN_VAULT` to its folder and pick Obsidian in Settings, Notes. The vault then holds the only copy.

## Verifying a release

Every release archive and the extension zip from [GitHub Releases](https://github.com/adrianmross/pursuit/releases) carries a signed build provenance attestation. Check a download with the GitHub CLI:

```bash
gh attestation verify pursuit_<ver>_<os>_<arch>.tar.gz -R adrianmross/pursuit
```

The same files, `checksums.txt` included, are also on GHCR as an OCI artifact (not a container image). `latest` is the newest release that is not a pre-release. Pull them with [ORAS](https://oras.land):

```bash
oras pull ghcr.io/adrianmross/pursuit-release:<ver>
```

## Browser extension

`extension/` is a Manifest V3 extension. On a job posting or application form it shows a hire pursuit tab on the right edge of the page (or press Alt+Shift+P). The panel saves the posting, shows its status with the progress mark as its logo, fills the form from your profile and that application's prepared answers, and attaches your résumé. It does not crawl, and it never clicks Submit.

Build it once (Node 22), then load the unpacked `extension/dist` directory:

```bash
cd extension
npm install
npm test
npm run build
```

`npm run e2e` loads the built extension in Chromium against a real `pursuit serve` (it compiles `./cmd/pursuit`, so run `make web` first) and walks both paths: a person saving and filling, and an agent claiming approved work with the CLI and driving the same panel.

Chrome: open `chrome://extensions`, turn on Developer mode, choose Load unpacked, and select `extension/dist`. Firefox (untested; the e2e covers Chromium only): open `about:debugging#/runtime/this-firefox`, choose Load Temporary Add-on, and select `extension/dist/manifest.json`.

Pair it from the popup with the server URL (`http://127.0.0.1:8787`) and a token that has `write` and not `approve`. Mint that token with `pursuit tokens create`. Pairing checks the token against `GET /v1/me` before it is saved.

The daemon only answers the extension when the origin is allowed:

```bash
export PURSUIT_CORS_ORIGINS='chrome-extension://*,moz-extension://*'
pursuit serve
```

Use the extension's real id (`chrome-extension://<id>`) instead of the wildcard if you want a tighter list. Save job creates a `to_apply` application and dedupes on the posting URL (a form at `/apply` or `/application` finds its posting). Autofill fills text fields, selects, radio groups, and typeahead selects, then attaches the application's `resume_pdf` artifact or, failing that, your newest `base_resume` document. Fields it could not answer are outlined; the panel walks you through them one at a time, and Save my answer stores each as a standing answer. Each fill is recorded on the application as an event, so an agent following along with `pursuit` sees what was left. After you submit, Mark applied moves a hand-applied role to Applied; approved roles are completed by the agent holding the submit work.

What the extension copies from other trackers, and what it skips, is in [docs/inspiration.md](docs/inspiration.md).

## Postgres

```bash
export PURSUIT_DATABASE_URL='postgres://pursuit:pursuit@127.0.0.1:5432/pursuit?sslmode=disable'
pursuit serve
```

Use `sslmode=require` for Neon. Two replicas can share one Postgres database. Queue claims use `SELECT ... FOR UPDATE SKIP LOCKED`. The link sweep takes a Postgres advisory lock so only one replica checks postings.

`devenv up --profile postgres` starts Postgres and two replicas on ports 8787 and 8788. `docker compose up --build` runs the same stack in Docker; `docker-compose.yml` is generated from `devenv.nix` (`devenv tasks run dev:compose`).

## Dev environment (devenv)

[devenv](https://devenv.sh) sets up Go 1.26, Node 22, GoReleaser, actionlint and `changelogger`. Enter it with `devenv shell`. The `.envrc` does not activate it on `cd` unless `DIRENV_WARM=1` is set; background warm-ups and agent hooks set that to load it through direnv. `pursuit serve` still defaults to SQLite.

```bash
devenv shell
pursuit-run                      # builds the web assets and the binary, then serves
devenv tasks run dev:validate    # tests, vet, extension tests, release config checks
```

Add `--profile postgres` to run a local Postgres and two replicas (8787, 8788) against it. Add `postgres` at the end to start only the database:

```bash
devenv up --profile postgres            # Postgres + pursuit-a + pursuit-b
devenv up --profile postgres postgres   # Postgres only, exports PURSUIT_DATABASE_URL
```

`devenv container build serve` builds an OCI image from a Linux binary you build first with `make linux`. On macOS that needs a Linux builder. CI builds it on every push. The `Dockerfile` builds the same image with plain Docker.

Add `--profile neon` to point at an existing Neon database. Put the connection string in a git-ignored `.env.neon` (`PURSUIT_DATABASE_URL=postgres://...neon.tech/...?sslmode=require`), which devenv loads automatically:

```bash
devenv shell --profile neon
```

## Dashboard

Fastest path: `make run` (builds the embedded web assets, then the binary, then serves), then open `http://127.0.0.1:8787/` and paste the bootstrap token the first start printed. No database setup needed; it uses SQLite by default.

`pursuit serve` embeds a small web dashboard and serves it at the same address as the API, `http://127.0.0.1:8787/`. The pages are static files in the binary. They call the REST API and do not have a private backend.

Open that URL and paste a token once. The server checks it and keeps it in an httpOnly `pursuit_session` cookie, so page scripts never see it. Writes made with that cookie must come from the dashboard's own origin. A dashboard served from another origin than its API (`NEXT_PUBLIC_PURSUIT_API_URL`) keeps the token in `localStorage` instead and sends it as `Authorization: Bearer`. A read token can browse. Approve and Reject need the `approve` scope. Re-checking a posting needs `write`. The bootstrap token has all three. On localhost the page and the API share an origin, so you do not set `PURSUIT_CORS_ORIGINS` for the dashboard.

The pipeline lists applications with status filters, search, and sorting. An application page shows the posting, notes, history, and prepared artifacts. The approval queue lists `awaiting_review` work. Approve calls `POST /v1/approvals`, which marks the application `approved` and does not submit the form. Reject calls `POST /v1/approvals/reject`, which marks it `withdrawn` and does not submit either. Link health lists postings the checker marked closed and postings whose status changed since the previous check. Re-check calls the existing link endpoints.

The UI is plain HTML, CSS, and JavaScript, with no build step, so those files embed in the one binary and call the JSON API.

## Deploy to Vercel

The same dashboard and API can run as one Go function on Vercel, with Neon Postgres from the Vercel Marketplace. This does not change `pursuit serve`. With the variables below unset, the binary still uses its own database URL, still requires a Pursuit token, and still runs the link checker in the daemon.

With `PURSUIT_TENANT_MODE=multi`, any verified email that signs in gets its own account. Set `PURSUIT_SIGNUPS=closed` to pause that: existing users still sign in, a new email gets `403 sign-ups are paused`, and the dashboard hides "Create an account". Neon Auth's own switch (`neon neon-auth config email-password update --disable-sign-up true`) stops new email/password accounts at the source; the pursuit toggle also covers social and OIDC sign-ins.

Document files go to an S3 bucket when `PURSUIT_S3_BUCKET` is set, with `PURSUIT_S3_ENDPOINT` (default AWS; `http://` for a local server), `PURSUIT_S3_REGION`, `PURSUIT_S3_ACCESS_KEY_ID` and `PURSUIT_S3_SECRET_ACCESS_KEY` (or the usual `AWS_` variables), and `PURSUIT_S3_PATH_STYLE=true` for MinIO, RustFS and similar. Without it they stay in the database. Files already uploaded stay where they are, so turning a bucket on later doesn't move them. If the bucket is later removed, opening a file stored there returns a conflict, and the server still works. The bucket must already exist: the server never creates it, and an upload to a missing bucket fails with an error in the server log naming it. For local work, `devenv up --profile s3` runs MinIO with a `pursuit` bucket and sets these variables.

Premium features and plans are parked for now. Settings shows smart search, tailored documents and Plus as coming soon and disabled, no endpoint behind them works, and Stripe stays unconfigured even with `STRIPE_SECRET_KEY` set, until `PURSUIT_PREMIUM_FEATURES=on`. Plans are sold through Stripe when `STRIPE_SECRET_KEY` is set (with `STRIPE_PRICE_ID` for the plan's price); leave it unset (self-hosted) and every feature the server is set up for is included. In Stripe, create one Feature per pursuit feature with the same lookup key (`smart_search`, `tailored_documents`), attach them to the plan's product, and turn on "limit customers to one subscription". Point a webhook at `/v1/billing/webhook` with the subscription, invoice, `checkout.session.completed` and `entitlements.active_entitlement_summary.updated` events, and set its signing secret as `STRIPE_WEBHOOK_SECRET`. That path takes no token, so exempt it from Deployment Protection. Every delivery only says whose plan to re-read: the server fetches the subscription and active entitlements from Stripe and overwrites its copy. Each user turns experimental features on in Settings › Experimental, and the API refuses a feature that is off, unpaid or unconfigured with `403 feature_unavailable`.

Turn on Deployment Protection and choose Vercel Authentication so preview deployments are private to you. `PURSUIT_TRUST_PROXY_AUTH=vercel` is safe only in that case. It is off unless that exact value is set, and it is honored only on preview deployments (`VERCEL_ENV=preview`). Production ignores it and needs a real sign-in: a token, Google or another OIDC provider, or Better Auth.

Production finds its own public URL. With `PURSUIT_SERVER` unset, it uses `VERCEL_PROJECT_PRODUCTION_URL`, which Vercel sets to the shortest custom domain once you add one. Moving to a new domain needs no Pursuit env change. Outside Pursuit, you still update the OIDC provider's redirect URI (`https://<domain>/v1/auth/<provider>/callback`) and any Better Auth trusted origins, run `pursuit auth login` again (stored logins are per server URL), and point the extension at the new URL.

With Better Auth (Neon Auth, `NEXT_PUBLIC_NEON_AUTH_URL` at build time), the dashboard's sign-in card has email and password, a verification code on first sign-in, and "Forgot password?": it emails a 6-digit code, you set a new password, and you are signed in. Codes work with Neon's shared sender; nothing extra to configure.

Passkeys are pursuit's own (WebAuthn in the Go server), not Neon Auth's, so they work for `pursuit serve` too. They are off until `PURSUIT_WEBAUTHN_RP_ID` is set. Then a signed-in user adds one under Settings, Account, Passkeys, and the sign-in page shows "Sign in with a passkey". It signs in an existing account only, never creates one, and gives the same `pursuit_session` cookie with a `login` token as the other sign-ins (`__Host-pursuit_session` over HTTPS). A dashboard sign-in lapses after 30 days unused or 90 days in total. Once you have a passkey, approving, minting an approve token, and changing passkeys need a passkey sign-in from the last 15 minutes; the dashboard asks for it and retries. The password or token stays the fallback: lose every passkey and you sign in that way, then remove the old passkey. A passkey only works on the RP ID it was made under, so moving to a new domain retires every passkey made for the old one.

### Environment

| Name | Required | Value |
| --- | --- | --- |
| `DATABASE_URL` | yes, unless `POSTGRES_URL` is set | Neon connection string. Read first. `postgres://` or `postgresql://`. Use `sslmode=require` for Neon. A SQLite URL is rejected. |
| `POSTGRES_URL` | fallback | Used only when `DATABASE_URL` is empty. The Marketplace usually sets both. |
| `PURSUIT_TRUST_PROXY_AUTH` | previews only | `vercel`, set for the Preview environment. A request with no Pursuit token or session is the single owner and has `read`, `write`, and `approve`; its writes must come from the dashboard's own origin. A request that sends `Authorization: Bearer` is still that token, so the CLI and agents keep using scoped tokens. Any other value, and any non-preview deployment, is ignored. |
| `PURSUIT_SERVER` | no | The public URL, when it isn't the one Vercel reports (see above). Used for OIDC redirect URIs. |
| `PURSUIT_DEMO_MODE` | no | `true` offers "Try it without an account": each visitor gets a throwaway tenant with the example data, removed after 24 hours by the daily cron (`/v1/cron/links`) on Vercel. Works with local `pursuit serve` too, where nothing sweeps them. Never set it on a deployment with real data. |
| `PURSUIT_FIXED_TIME` | no | Freezes the server clock at an RFC 3339 time such as `2026-11-09T15:00:00Z`, so the example data has the same dates on every run. For recording demos and screenshots with `pursuit serve`; never set it on a deployment people use. |
| `PURSUIT_CORS_ORIGINS` | for the browser extension | Comma-separated origins allowed to call the API from a browser, e.g. `chrome-extension://*,moz-extension://*`. Unset, the extension can't pair with this deployment. |
| `PURSUIT_WEBAUTHN_RP_ID` | for passkeys | The passkey domain, e.g. `hirepursuit.app` (`localhost` for local `pursuit serve`). Unset turns passkeys off, which keeps preview deployments off. Permanent for every passkey made under it. |
| `PURSUIT_WEBAUTHN_ORIGINS` | no | Comma-separated origins a passkey ceremony may come from, e.g. `https://hirepursuit.app`. Defaults to the public URL. Each must be the RP ID or a subdomain of it. The same two variables (or `webauthn_rp_id` and `webauthn_origins` in the config file) work for `pursuit serve`, where the default is `PURSUIT_SERVER`. |
| `PURSUIT_NO_DOCS` | no | `true` stops serving the embedded docs at `/docs` (the same variable works for `pursuit serve`). |
| `PURSUIT_CF_BEACON_TOKEN` | no | Cloudflare Web Analytics site token. Read at build time to embed the beacon in the dashboard, and at runtime to allow it in the CSP. Unset means no analytics script. |
| `PURSUIT_SENTRY_DSN` | no | Sentry DSN. Set, the function reports panics and 5xx responses (route, status, request id, stack; no headers, cookies, query or bodies). Unset sends nothing. |
| `PURSUIT_WEB_SENTRY_DSN` | no | Sentry DSN for the dashboard's browser errors. Read at build time (`scripts/vercel-build.sh`) and at runtime to allow it in the CSP. Unset sends nothing. |
| `PURSUIT_POSTHOG_KEY`, `PURSUIT_POSTHOG_HOST` | no | PostHog project key and API host (default `https://us.i.posthog.com`) for page views and a few named events, with no cookies, storage or replay. Build time plus runtime CSP. Unset sends nothing. |
| `CRON_SECRET` | yes, for the daily link check | A long random secret. Vercel Cron sends `GET /v1/cron/links` with `Authorization: Bearer <CRON_SECRET>`. There is no background checker on Vercel. A missing or wrong secret is 401, including when proxy auth is on. |

Optional: `PURSUIT_BOOTSTRAP_TOKEN` chooses the owner token created on the first cold start. `PURSUIT_OWNER_NAME`, `PURSUIT_OWNER_EMAIL`, and `PURSUIT_BOOTSTRAP_NAME` override the owner defaults on that first start. Behind `PURSUIT_TRUST_PROXY_AUTH=vercel`, the owner can change their email later under Settings, Account. If you leave the bootstrap token unset, the generated secret is written once to the function log.

The function opens Postgres on cold start and runs the same migrations the daemon runs. They are safe to run again.

`vercel.json` sends every path to `api/index.go` and schedules the link check daily at 08:00 UTC. That file only calls `pkg/vercelapp`, which opens Postgres, runs migrations, and serves the embedded dashboard. Vercel compiles `api/index.go` outside this module, so it cannot import `internal/`. The dashboard files are already embedded, so the Vercel build does not need Node. `go.mod` selects Go 1.26.

### Seed

From a machine that can reach Neon, load the CSV straight into the database. This does not go through the Vercel URL, so deployment protection does not block it:

```bash
pursuit import csv applications.csv --database-url "$DATABASE_URL"
```

Columns: `id`, `company`, `role`, `location`, `salary`, `fit`, `status`, `applied_date`, `next_step`, `posting_url`, `notes`, `last_updated`.

`Applied` is stored as `applied`. `Prepared` is stored as `awaiting_review`, which is the prepared state (the dashboard label is Prepared). Other statuses match case-insensitively (`Interviewing` becomes `interviewing`). `next_step` and `notes` are stored. The same `posting_url` updates that application instead of inserting another one. A matching `id` still updates that row first.

Without `--database-url`, `pursuit import csv` still posts the file to `PURSUIT_SERVER` and needs a write token. If the database has no token yet, the JSON from `--database-url` includes `bootstrap_token` once. Set `PURSUIT_BOOTSTRAP_TOKEN` first when you want to choose that secret.

### Preview database

Preview deployments should not hold a raw copy of production. Build their database as a Neon anonymized branch of production instead: `python3 scripts/preview-masking-rules.py <production-branch-id> > body.json`, then `POST` it to `/api/v2/projects/<project-id>/branch_anonymized` and point the preview `DATABASE_URL` and `POSTGRES_URL` at the new branch. The rules replace names, emails, company names, URLs, notes, document bodies, token hashes, webhook secrets, and Neon Auth's signing key and provider settings with fake values. To refresh the data, create a new anonymized branch; re-running masking only re-masks the masked copy. A new column that holds personal data needs a rule here.

## Daemon

`deploy/pursuit.service` is a systemd unit. `deploy/com.pursuit.plist` is a launchd agent. Both run `pursuit serve` with SQLite. `deploy/config.example.json` has no secrets.

Health: `GET /healthz`. Readiness: `GET /readyz` (503 until bootstrap finishes, and during shutdown). Logs are JSON on stderr.

`pursuit serve` sends an anonymous install ping (version, OS, arch, database, container, random install id) at start and daily. Set `PURSUIT_TELEMETRY=off` or `DO_NOT_TRACK=1` to stop it; the startup log prints exactly what is sent. See the [telemetry docs](docs-site/content/telemetry.mdx).

## CLI

Stdout is compact JSON when it is not a terminal, or with `--json`. `--text` forces a table. Errors are always JSON on stderr.

Exit codes: 0 ok, 2 usage, 3 not found, 4 conflict, 5 auth, 6 validation, 1 other.

`pursuit schema` lists commands. `pursuit schema apps list` returns that command only. `GET /openapi.json` is the HTTP document.

Agents: [AUTH.md](AUTH.md) (served at `GET /auth.md`) covers tokens, scopes, approval, and auth errors. The dashboard's Connect an agent page (`/agents`) gives a setup prompt with no token in it, the Agent Skill ([skills/pursuit/SKILL.md](skills/pursuit/SKILL.md), served at `GET /skill.md`, installed with `npx skills add adrianmross/pursuit --skill pursuit`), and a `read,write` token for headless agents.

Scopes are `read`, `write`, and `approve`. `write` includes `read`. `approve` includes `read` and does not include `write`. New tokens are read-only unless you pass scopes. The bootstrap token has all three.

`pursuit auth login` (browser, or `--device`), `pursuit auth status`, and `pursuit auth logout` manage a stored per-server token. The OAuth2 endpoints behind it are `POST /v1/auth/device_authorization`, `POST /v1/auth/token`, and `POST /v1/auth/revoke`; the dashboard approves through `/v1/oauth/*` with a session that has `approve` (same-origin JSON only, never the `PURSUIT_TRUST_PROXY_AUTH` owner), and each decision is audited as `oauth.approve` or `oauth.deny`. OAuth grants `read` and `write` only; `approve` is `invalid_scope`.

## Apply pipeline

Statuses move `to_apply` → `preparing` → `awaiting_review` → `approved` → `submitting` → `submitted`. A prepare can stop in `needs_input` or `failed`.

```bash
pursuit standing set --key work_authorization --answer "Yes"
pursuit apply APP_ID --prepare
pursuit apply APP_ID --async
pursuit apply --batch status=to_apply --async
pursuit queue claim --worker agent-1
pursuit queue heartbeat WORK_ID --worker agent-1
pursuit queue complete WORK_ID --worker agent-1 --status awaiting_review
pursuit approve APP_ID
pursuit reject APP_ID
pursuit events --follow
pursuit check-links --all
pursuit list --stale
```

Nothing enters `submitting` or `submitted` without an approval row. `pursuit approve` requires a token with `approve`. It marks the application `approved` and enqueues submit work; it does not submit a form. `pursuit reject` uses the same scope, marks an `awaiting_review` application `withdrawn`, and does not enqueue submit. A write token can prepare and can finish a submit only after an approval exists.

Company caps ship as Coinbase 3 active per 180 days, OpenAI 5 submitted per 180 days, and Block 9 active per 60 days. Exceeding a cap is a conflict.

The link checker prefers Greenhouse, Ashby, and Lever APIs, then HTTP status and closed-posting phrases. It records `link_status` and does not change the pipeline status. Closed postings show up in `pursuit list --stale`. `pursuit links` lists closed postings and postings whose check status changed since the previous check. `pursuit links --all` lists every checked posting.

## Import and export

`pursuit import csv`, `import json`, and `import markdown` accept a file. Markdown tables and "also live" bullets become `to_apply` and skip a posting URL that already exists. `pursuit import seed` loads the example files in `internal/seed/data` (Example Corp only; the same files are in `testdata/seed`). CSV status `Applied` stays `applied`. `Prepared` becomes `awaiting_review`. Other statuses match case-insensitively. `next_step` and `notes` are kept. Importing the same `posting_url` again updates that application. `pursuit import csv applications.csv --database-url "$DATABASE_URL"` writes the file into that database directly. Omit `--database-url` to post the file to the running server, which is what a local daemon expects.

`pursuit export simplify` writes the Simplify Job Tracker columns: Company name, Position Title, Location, Job type, Status, Notes, Posting link.

## License

MIT. See [LICENSE](LICENSE).

## Not in this build

Workday autofill, clicking Submit, JSON-RPC, and gRPC. The HTTP handlers are a thin adapter over `service.Service`. `api/proto/pursuit/v1/pursuit.proto` is the future contract and is not compiled. `POST /mcp` is a small MCP server over the same service for hosted chat apps (claude.ai connectors, ChatGPT apps); it signs in with OAuth and never approves or submits.
