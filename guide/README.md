[← Back to the README](../README.md)

<p align="center">
  <img src="../assets/readme/hero.svg" width="100%" alt="SeliWorks: self-hosted time tracking, PDF timesheets and customer billing for agricultural teams">
</p>

<p align="center">
  <a href="https://github.com/arumes31/seliworks/actions/workflows/ci.yml"><img src="https://github.com/arumes31/seliworks/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/arumes31/seliworks/actions/workflows/security.yml"><img src="https://github.com/arumes31/seliworks/actions/workflows/security.yml/badge.svg?branch=main" alt="Security"></a>
  <a href="https://github.com/arumes31/seliworks/actions/workflows/codeql.yml"><img src="https://github.com/arumes31/seliworks/actions/workflows/codeql.yml/badge.svg?branch=main" alt="CodeQL"></a>
</p>
<p align="center">
  <a href="#getting-started">Getting started</a> · <a href="#key-features">Features</a> · <a href="#project-architecture">Architecture</a> · <a href="#security">Security</a> · <a href="#operations">Operations</a> · <a href="#contributing">Contributing</a>
</p>

<a id="ref-seliworks"></a>
## SeliWorks

SeliWorks is self-hosted time tracking, PDF timesheets and customer billing for agricultural teams. Start work, put your phone away, and document the activity when you return. Time is recorded on the server: closing the browser or restarting the application does not end a running session. Administrators review the entries, and SeliWorks turns approved work into timesheet and invoice PDFs.

<p align="center">
  <img src="../assets/readme/workflow.svg" width="100%" alt="Workflow: a worker starts and documents work, an administrator approves it and creates invoice and timesheet PDFs">
</p>

- **The clock runs on the server.** A dead phone battery, a closed tab or an app restart does not lose or stop running time.
- **Corrections leave a trail.** Edits, transfers and deletions keep the original recording, need fresh approval and appear in the audit export.
- **Prices hold once invoiced.** Rates and vacation/public-holiday surcharges price approved work; work already on an invoice keeps its price.
- **One small container.** A Go server with an embedded React PWA and PostgreSQL. Node is not needed at runtime; invoice email is optional.

Each installation represents one billing organization with multiple workers, administrators, and farms or customers. The interface is in **German by default** with an English option, and has light and dark themes. Defaults are **Europe/Vienna**, **EUR**, and actual elapsed time without automatic break deductions. Billing covers customer services; it is not payroll.

<a id="ref-technology-stack"></a>
## Technology Stack

| Layer     | Technology                                                                                      | Version                              |
| --------- | ----------------------------------------------------------------------------------------------- | ------------------------------------ |
| Backend   | Go standard library HTTP server, `pgx` PostgreSQL driver                                        | Go 1.27.5, pgx 5.12                  |
| Auth      | Argon2id passwords (`x/crypto`), TOTP with AES-256-GCM sealed secrets, passkeys (`go-webauthn`) | webauthn 0.18.2                      |
| Documents | `go-pdf/fpdf` for invoice and timesheet PDFs                                                    | fpdf 0.9.0                           |
| Database  | PostgreSQL with versioned SQL migrations                                                        | 18.6                                 |
| Frontend  | React, TypeScript, Vite; fonts and icons bundled locally (no CDN)                               | React 19.3, TypeScript 7.0, Vite 8.3 |
| Runtime   | Alpine container, non-root user, read-only filesystem                                           | Alpine 3.24                          |
| Tests     | Go `testing` (unit and PostgreSQL integration), Playwright browser regressions                  | Playwright 1.65                      |

Authoritative versions are pinned in [go.mod](../go.mod), [Dockerfile](../Dockerfile), [compose.yaml](../compose.yaml), [web/package.json](../web/package.json) and the [CI workflow](../.github/workflows/ci.yml).

<a id="ref-project-architecture"></a>
## Project Architecture

