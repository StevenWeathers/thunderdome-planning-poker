# Development

## Table of Contents

* [Code Standards](#code-standards)
   * [Frontend](#frontend)
   * [Go](#go)
* [Developing locally](#developing-locally)
   * [Building and running with Docker Compose](#building-and-running-with-docker-compose)
   * [Build and Run without Docker Compose](#build-and-run-without-docker-compose)
   * [Creating SQL Migrations](#creating-sql-migrations)
   * [Adding new Localizations](#adding-new-localizations)
   * [Format code before commit](#format-code-before-commit)

## Code Standards

### Frontend

- Follow [Typescript](https://www.typescriptlang.org/) and [Svelte](https://svelte.dev/) best practices

### Go

- [Code Review Comments guide](https://go.dev/wiki/CodeReviewComments) from the Go project should be
  followed

## Developing locally

There are a few ways to run the application locally, the easiest way is to
use [Docker Compose](https://docs.docker.com/compose/), but you can also run
the application directly on your machine provided you have the dependencies installed.

- [Building and running with Docker Compose](#building-and-running-with-docker-compose)
- [Build and Run without Docker Compose](#build-and-run-without-docker-compose)
- [Creating SQL Migrations](#creating-sql-migrations)
- [Adding new Localizations](#adding-new-localizations)
- [Format code before commit](#format-code-before-commit)

## Building and running with Docker Compose

```
docker-compose up --build
```

## Build and Run without Docker Compose

### Prerequisites

- [Postgres](https://www.postgresql.org/download/)
- [Go](https://golang.org/dl/)
- [Node.js](https://nodejs.org/en/download/)
- [Task](https://taskfile.dev/#/) (recommended) is used to manage development tasks in the project.
- [Goose](https://github.com/pressly/goose) (recommended) is used to manage SQL migrations
- [Caddy Server](https://caddyserver.com/) (optional) is used to run locally with HTTPS

### Install dependencies

With [Task](https://taskfile.dev/#/) running the `task install` command will install dependencies

OR manually run the following commands

```bash
go mod download
cd ui
npm ci
npx playwright install --with-deps
```

#### Build and run

Postgres must be running with the same configuration as in the `docker-compose.yml` file.

With [Task](https://taskfile.dev/#/) run the `task dev` command to build and run the application then visit
[http://localhost:8080](http://localhost:8080) in your browser.

Or `task dev-secure` to run with HTTPS (using Caddy) then
visit [https://thunderdome.localhost](https://thunderdome.localhost) in your browser.

### Trying organization SSO locally

[Organization SSO](CONFIGURATION.md#organization-sso) only talks to identity providers over HTTPS, so a local one
needs a certificate your machine trusts. `docker-compose.sso.yml` adds [Dex](https://dexidp.io/) for that, with
[mkcert](https://github.com/FiloSottile/mkcert) making the certificate.

1. Install mkcert, then once per machine run `mkcert -install` and make the certificate Dex serves. Run the second
   command from the repository root:

   ```bash
   mkcert -install
   mkcert -cert-file build/dex/certs/dex.pem -key-file build/dex/certs/dex-key.pem localhost 127.0.0.1
   ```

   The certificates stay out of git. Go reads the system trust store, so after `mkcert -install` the server trusts
   them without any setting. Restart your browser if it was open.
2. Run `task dev-sso`, then open [https://thunderdome.localhost](https://thunderdome.localhost). It's `task dev-go-full`
   (Caddy for HTTPS, the S3 bucket, and email sent to the mail catcher at
   [http://localhost:8025](http://localhost:8025)) with a non-default `CONFIG_AES_HASHKEY` (Organization SSO is off
   without one), and `127.0.0.1/32` allowed as an identity provider address (without it Thunderdome refuses to call
   Dex on your own machine).
3. Sign in as an admin, create an organization, and copy its ID from the address of its page.
4. Start Dex for that organization. Dex only allows exact redirect URIs, so it needs the ID:

   ```bash
   SSO_ORG_ID=<organization id> docker compose -f docker-compose.yml -f docker-compose.sso.yml up -d dex
   ```

   Run it again with another ID for another organization. If Dex doesn't start,
   `docker compose -f docker-compose.yml -f docker-compose.sso.yml logs dex-config` says why.
5. In the organization's settings, open **Organization SSO** and enter:

   | Field         | Value                           |
   |---------------|---------------------------------|
   | Issuer URL    | `https://localhost:5556/dex`    |
   | Client ID     | `thunderdome`                   |
   | Client secret | `thunderdome-dev-secret`        |

   Add the domain `example.test` (and `example.dev` to try a renamed domain). Dex users can't be checked against
   real DNS, so verify it by setting `verified_date` on its `org_sso_domain` row:

   ```bash
   docker compose exec db psql -U thor thunderdome -c "UPDATE thunderdome.org_sso_domain SET verified_date = NOW()"
   ```

   Then **Test sign in**, and turn SSO on.

Dex has three users, all with the password `password`: `alice@example.test`, `bob@example.test` and
`alice@example.dev`. Dex says every email is verified, so it can't show the confirmation emails; the unit and
database tests cover those, but linking an identity of another domain (`alice@example.dev` to an account at
`example.test`) always emails a link to the account's own address, which you'll find in the mail catcher. Stop Dex
with `docker compose -f docker-compose.yml -f docker-compose.sso.yml rm -sf dex dex-config`.

### Format code before commit

- Using the above dev Task(s) will automatically handle this for you.

If you've setup Task simply `task format` to format all go and frontend code before commit, otherwise `make format` is
still available for those with make installed.

- not doing so can result in a failed build on GitHub

### Restful API Changes

- Using the above dev Task(s) will automatically handle this for you.

The restful API is documented using swagger comments in the Go code, any changes to that documentation require
regenerating the docs with the following commands and committing the updated docs with the changes.

With [Task](https://taskfile.dev/#/) `task gen-swag` will regenerate the swagger docs

OR manually run the following commands

```bash
go tool swag fmt
go tool swag init -g internal/http/http.go -o docs/swagger
```

### Creating SQL Migrations

Generate new migration file using the following command, replacing `SHORT_DESCRIPTIVE_FILNAME` with a short descriptive
name for the migration example `create_poker_table`.

```
go tool goose -dir internal/db/migrations create SHORT_DESCRIPTIVE_FILNAME sql
```

### Adding new Localizations

**Thunderdome** supports Locale selection on the UI (Default en-US)

Adding new locale's involves just a few steps.

1. First by copying the `ui/src/i18n/en/index.ts` into the new locale folder
   at `ui/src/i18n/{locale}/index.ts` using the two letter locale code for the directory name and translating all
   the values.
2. Second, the locale will need to be added to the locales list used by switcher component
   in ```ui/config.js``` ```locales``` object
3. Run `npm run locales` in `ui` directory to generate the new locale types used by the build process
4. commit changes and open PR