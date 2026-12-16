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
- **Email alerts:** an optional background worker in the API process sends a styled email for notable state changes through Resend's HTTPS API or SMTP. It uses the existing `transitions.acknowledged_at` field to track processing.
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

- `cmd/api` serves the web application and starts the link checker and (when SMTP is configured) email worker as background goroutines.
- `cmd/worker` and `cmd/email_worker` are also available as standalone processes for deployments that want to scale them separately.
- `internal/store/migrations` contains the PostgreSQL schema migrations.

The web app uses Gin, server-rendered `templ` components, PostgreSQL, and `pgx`. The embedded workers share the API process's database pool and stop during graceful shutdown. If the hosting platform suspends an idle web service, its worker goroutines pause too and resume when the process starts again; background checks are not continuous while the service is suspended.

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

3. Edit `.env`. The example includes local database credentials. Set Google OAuth values if you want Google sign-in. Email variables can stay blank unless you want email alerts. Do not commit `.env`.

4. Start PostgreSQL, run migrations, and launch the API (which also runs the checker and configured email worker):

   ```sh
   docker compose up --build -d
   ```

   Compose waits for PostgreSQL, applies migrations, then starts the application services. Open `http://localhost:8080` (or the port set by `PORT`).

   To enable email alerts, set `RESEND_API_KEY` and `RESEND_FROM` in `.env`, then recreate the API with `docker compose up --build -d api`. The sender address must belong to a verified sending domain in Resend. SMTP settings remain available for local or paid hosting; if both providers are configured, Resend is used.

Stop services with `docker compose down`. This keeps the named PostgreSQL volume. To also delete the local database volume and all its data, run `docker compose down -v`.

The app performs Google OIDC discovery at startup, so it needs outbound network access even if you primarily use password login. Google OAuth's redirect URL must match the address where the app is reachable; by default it is `http://localhost:8080/auth/google/callback`.

## Configuration

All settings are read from environment variables. Duration values use Go duration syntax, such as `15s`, `10m`, or `24h`.

For Compose, set these in `.env`; Compose supplies the internal PostgreSQL URL and database service settings automatically. The `POSTGRES_*` values in `.env.example` are local defaults. If you change them, use URL-safe values or percent-encode special characters in passwords because the application and migration service receive a PostgreSQL connection URL.

| Variable | Default | Used by | Purpose |
|---|---:|---|---|
| `DATABASE_URL` | `postgres://localhost:5432/mydb` | API and standalone workers | PostgreSQL connection URL. |
| `PORT` | `8080` | API | HTTP listen port. |
| `APP_ENV` | `debug` | API | Set to `prod` behind HTTPS to enable secure session and CSRF cookies; `debug` is for local HTTP development. |
| `CSRF_SECRET` | Debug-only built-in key | API | Secret used to sign CSRF tokens. Set a unique value of at least 32 characters in `prod`. |
| `GOOGLE_CLIENT_ID` | unset | API | Google OAuth client ID. |
| `GOOGLE_CLIENT_SECRET` | unset | API | Google OAuth client secret. |
| `GOOGLE_REDIRECT_URL` | unset | API | OAuth callback URL; must match the provider configuration. |
| `TIMEOUT` | `10s` | API checker | Per-check HTTP timeout. |
| `MAX_REDIRECTS` | `5` | API checker | Maximum redirects followed for a check. |
| `MAX_BODY_BYTES` | `16384` | API checker | Maximum response body bytes read. |
| `USER_AGENT` | `LinkOrDie/1.0` | API checker | User-Agent sent with checks. |
| `INTERVAL` | `30s` | API workers | Delay between polling/checking batches. |
| `BATCH_SIZE` | `50` | API workers | Maximum items processed in one batch. |
| `CONCURRENCY` | `8` | API checker | Maximum concurrent link checks. |
| `LEASE` | `5m` | API checker | Claim duration for links reserved for checking. |
| `HOST_INTERVAL` | `2s` | API checker | Minimum spacing between checks to the same host. |
| `FLAKEY_AFTER` | `2` | API checker | Consecutive transient failures before a link becomes flaky. |
| `DEAD_AFTER` | `4` | API checker | Consecutive transient failures before a link becomes dead. |
| `PENDING_DELAY` | `5m` | API checker | Delay before checking a pending link. |
| `ALIVE_DELAY` | `24h` | API checker | Delay before rechecking an alive link. |
| `FLAKEY_DELAY` | `4h` | API checker | Delay before rechecking a flaky link. |
| `DEAD_DELAY` | `168h` | API checker | Delay before retrying a dead link. |
| `BLOCKED_DELAY` | `30m` | API checker | Delay before retrying a blocked check. |
| `RESEND_API_KEY` | unset | API email worker | Resend API key; enables email over HTTPS on port 443. Takes precedence over SMTP. |
| `RESEND_FROM` | unset | API email worker | Sender address on a verified Resend domain, for example `LinkOrDie <alerts@example.com>`. |
| `SMTP_HOST` | unset | API email worker | SMTP server hostname; enables the SMTP fallback when no Resend API key is set. |
| `SMTP_PORT` | `587` | API email worker | SMTP server port. |
| `SMTP_USERNAME` | unset | API email worker | SMTP username; configure together with the password. |
| `SMTP_PASSWORD` | unset | API email worker | SMTP password; configure together with the username. |
| `SMTP_FROM` | unset | API email worker | Valid sender email address. |

The SMTP fallback uses STARTTLS. For Render Free, configure Resend instead: outbound SMTP ports are blocked on that plan, while the Resend API uses HTTPS. If no email provider is configured, the API and checker continue running and email alerts are disabled. Invalid provider settings are logged and disable email without stopping the web service.

## Development

The local development stack runs in Docker Compose: PostgreSQL, migrations, and the API with its background workers. Start it with:

```sh
docker compose up --build -d
```

Follow service logs while working:

```sh
docker compose logs -f api
```

After changing Go code, rebuild and restart the affected service, for example:

```sh
docker compose up --build -d api
```

Build all Go packages locally with `go build ./...`. Database migrations run automatically when the Compose stack starts. Email alerts are optional; configure Resend or SMTP in `.env` and recreate the API service to enable them.

There is no automated test workflow in the project development instructions. Validate changes by building the packages and running the relevant service in the Compose stack.

Useful areas of the codebase:

- `internal/checker` and `internal/lifecycle`: HTTP checks and health-state decisions.
- `internal/worker`: checker and email polling loops.
- `internal/store/migrations`: database schema history.
- `internal/handlers`, `internal/services`, and `internal/store`: HTTP, application, and persistence layers.
- `internal/components`: server-rendered pages and components.
- `design.md`: visual design reference.

## Production notes

- Run the API under a process supervisor so the web service and its checker and email goroutines restart together after failures. The standalone worker binaries remain available if separate scaling is needed.
- Keep `DATABASE_URL`, OAuth secrets, and SMTP credentials in your deployment's secret store; do not commit them.
- Put the API behind HTTPS and set `APP_ENV=prod` with a unique `CSRF_SECRET` of at least 32 characters. Production mode enables secure, SameSite=Lax session and CSRF cookies.
- Apply migrations before deploying new application versions and back up PostgreSQL data regularly.
- Docker Compose is provided for local development. Production process management, network exposure, and TLS termination remain deployment-specific.
