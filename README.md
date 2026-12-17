<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
  <img src=".github/assets/banner-light.svg" width="100%" alt="SeliWorks — Time tracking and billing for agricultural teams">
</picture>

**Record farm work, approve timesheets, and prepare customer invoices.**

<a href="#quick-start">Quick start</a> · <a href="guide/README.md">Reference</a> · <a href="https://github.com/arumes31/seliworks/issues">Support</a>

</div>

[![CI][badge-ci]][ci-link] [![GHCR][badge-pkg]][pkg-link] [![GitHub stars][badge-stars]][stars-link] [![Issues][badge-issues]][issues-link]

<details>
<summary>Contents</summary>

- [Features](#features)
- [How it works](#how-it-works)
- [Quick start](#quick-start)
- [Installation](#installation)
- [Configuration](#configuration)
- [Documentation](#documentation)
- [Contributing and support](#contributing-and-support)
- [License](#license)

</details>

## Features

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/features-dark.svg">
  <img src=".github/assets/features-light.svg" width="100%" alt="SeliWorks feature overview: Server-side timers, Approval workflow, Corrections log, Farm assignments, PDF timesheets, Customer billing">
</picture>

- Server-side timers continue when the browser closes or the app restarts.
- Corrections and transfers retain original records and need a new approval.
- Approved hours generate PDF time sheets and customer invoices. Billing is not payroll.
- Each instance serves one billing organization. Users can switch between German and English.

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img src=".github/assets/how-it-works-light.svg" width="100%" alt="SeliWorks illustrated workflow: Start a timer, Record the work, Review and invoice">
</picture>

Workers start and annotate sessions. Administrators review the entries and approve any corrections. Approved entries feed time sheets and invoices.

## Quick start

Create a checkout on a host with Git, OpenSSL, Docker and Compose v2:

```sh
git clone https://github.com/arumes31/seliworks.git && cd seliworks
cp .env.example .env
```

Set `BOOTSTRAP_EMAIL` and `BOOTSTRAP_NAME`, then follow the [local demo steps](guide/README.md#ref-quick-start) to start the disposable demo database and initialize demo accounts. The demo UI opens at [localhost:16540](http://localhost:16540). It is not a production installation.

## Installation

<details open>
<summary>Docker Compose: production</summary>

The checked-in [compose.yaml](compose.yaml) builds from local source. It uses an external reverse-proxy network, keeps PostgreSQL private, and does not publish an application port on the host. Before starting, configure `APP_URL`, `PROXY_NETWORK`, `TRUSTED_PROXY_CIDRS`, and the bootstrap account; then generate secrets and run migrations and bootstrap as documented in [production installation](guide/README.md#ref-production-installation).

Use an HTTPS reverse proxy. The proxy must forward the original `Host` and `X-Forwarded-Proto` headers. Log in using the initial password read privately from `.secrets/bootstrap_password`; change it in Profile.

</details>

<details>
<summary>Published GHCR image</summary>

[GHCR](https://github.com/arumes31/seliworks/pkgs/container/seliworks) publishes Linux amd64 and arm64 images. `:main` tracks the main branch; the workflow also publishes long SHA and version tags. It is not safe to assume a stable `:latest` exists: the public registry returned 404 during validation. An available immutable digest checked in the registry was:

```sh
docker pull ghcr.io/arumes31/seliworks@sha256:3375bee8c14a684dc5d3496f79353a348bea61997511779e77392084fc53006a
```

This only pulls the image. For a deployment, select a digest compatible with the checkout's configuration and migration procedures. Configure **app, migrate and bootstrap** with that same digest in your Compose file and remove their local build definitions. Keep the existing database, secrets, volumes and network settings. See [production installation](guide/README.md#ref-production-installation) and [updates](guide/README.md#ref-updates).

</details>

<details>
<summary>Run without Docker</summary>

See [local development](guide/README.md#ref-local-development-environment) and [running without Docker](guide/README.md#ref-running-without-docker).

</details>

## Configuration

| Variable | Default | Required | Description |
| --- | --- | --- | --- |
| `APP_URL` | None | Yes | Public HTTPS origin in production; no extra path. |
| `PROXY_NETWORK` | `proxy` | Production | Existing external Docker network for the proxy. |
| `PROXY_ALIAS` | `seliworks` | No | Internal hostname used by the proxy. |
| `TRUSTED_PROXY_CIDRS` | Unset by override | Proxy setups | Restrict forwarding trust to actual proxy addresses or networks. |
| `BOOTSTRAP_EMAIL`, `BOOTSTRAP_NAME` | Set in your environment | First setup | Initial administrator identity. |
| `BACKUP_DIR` | `./backups` | No | Local directory for installation backups. |
| `SMTP_HOST` | Empty | No | Optional invoice delivery; empty disables SMTP. |

Use [.env.example](.env.example) for the full list and keep the generated `.secrets/` private. Bootstrap and migration are explicit steps, not implicit side effects of starting the web server.


### Before replacing an existing installation

1. Save a matching application and database backup.
2. Keep the exact deployment configuration and generated secrets for the restore.
3. Run migrations once against the correct database, using the same build as the app and bootstrap service.
4. Verify readiness through the HTTPS proxy before opening the service to users.

An empty SMTP setting disables invoice email. The application can still generate and download PDFs.

For the exact recovery and verification steps, keep the backup guide with your deployment notes.

## Documentation

- [Production installation, persistence and proxy setup](guide/README.md#ref-production-installation)
- [Roles and farm assignments](guide/README.md#ref-roles-and-farm-assignments)
- [PDF time sheets and billing](guide/README.md#ref-pdf-timesheets)
- [Operations, backups and recovery](guide/README.md#ref-operations)
- [Security](guide/README.md#ref-security) and [development](guide/README.md#ref-development-workflow)

## Contributing and support

Open an [issue](https://github.com/arumes31/seliworks/issues) with the app version, platform, and reproducible steps. Remove credentials, tokens, private hosts, and personal data from logs. Report vulnerabilities through [GitHub security advisories](https://github.com/arumes31/seliworks/security/advisories/new), not a public issue.

For implementation changes, use the test and development instructions in the [reference](guide/README.md).

## Star history

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=arumes31/seliworks&amp;type=Date&amp;theme=dark">
  <img src="https://api.star-history.com/svg?repos=arumes31/seliworks&amp;type=Date" alt="Star history for SeliWorks">
</picture>

## License

No license file is published. The code is available for evaluation; ask the author before reusing or redistributing it.

[badge-ci]: https://img.shields.io/github/actions/workflow/status/arumes31/seliworks/ci.yml?branch=main&style=flat-square&labelColor=black&logo=githubactions
[ci-link]: https://github.com/arumes31/seliworks/actions/workflows/ci.yml
[badge-pkg]: https://img.shields.io/badge/GHCR-seliworks-2486ed?style=flat-square&labelColor=black&logo=docker
[pkg-link]: https://github.com/arumes31/seliworks/pkgs/container/seliworks
[badge-stars]: https://img.shields.io/github/stars/arumes31/seliworks?style=flat-square&labelColor=black&logo=github
[stars-link]: https://github.com/arumes31/seliworks/stargazers
[badge-issues]: https://img.shields.io/github/issues/arumes31/seliworks?style=flat-square&labelColor=black&logo=github
[issues-link]: https://github.com/arumes31/seliworks/issues
