# LinkOrDie

LinkOrDie is a self-hosted link monitor that remembers the whole story of a URL. It checks saved links on a schedule, records why checks succeed or fail, and alerts you when a link changes state or recovers.

## The problem

Links quietly rot. A page can disappear, a domain can expire, a certificate can become invalid, or a site can fail intermittently. A one-time check only tells you what happened at that moment; it does not tell you when a link broke, whether it recovered, or what caused the change.

## The solution

LinkOrDie continuously checks links and models their health as a lifecycle. It distinguishes temporary failures from hard failures, adjusts retry timing based on state, and keeps a history of checks and state transitions. Links marked dead are retained in a cemetery instead of disappearing from the record.

## Features

- **Scheduled link checks** over HTTP and HTTPS, with configurable timeouts and redirect limits.
- **Four health states:** pending, alive, flaky, and dead.
- **Failure-aware retries:** repeated transient failures move a link to flaky and eventually dead; 404, 410, and DNS failures are treated as hard failures. Blocked checks are retried without counting as a normal failure.
- **Recovery tracking:** successful checks restore a dead link to alive and record the transition.
- **Check and transition history:** inspect outcomes, HTTP status, response time, errors, and state changes.
- **Collections:** organize monitored links by project or another grouping.
- **Cemetery:** keep dead links and their cause of death available for review.
- **Dashboard:** view current link health, recent activity, and summary statistics.
- **Email alerts:** an optional, separately run worker sends a styled email for notable state changes. It uses the existing `transitions.acknowledged_at` field to track processing.
- **Authentication:** password-based accounts and Google OAuth.

## Link lifecycle

| State | Meaning | Typical check cadence |
|---|---|---|
| `pending` | The link has been added but has not completed its first check. | 5 minutes by default |
| `alive` | The latest successful check considers the link healthy. | 24 hours by default |
| `flaky` | Repeated transient failures suggest an unstable link. | 4 hours by default |
| `dead` | A hard failure occurred or repeated failures passed the configured threshold. | 7 days by default |

Blocked checks use a separate retry delay (30 minutes by default). Check schedules include jitter so links do not all get checked at exactly the same time. Defaults can be changed with environment variables below.

## Architecture

- `cmd/api` serves the web application and HTML pages.
- `cmd/worker` runs scheduled link checks and writes check results and transitions to PostgreSQL.
- `cmd/email_worker` polls unacknowledged transitions and sends email through SMTP. Failed sends remain available for retry; pending-to-alive initialization transitions do not generate email.
- `internal/store/migrations` contains the PostgreSQL schema migrations.

The API and both workers are separate processes and can be run independently. The web app uses Gin, server-rendered `templ` components, PostgreSQL, and `pgx`.

## Requirements

- Docker Engine and the Docker Compose plugin.
- A Google OAuth application only if you want Google sign-in. Password login is also available.
- SMTP credentials only if you want email alerts.

## Local setup

1. Clone the repository and change into its directory.
2. Create your local environment file:

   ```sh
   cp .env.example .env
   ```

3. Edit `.env`. The example includes local database credentials. Set Google OAuth values if you want Google sign-in. Email variables can stay blank unless you enable the email worker. Do not commit `.env`.

4. Start PostgreSQL, run migrations, and launch the API and checker worker:

   ```sh
   docker compose up --build -d
   ```

   Compose waits for PostgreSQL, applies migrations, then starts the application services. Open `http://localhost:8080` (or the port set by `PORT`).

5. To enable email alerts, fill in `SMTP_HOST` and `SMTP_FROM` plus SMTP credentials if required, then start the email profile:

   ```sh
   docker compose --profile email up --build -d
   ```

Stop services with `docker compose down`. This keeps the named PostgreSQL volume. To also delete the local database volume and all its data, run `docker compose down -v`.

The app performs Google OIDC discovery at startup, so it needs outbound network access even if you primarily use password login. Google OAuth's redirect URL must match the address where the app is reachable; by default it is `http://localhost:8080/auth/google/callback`.

## Configuration

All settings are read from environment variables. Duration values use Go duration syntax, such as `15s`, `10m`, or `24h`.

For Compose, set these in `.env`; Compose supplies the internal PostgreSQL URL and database service settings automatically. The `POSTGRES_*` values in `.env.example` are local defaults. If you change them, use URL-safe values or percent-encode special characters in passwords because the application and migration service receive a PostgreSQL connection URL.