<p align="center">
  <img src="../assets/readme/architecture.svg?v=1" width="100%" alt="Architecture: a React PWA talks over HTTPS through your reverse proxy to one Go server container, which uses PostgreSQL on an internal network, a private data volume for invoice PDFs and optional SMTP over TLS">
</p>

- **One Go process** serves the JSON API under `/api/v1`, the built frontend, PDF generation and a background invoice-mail queue. There is no separate worker service.
- **PostgreSQL is the source of truth.** Work clocks use the database clock, state changes run in transactions with row locks, and every change writes an audit event in the same transaction.
- **Commands are idempotent.** Writes that must not run twice (start, stop, pause, invoicing, mail) carry an `Idempotency-Key`; a replay returns the stored result.
- **Explicit lifecycle.** `migrate` and `bootstrap` are separate commands; `serve` refuses to start on an outdated schema and never creates users.
- **Authorization lives in the server.** Every `/api/v1` route except login, invitation setup and passkey login requires a session; `/api/v1/admin/*` additionally requires the administrator role. PostgreSQL row-level security is not used: the application connects with one non-superuser role and each installation holds a single organization.

<a id="ref-getting-started"></a>
## Getting Started

<a id="ref-quick-start"></a>
### Quick start

Try it locally with demo data. You need Docker with Compose v2, Git and OpenSSL:

```sh
git clone https://github.com/arumes31/seliworks.git && cd seliworks
cp .env.example .env            # set BOOTSTRAP_EMAIL and BOOTSTRAP_NAME
sh scripts/init-secrets.sh
docker compose -f compose.yaml -f compose.dev.yaml build
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait postgres
docker compose -f compose.yaml -f compose.dev.yaml --profile tools run --rm migrate
openssl rand -hex 24 > .secrets/demo_password
docker compose -f compose.yaml -f compose.dev.yaml run --rm \
  -v "$PWD/.secrets/demo_password:/run/secrets/demo_password:ro" \
  -e DEMO_PASSWORD_FILE=/run/secrets/demo_password app demo
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait app
```

