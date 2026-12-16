# Installing Thunderdome

This guide provides detailed instructions for installing and setting up Thunderdome using different methods.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation Methods](#installation-methods)
- [Running more than one instance](#running-more-than-one-instance)
- [Configuration](#configuration)
- [Verification](#verification)
- [How to run DB Migrations and when necessary](#how-to-run-db-migrations-and-when-necessary)
- [Troubleshooting](#troubleshooting)
- [Upgrading from v2 to v3](#upgrading-from-v2-to-v3)

## Prerequisites

- PostgreSQL database
- SMTP server for email functionality
- Docker (optional)
- Kubernetes cluster (optional)
- Helm (optional, for K8s installation)

## Installation Methods

### 1. Docker Installation

1. Pull the latest Docker image:
```bash
docker pull stevenweathers/thunderdome-planning-poker
```

2. Create an `.env` file with your configuration:
```properties
DB_HOST=your-db-host
DB_PORT=5432
DB_NAME=thunderdome
DB_USER=your-db-user
DB_PASSWORD=your-db-password
SMTP_HOST=your-smtp-host
SMTP_PORT=587
SMTP_USER=your-smtp-user
SMTP_PASSWORD=your-smtp-password
APP_HOST=your-domain.com
```

3. Run the container:
```bash
docker run -d \
  --name thunderdome \
  --env-file .env \
  -p 8080:8080 \
  stevenweathers/thunderdome-planning-poker
```

### 2. Binary Installation

1. Download the latest release from [GitHub Releases](https://github.com/StevenWeathers/thunderdome-planning-poker/releases/latest)

2. Extract the binary

3. Set up environment variables (same as Docker configuration above)

4. Run the binary:
```bash
./thunderdome serve
```

### 3. Kubernetes Installation

1. Navigate to the Helm charts directory:
```bash
cd ./build/helm
```

2. Install PostgreSQL database:
```bash
helm install -f thunderdome-db.yaml thunderdome-db ./db
```

3. Install mail server:
```bash
helm install -f thunderdome-mail.yaml thunderdome-mail ./app
```

4. Install Thunderdome:
```bash
helm install -f thunderdome.yaml thunderdome ./app
```

5. Access the application:
```bash
kubectl port-forward svc/thunderdome 8080:8080
```

## Running more than one instance

One instance is enough for most sites. Run more for availability or to spread people across servers, once you have a
websocket bus for them to share rooms through. Without one, two people in the same game on different instances can't see
each other. Set `WS_BUS_DRIVER` to one of the following on every instance, with the settings in the
[Configuration Guide](CONFIGURATION.md#running-more-than-one-instance), then put the instances behind a load balancer
that doesn't need to know which game anyone is in.

| Driver     | Choose it when                                                                  | Needs                         | Mind                                                                                   |
|------------|---------------------------------------------------------------------------------|-------------------------------|----------------------------------------------------------------------------------------|
| `memory`   | You run one instance. The default                                               | Nothing                       | Rooms live in the instance                                                             |
| `postgres` | You want more instances with nothing new to run, and have a few of them          | The database you already have | Every instance hears every room, and the listening connection can't use PgBouncer in transaction pooling mode |
| `nats`     | You have or want a NATS server or cluster. Light, and each instance hears only its rooms | A NATS server           | Events over the server's `max_payload`, 1 MB by default, are refused                    |
| `redis`    | You already run Redis or Valkey, including Sentinel or a cluster                | Redis 6 or later, 7 for a cluster | Pub/Sub, not Streams, so nothing is kept                                           |

- **Start with `postgres`** if you aren't sure. It adds no service and suits a handful of instances. Move to `nats` or
  `redis` when many instances make every one hearing every room wasteful.
- **Switching drivers is a restart.** Nothing is stored on the bus, so change the setting on every instance and restart
  them together. Open games reconnect by themselves.
- **Instances can start together.** Each takes a lock on the database while it runs the migrations, so one that starts
  while another is migrating waits for it and then has nothing left to apply. Wait for `/readyz` before sending it
  traffic.
- **Keep the instances on one version while they run together.** During a rolling update, instances of two versions share
  rooms for a short time, so avoid updates that change what the live events carry without reading the release notes.
- **Check readiness at `/readyz`,** which answers 503 while the bus can't be reached, and liveness at `/healthz`.
  With the Helm chart, set `replicaCount` above 1, `probes.enabled: true`, and `WS_BUS_DRIVER` and the settings of the
  driver in `env`, with passwords under `secrets`:

```yaml
app:
  replicaCount: 3
  probes:
    enabled: true
  container:
    env:
      - key: WS_BUS_DRIVER
        value: postgres
```

- **To try it on one machine,** `docker compose -f docker-compose.yml -f docker-compose.cluster.yml up --build` starts a
  second instance on port 8081 that shares rooms with the first through the database. Add `docker-compose.nats.yml` or
  `docker-compose.redis.yml` and `WS_BUS_DRIVER=nats` or `redis` to try those.

## Configuration

For detailed configuration options, refer to the [Configuration Guide](CONFIGURATION.md).

## Verification

After installation:

1. Access Thunderdome at `http://localhost:8080` (or your configured domain)
2. Create an admin account on first run
3. Verify email functionality by testing the registration process

## How to run DB Migrations and when necessary

By default Thunderdome will automatically attempt to run the db migrations, however there may be usecases where you want to manually run the migrations.

### Migration subcommands:

`./thunderdome-planning-poker migrate up` to Run all pending migrations
`./thunderdome-planning-poker migrate down` to Rollback the last migration
`./thunderdome-planning-poker migrate status` to Show migration status

## Troubleshooting

- Check logs for any startup errors
- Verify database connection and credentials
- Ensure SMTP server is properly configured
- Confirm proper network connectivity and port availability

For additional help, refer to the [User Guide](GUIDE.md) or open an issue on GitHub.

## Upgrading from v2 to v3

If you're upgrading from version 2.x.x to 3.x.x:

1. Review breaking changes in v3 (notably removal of Dicebear Avatars service)
2. If using docker-compose, upgrade PostgreSQL to version 15
3. Run the latest 2.x.x release to complete SQL migrations
4. Run the latest 3.x.x release