| Variable | Default | Used by | Purpose |
|---|---:|---|---|
| `DATABASE_URL` | `postgres://localhost:5432/mydb` | API and workers | PostgreSQL connection URL. |
| `PORT` | `8080` | API | HTTP listen port. |
| `APP_ENV` | `debug` | API | Set to `prod` behind HTTPS to enable secure session and CSRF cookies; `debug` is for local HTTP development. |
| `CSRF_SECRET` | Debug-only built-in key | API | Secret used to sign CSRF tokens. Set a unique value of at least 32 characters in `prod`. |
| `GOOGLE_CLIENT_ID` | unset | API | Google OAuth client ID. |
| `GOOGLE_CLIENT_SECRET` | unset | API | Google OAuth client secret. |
| `GOOGLE_REDIRECT_URL` | unset | API | OAuth callback URL; must match the provider configuration. |
| `TIMEOUT` | `10s` | Checker worker | Per-check HTTP timeout. |
| `MAX_REDIRECTS` | `5` | Checker worker | Maximum redirects followed for a check. |
| `MAX_BODY_BYTES` | `16384` | Checker worker | Maximum response body bytes read. |
| `USER_AGENT` | `LinkOrDie/1.0` | Checker worker | User-Agent sent with checks. |
| `INTERVAL` | `30s` | Both workers | Delay between polling/checking batches. |
| `BATCH_SIZE` | `50` | Both workers | Maximum items processed in one batch. |
| `CONCURRENCY` | `8` | Checker worker | Maximum concurrent link checks. |
| `LEASE` | `5m` | Checker worker | Claim duration for links reserved for checking. |
| `HOST_INTERVAL` | `2s` | Checker worker | Minimum spacing between checks to the same host. |
| `FLAKEY_AFTER` | `2` | Checker worker | Consecutive transient failures before a link becomes flaky. |
| `DEAD_AFTER` | `4` | Checker worker | Consecutive transient failures before a link becomes dead. |
| `PENDING_DELAY` | `5m` | Checker worker | Delay before checking a pending link. |
| `ALIVE_DELAY` | `24h` | Checker worker | Delay before rechecking an alive link. |
| `FLAKEY_DELAY` | `4h` | Checker worker | Delay before rechecking a flaky link. |
| `DEAD_DELAY` | `168h` | Checker worker | Delay before retrying a dead link. |
| `BLOCKED_DELAY` | `30m` | Checker worker | Delay before retrying a blocked check. |
| `SMTP_HOST` | unset | Email worker | SMTP server hostname; required to start the email worker. |
| `SMTP_PORT` | `587` | Email worker | SMTP server port. |
| `SMTP_USERNAME` | unset | Email worker | SMTP username; configure together with the password. |
| `SMTP_PASSWORD` | unset | Email worker | SMTP password; configure together with the username. |
| `SMTP_FROM` | unset | Email worker | Valid sender email address. |

The email worker uses STARTTLS. If SMTP is not configured, the API and checker worker can still run; the email worker exits with a configuration error.

## Development

The local development stack runs in Docker Compose: PostgreSQL, migrations, the API, and the checker worker. Start it with:

```sh
docker compose up --build -d
```

Follow service logs while working:

```sh
docker compose logs -f api worker
```

After changing Go code, rebuild and restart the affected service, for example:

```sh
docker compose up --build -d api worker
```

Build all Go packages locally with `go build ./...`. Database migrations run automatically when the Compose stack starts. The email worker is optional; configure SMTP in `.env` and start it with `docker compose --profile email up --build -d`.

There is no automated test workflow in the project development instructions. Validate changes by building the packages and running the relevant service in the Compose stack.

Useful areas of the codebase:

- `internal/checker` and `internal/lifecycle`: HTTP checks and health-state decisions.
- `internal/worker`: checker and email polling loops.
- `internal/store/migrations`: database schema history.
- `internal/handlers`, `internal/services`, and `internal/store`: HTTP, application, and persistence layers.
- `internal/components`: server-rendered pages and components.
- `design.md`: visual design reference.

## Production notes

- Run the API, checker worker, and (if enabled) email worker under a process supervisor so they restart after failures.
- Keep `DATABASE_URL`, OAuth secrets, and SMTP credentials in your deployment's secret store; do not commit them.
- Put the API behind HTTPS and set `APP_ENV=prod` with a unique `CSRF_SECRET` of at least 32 characters. Production mode enables secure, SameSite=Lax session and CSRF cookies.
- Apply migrations before deploying new application versions and back up PostgreSQL data regularly.
- Docker Compose is provided for local development. Production process management, network exposure, and TLS termination remain deployment-specific.