Open [localhost:16540](http://localhost:16540) and sign in as `demo@seliworks.local` (administrator) or `worker@seliworks.local` (worker), using the password in `.secrets/demo_password`. For a production installation behind HTTPS, see [Production installation](#production-installation).

<a id="ref-production-installation"></a>
### Production installation

<a id="ref-requirements"></a>
#### Requirements

- Linux host with Docker and Docker Compose v2
- Git and OpenSSL; backup scripts additionally require Python 3 and `flock`
- A domain, HTTPS reverse proxy, and an existing external Docker network

Shell examples use POSIX syntax. Windows users can run them through WSL or Git Bash. Keep credentials and backups in a protected directory on the server.

<a id="ref-docker-compose-with-https"></a>
#### Docker Compose with HTTPS

```sh
git clone https://github.com/arumes31/seliworks.git
cd seliworks
cp .env.example .env
```

Update `.env` before starting:

| Variable                            | Purpose                                                                   |
| ----------------------------------- | ------------------------------------------------------------------------- |
| `APP_URL`                           | Public HTTPS origin without an additional path                            |
| `PROXY_NETWORK`                     | Existing reverse-proxy network, such as `npm_default`                     |
| `PROXY_ALIAS`                       | Internal application hostname; defaults to `seliworks`                    |
| `TRUSTED_PROXY_CIDRS`               | Actual proxy addresses or narrowly scoped networks; never global networks |
| `HSTS_PROXY_MANAGED`                | `true` when the proxy already sends HSTS, so only one policy is sent      |
| `BOOTSTRAP_EMAIL`, `BOOTSTRAP_NAME` | Identity of the initial administrator                                     |
| `BACKUP_DIR`                        | Local backup directory; defaults to `./backups`                           |
| `SMTP_*`                            | Optional invoice delivery; an empty `SMTP_HOST` disables it               |

See [.env.example](../.env.example) for the complete settings. Passwords and keys are supplied as files under `.secrets/`.

```sh
sh scripts/init-secrets.sh
sudo chown 10001:10001 backups
chmod 700 backups
docker compose build
docker compose up -d --wait postgres
docker compose --profile tools run --rm migrate
docker compose --profile tools run --rm bootstrap
docker compose up -d --wait app
docker compose ps
```

Log in with `BOOTSTRAP_EMAIL` and the password read privately from `.secrets/bootstrap_password`, then change the password in Profile. Bootstrap creates only the initial administrator. Migrations and initial user creation run explicitly before the application starts, never implicitly when the web server starts.

<a id="ref-nginx-proxy-manager-and-networking"></a>
#### Nginx Proxy Manager and networking

Create an NPM Proxy Host for the configured domain:

| Setting          | Value                                                |
| ---------------- | ---------------------------------------------------- |
| Forward Scheme   | `http`                                               |
| Forward Hostname | `seliworks`, or the configured `PROXY_ALIAS`         |
| Forward Port     | `16540`                                              |
| Docker network   | The same external network as `PROXY_NETWORK`         |
| TLS              | A certificate for the domain, with HTTPS redirection |

The proxy must forward the original `Host` and `X-Forwarded-Proto` headers. Production Compose does not publish an application port on the host. PostgreSQL is attached only to the internal database network. See [compose.yaml](../compose.yaml) for the full configuration.

<a id="ref-persistent-storage"></a>
#### Persistent storage

Compose uses the named volumes `postgres-data` and `app-data` by default. Recreating containers preserves their data.

For a **new installation** with fixed host paths, such as `/container/seliworks/`, create the directories first:

```sh
sudo install -d -m 700 -o 70 -g 70 /container/seliworks/postgres
sudo install -d -m 700 -o 10001 -g 10001 /container/seliworks/data
```

The pinned Alpine PostgreSQL image uses UID/GID `70:70`; the application uses `10001:10001`. Recheck these IDs when changing image families.

Add a `compose.override.yaml` in the installation directory. Compose automatically includes it in the commands above:

```yaml
volumes:
  postgres-data:
    driver: local
    driver_opts:
      type: none
      o: bind
      device: /container/seliworks/postgres
  app-data:
    driver: local
    driver_opts:
      type: none
      o: bind
      device: /container/seliworks/data
```

This does not move existing volumes into those directories. Switching storage paths later requires a planned data migration. Also protect `.env`, `.secrets/`, Compose configuration, and backups.

<a id="ref-local-development-environment"></a>
### Local development environment

Include both Compose files on **every** local command:

```sh
cp .env.example .env
# Set BOOTSTRAP_EMAIL and BOOTSTRAP_NAME in .env.
sh scripts/init-secrets.sh
docker compose -f compose.yaml -f compose.dev.yaml build
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait postgres
docker compose -f compose.yaml -f compose.dev.yaml --profile tools run --rm migrate
docker compose -f compose.yaml -f compose.dev.yaml --profile tools run --rm bootstrap
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait app
```

Open [localhost:16540](http://localhost:16540). The [development override](../compose.dev.yaml) binds application and database ports to loopback and does not need an external proxy network. Its HTTP configuration is intended only for local development.

Demo data replaces bootstrap and needs a database without users; see [Quick start](#quick-start). Demo creates `demo@seliworks.local` and `worker@seliworks.local` with the generated password. It is refused in production. Use a separate Compose project with fresh volumes for further disposable trials.

<a id="ref-running-without-docker"></a>
### Running without Docker

```sh
cd web
npm ci
npm run build
cd ..
go vet ./...
go build -trimpath -o seliworks ./cmd/seliworks
```

Configure `DATABASE_URL` or `DATABASE_URL_FILE`, `APP_URL`, `APP_ENV`, `DATA_DIR`, and `STATIC_DIR`. Run `./seliworks migrate`, `./seliworks bootstrap`, then `./seliworks serve`. Bootstrap also requires the administrator identity and `BOOTSTRAP_PASSWORD_FILE`; TOTP uses `TOTP_KEY_FILE`.

<a id="ref-project-structure"></a>
## Project Structure

| Directory                  | Contents                                                        |
| -------------------------- | --------------------------------------------------------------- |
| `cmd/seliworks/`           | Entry point and operational commands                            |
| `internal/app/`            | API, authentication, time tracking, billing, and PDF generation |
| `internal/app/migrations/` | Versioned database migrations                                   |
| `web/src/`                 | React interface and translations                                |
| `web/public/`              | PWA manifest, service worker, and application icons             |
| `web/test/`                | Published browser regressions                                   |
| `scripts/`                 | Secrets, database initialization, backup, and recovery          |
| `assets/readme/`           | README artwork (SVG)                                            |
| `.github/workflows/`       | Checks, publishing, and recovery verification                   |
| `.githooks/`               | Optional pre-push checks                                        |

<a id="ref-key-features"></a>
## Key Features

| Area                | Capabilities                                                                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Time tracking       | Start and stop work, pause for a specified duration or until resumed, record activities and descriptions, and apply additional time deductions          |
| Farms and customers | Assign individual workers and administrators, or automatically include all current and future users                                                     |
| Administration      | Edit complete entries, add breaks, correct times, and transfer work to another farm                                                                     |
| Review              | Approve or reject entries; delete stopped work through a confirmation modal with a required reason                                                      |
| Timesheets          | Download personal PDF timesheets; administrators can export one, several, or all workers with separate pages per person                                 |
| Billing             | Hourly rates, separate vacation-day and public-holiday surcharges in percent or additional currency per hour, invoice PDFs, and optional email delivery |
| Authentication      | Password login, optional authenticator-based MFA, and multiple named passkeys per account                                                               |

<a id="ref-roles-and-farm-assignments"></a>
### Roles and farm assignments

Administrator and worker permissions are independent and can be combined. Administrators can assign farms to other administrators, including accounts without worker permission. Assignment does not grant permission to record work; that still requires the worker role.

New farms default to **All users – including future users**. Choose **Selected users** to restrict assignments. Inherited assignments are managed on the farm and cannot be removed from an individual user. Existing explicit assignments survive migrations. Administrators retain organization-wide management access.

<a id="ref-corrections-and-transfers"></a>
### Corrections and transfers

Open **Work entries → Details → Edit complete entry**. The **Farm / customer** selector appears at the top of the form; selecting another farm transfers the entry. Historical work can also be transferred after its existing owner loses worker permission.

The original recording and original farm remain documented. Changes are audited and require fresh approval. Running work must be stopped before editing or deletion. Active invoice allocations block changes and must first be released through the invoice workflow. Deleted work disappears from operational lists and totals, while original evidence and the deletion reason remain in the audit export.

<a id="ref-pdf-timesheets"></a>
### PDF timesheets

Work entries support multiple selected activities. The primary activity (the first ticked one, or the saved primary while it stays ticked) determines the hourly rate and activity report grouping; work time is counted once. Selections and any previously saved additional-activity text are retained in timesheets, invoice detail snapshots, and business exports.

Workers and administrators use the same simplified entry form: activities, an optional **Note**, the day type (Regular day, **Time off in lieu / Zeitausgleich**, Vacation day, Public holiday), breaks, and an editable **end time** (after the start, not in the future; the original recorded stop stays immutable). The first ticked activity becomes the primary activity. The primary-activity picker, additional activities, location, additional deductions and the non-billable flag are no longer editable; previously saved values are preserved. Time off in lieu is billed like a regular day. Manual entries created by administrators ask for the same day type. Workers cannot change billing-relevant fields (non-billable, deductions) through their API route. The security cleanup in Settings also removes old duplicate-submission receipts; the same cleanup runs automatically at startup and once a day.

The **Reports → Export** CSV lists one row per entry: date, start time, end time (empty while running), activities, worker, farm, breaks and net time, in the organization's timezone.

Summary-only invoice PDFs retain the primary activity/rate grouping. Enable the detailed appendix, or use the detailed invoice layout, to include the additional activity evidence in the invoice PDF.

- **Workers:** download their own timesheet from History.
- **Administrators:** open the employee timesheet PDF export in Work entries and select one, several, or all people.
- Both start and end dates are included, using the organization's timezone.
- PDFs include completed work, gross duration, breaks, additional deductions, and net time. Entries crossing the selected period are clipped to its boundaries.
- Each person starts on a new page. Long descriptions continue across pages, with separate totals for each person.

Each export supports up to one year, 100 people, 2,000 entries, and 1 MB of entry text. Split larger exports by date or person. Timesheets are separate from customer invoices.

<a id="ref-passkeys-and-login"></a>
### Passkeys and login

In **Profile**, each account can register, name, and remove up to 20 passkeys. Accounts without a passkey receive a setup reminder; **Remind me later** postpones it by three to seven days. Password login remains available. The authenticator field appears only when required for login.

Registration and removal require the current password and configured MFA. Passkey login requires device user verification. Removing a passkey signs out other sessions; operator password resets and invitation-based account recovery revoke existing passkeys.

Passkeys are tied to the domain configured in `APP_URL`. Use a stable HTTPS hostname. Changing the domain requires registering new passkeys; `http://localhost:16540` is supported for local testing.

<a id="ref-security"></a>
## Security

The code base was audited in December 2026 against a general web-application checklist (database access, input validation, authentication, API, client, infrastructure, privacy, business logic). The controls below are what the audit confirmed in the code; the last list is what it changed.

| Area            | Control                                                                                                                                                                                                                                                                               |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Passwords       | Argon2id (64 MiB, 3 passes), 12 to 256 characters, constant-time comparison; changing a password signs out every session                                                                                                                                                              |
| Sessions        | Random 256-bit token stored only as a SHA-256 hash; `Secure`, `HttpOnly`, `SameSite=Strict` cookie; 30-day idle lifetime; bound to a coarse device class; revoked on role, email or status changes                                                                                    |
| CSRF            | Every write needs the exact `Origin` of `APP_URL`; writes in a signed-in session also need the per-session `X-CSRF-Token`. Login, invitation setup and passkey login have no session yet and rely on the `Origin` check and rate limits. There is no CORS allowance for other origins |
| Second factor   | TOTP secrets encrypted with AES-256-GCM, replay-protected codes, single-use recovery codes, passkeys with required user verification                                                                                                                                                  |
| Rate limits     | Stored in PostgreSQL, so they hold across restarts: login per address, per account and address, and per account; second-factor guesses per account; setup links, passkeys, password changes and exports                                                                               |
| Input           | Strict JSON decoding (unknown fields rejected, 64 KiB limit), parameterized SQL only, length and range checks on the server, database constraints as a second line                                                                                                                    |
| Output          | React escapes all rendered text; no `dangerouslySetInnerHTML`, `eval` or third-party scripts; CSV cells that start with a formula character are neutralized                                                                                                                           |
| Headers         | Content-Security-Policy (`default-src 'self'`, no inline scripts, no framing), HSTS, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Opener-Policy` and `Cross-Origin-Resource-Policy` (`same-origin`)                            |
| Files           | Invoice PDFs live in a private volume and are opened only through a directory-confined root; the server accepts no file uploads                                                                                                                                                       |
| Browser storage | Only the language, the last selected farm and a pending command key; no tokens or work data. The service worker never caches API responses or PDFs                                                                                                                                    |
| Errors and logs | Responses carry a code and request ID, never database errors; logs exclude request contents, parameters, credentials and email addresses                                                                                                                                              |
| Secrets         | Read from files under `.secrets/`, never from the image or Git; CI scans the Git history for credentials                                                                                                                                                                              |
| Container       | Non-root user, read-only root filesystem, all capabilities dropped, PostgreSQL reachable only on an internal network, no published host port in production                                                                                                                            |
| Audit trail     | Logins, account and role changes, invitations, MFA and passkey changes, every work and billing change, exports and retention cleanups                                                                                                                                                 |
| Supply chain    | Pinned versions and action SHAs, `govulncheck`, `npm audit`, Trivy image scan, CodeQL, dependency review, SBOM and provenance attestations                                                                                                                                            |

Changed by the December 2026 audit:

- **Second-factor guessing is limited per account.** After a correct password, at most 10 login attempts that carry a code are accepted per 15 minutes, from all addresses together. Only someone who already knows the password can use up this limit; until the window ends, the owner's authenticator and recovery codes are refused too, while passkey login keeps working.
- **Invited accounts are no longer distinguishable at login.** An account that has not finished setup now costs the same hashing time as an unknown email.
- **Failed logins are logged** as warnings with the request ID, the internal user ID (empty for unknown accounts) and the reason. The email address is not logged.
- **`Cross-Origin-Opener-Policy` and `Cross-Origin-Resource-Policy`** are set to `same-origin`.
- **Go 1.27.5.** The toolchain moved from 1.27.4, which had two standard-library vulnerabilities reachable from this code (GO-2026-7038 in `encoding/json`, GO-2026-7052 in HTTP/2).
- **Patched runtime image.** Alpine 3.24.4 with `busybox` 1.37.0-r32 and OpenSSL 3.5.10, which fix seven high-severity findings of the container scan.

Known limits, by design or not yet built:

- There is no self-service erasure or anonymization of a person. Accounts can be deactivated; work, invoice and audit records are kept as accounting evidence. Handle erasure requests with your retention obligations in mind.
- Data at rest is not encrypted by the application (except TOTP secrets). Use an encrypted disk, and encrypt backups before copying them off the host.
- The connection between the application and PostgreSQL is unencrypted inside the internal Docker network. Add TLS if you move the database to another host.
- `style-src` allows inline styles, which the interface uses for layout values.
- Expired sessions, invitations, rate-limit windows and command receipts are deleted after the retention period in Settings; audit events are kept.

Report a vulnerability privately through the repository's [Security tab](https://github.com/arumes31/seliworks/security), not in a public issue.

<a id="ref-operations"></a>
## Operations

<a id="ref-updates"></a>
### Updates

Create a matching backup before a routine update. Then update the source, build, migrate, and replace the application:

```sh
git pull --ff-only
sudo docker compose build
sudo docker compose --profile tools run --rm migrate
sudo docker compose up -d --no-deps --wait app
sudo docker compose ps
```

The PWA applies application updates automatically when there are no unsaved forms or pending writes. A notice remains visible when unsaved input needs attention first.

The Docker build runs the production frontend build: JavaScript bundles and the service worker are minified with Vite's Oxc minifier, with source maps disabled. GHCR images use the same Dockerfile; readable source files remain in the repository.

Prebuilt AMD64 and ARM64 images are published to [ghcr.io/arumes31/seliworks](https://github.com/arumes31/seliworks/pkgs/container/seliworks). Use a verified digest for reproducible installations, and configure **the application, migration, and bootstrap services to use the same image**. Builds from `main` receive commit tags; `latest` is updated only by stable version releases.

<a id="ref-backup-and-recovery"></a>
### Backup and recovery

[scripts/backup.sh](../scripts/backup.sh) creates a matched backup of the database, private files, `.env`, and the files under `.secrets/`. It briefly stops the application for consistency, then restarts it if it was running. Recorded work clocks remain in the database.

Prepare the configuration permissions before the first backup, then run the backup as root:

```sh
sudo chown root:root .env .secrets
sudo chmod 640 .env
sudo chmod 700 .secrets
sudo find .secrets -maxdepth 1 -type f -exec chown root:root {} +
sudo find .secrets -maxdepth 1 -type f -exec chmod 644 {} +
sudo sh scripts/backup.sh
```

The private `0700` parent directory protects secret files on the host; the files remain readable by the non-root container user through Docker's secret mounts. After this preparation, run Compose commands with `sudo` and edit `.env` with `sudoedit`. Installation checks require root-owned configuration files with these permissions. Local backups are protected by file permissions, **not encryption**. Encrypt the complete backup, including key material, before copying it off-host.

Restore into a separate Compose project with an empty database and empty application volume. [installation-backup.py](../scripts/installation-backup.py) verifies or reconstructs the matching configuration; [restore.sh](../scripts/restore.sh) restores the database and files. `installation-backup.py restore BACKUP TARGET` creates `TARGET` itself and requires every ancestor of it to be a root-owned directory that other users cannot write (for example `/root/recovery` or a `sudo install -d -m 0700` directory under `/var/lib`). Adjust proxy aliases, host paths, and secrets for the separate recovery project. Verify users, running timers, rates, invoices, and PDF downloads before admitting traffic.

<a id="ref-diagnostics"></a>
### Diagnostics

```sh
sudo docker compose ps
sudo docker compose logs --tail=100 app
curl --fail https://work.example.com/health/ready
```

Replace the health-check hostname with your domain. Request failures include a server-generated `request_id`, HTTP method, route pattern, and error class. Parameters, request contents, credentials, and raw database errors are excluded. Use the request ID to correlate API failures with server logs.

Temporarily set `LOG_LEVEL=debug` to inspect client-cancelled requests. Timeouts are logged as warnings. After an interrupted write, refresh the actual state before retrying the operation.

Configure organization details, tax settings, hourly rates, and vacation/public-holiday policies before issuing invoices. Work can only be approved once an hourly rate covers it. Saving a rate, a vacation/public-holiday policy or the tax settings re-prices approved work that is not yet on an invoice (the rate page warns when some of it is left without a rate), and creating an invoice applies the current rates and policies to the work it includes; work already on an invoice keeps its price.

<a id="ref-development-workflow"></a>
## Development Workflow

1. **Branch from `main`.** Use a short prefix that says what the change is: `fix/`, `feat/`, `perf/`, `chore/`, `docs/`. Nothing is committed to `main` directly.
2. **Run the local checks.** `git config core.hooksPath .githooks` enables the pre-push hook: Go formatting (`gofmt`), `go vet`, TypeScript types, Prettier, and workflow syntax (`actionlint`). Checks whose tool is missing are reported as skipped.
3. **Open a pull request.** CI, Security, CodeQL and dependency review must pass. Automated reviewers comment on the pull request; fix what they find before merging.
4. **Merge to `main`** once every check is green and review findings are fixed.
5. **Release with a version tag** (`v1.2.3`). The tag reruns CI, Security and CodeQL, publishes multi-architecture images with SBOM and provenance, moves `latest`, and creates a GitHub Release. The **Publish container** workflow can also be started by hand for a commit image.

Dependabot opens pull requests for Go, npm, Docker and GitHub Actions updates.

<a id="ref-coding-standards"></a>
## Coding Standards

**Go**

- Format with `gofmt`; `go vet` must be clean. The standard library comes first; add a dependency only for something substantial.
- SQL is always parameterized. Table or column names are concatenated only from constants in the code, never from a request.
- A handler decodes with `decode`, validates lengths and ranges, then does its work in one transaction and writes the audit event in that same transaction.
- Return errors as `problem(status, code, message)`. The code is stable and translated by the client; the message never contains database text.
- Records carry a `version`; updates check it and answer `VERSION_CONFLICT` instead of overwriting.
- Read timestamps from the database (`clock_timestamp()`), not from the application host.
- New routes go through `requireAuth` or `requireAdmin`; a public route needs an `Origin` check and a rate limit.

**TypeScript and React**

- Format with Prettier; `tsc --noEmit` must pass. Function components and hooks only.
- All requests go through [web/src/api.ts](../web/src/api.ts), which adds the CSRF token and the idempotency key.
- Every visible string has a German and an English entry in [web/src/i18n.tsx](../web/src/i18n.tsx).
- Fonts, icons and scripts are bundled; nothing loads from another origin. Icon-only buttons need an accessible label.

**Database and operations**

- A schema change is a new numbered file in `internal/app/migrations/`; published migrations are never edited.
- Secrets are read from files (`*_FILE`), never from plain environment variables or the repository.
- Workflow actions are pinned to a commit SHA, and workflows request the least permissions they need.

<a id="ref-testing"></a>
## Testing

| Kind                   | Where                                   | How to run                                                                                                                                                                                                                                                                                                                                                                  |
| ---------------------- | --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go unit tests          | `internal/app/*_test.go`                | `go test -race ./internal/app`                                                                                                                                                                                                                                                                                                                                              |
| PostgreSQL integration | same directory, build tag `integration` | `TEST_DATABASE_URL=postgres://... go test -tags integration -race ./internal/app`                                                                                                                                                                                                                                                                                           |
| Browser regressions    | `web/test/*.browser.mjs` (Playwright)   | From `web/` after `npm ci`, `npm run build` and `npx playwright install chromium firefox`: `node --test test/<name>.browser.mjs`; `SELIWORKS_BROWSER=firefox` selects Firefox. The exact list is the CI step **Verify onboarding and connection recovery**. `passkeys-live.browser.mjs` is the exception: the Go integration tests start it when `SELIWORKS_BROWSER_TEST=1` |
| Frontend unit tests    | `web/test/*.test.mjs`                   | `cd web && npm test`                                                                                                                                                                                                                                                                                                                                                        |

Each integration test creates its own PostgreSQL schema, applies all migrations and drops the schema afterwards, so tests can share one database server. Security behaviour has dedicated regressions: cookie flags and security headers, session renewal and device binding, invitation revocation, rate limits, login hardening, passkeys and TOTP.

| Workflow                       | Coverage                                                                                                                                                                     |
| ------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CI                             | Go formatting/build and `go vet`, TypeScript and frontend build, browser regressions, PostgreSQL regressions with race detection, PDF pagination, Compose, and script checks |
| Security                       | Go/npm dependencies, secrets in Git history, and container vulnerabilities; high and critical image findings block publication                                               |
| CodeQL                         | Go, JavaScript/TypeScript, Python, and GitHub Actions                                                                                                                        |
| Dependency review / Dependabot | Dependency changes in PRs and scheduled updates for Go, npm, Docker, and Actions                                                                                             |
| Publish container / Release    | Gated publication, multiarch images, SBOMs, and provenance attestations; version tags additionally create GitHub Releases                                                    |
| Nightly recovery QA            | Isolated Compose installation, migrations, real server time recording, restarts, and database/private-file restoration                                                       |
| GHCR cleanup                   | Manual cleanup of old, unreferenced images; defaults to a dry run                                                                                                            |

Published regressions are included under `internal/app/*_test.go` and `web/test/` through explicit exceptions in [.gitignore](../.gitignore). Additional local tests, internal documentation, screenshots, and generated reports are not published. Mobile layouts are tested using virtual phone viewports; this does not establish acceptance on physical Android or iPhone devices.

<a id="ref-contributing"></a>
## Contributing

1. Open an issue first for anything larger than a fix, so the approach can be agreed before you write code.
2. Follow the [development workflow](#development-workflow) and the [coding standards](#coding-standards).
3. Add a regression test for every behaviour change. Good models to copy: [rate_limit_test.go](../internal/app/rate_limit_test.go) for a small integration test, [invitations_security_test.go](../internal/app/invitations_security_test.go) for the self-contained database fixture, and [cookie_security_test.go](../internal/app/cookie_security_test.go) for a table-driven unit test. A new test file needs an exception line in [.gitignore](../.gitignore).
4. For a new endpoint, copy the shape of an existing handler such as `requestCorrection` in [work.go](../internal/app/work.go): decode, validate, lock, change, audit, commit.
5. Update this README when behaviour, configuration or operations change.
6. Never include real customer data, credentials or `.secrets/` content in issues, tests or commits.

<a id="ref-license"></a>
## License

This repository does not contain a license file. Until one is added, the code is published for reading and evaluation only; all rights remain with the author. Ask before reusing or redistributing it.
