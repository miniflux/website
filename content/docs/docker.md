---
title: Miniflux Installation with Docker
description: Instructions to install Miniflux with Docker
url: docs/docker.html
---

This document describes how to run Miniflux with Docker.

- [Docker Compose](#docker-compose)
- [Backup and Restore](#backup-restore)
- [How to Run the Container Manually](#docker)
- [Images, Architectures, and Tags](#registries)

<h2 id="docker-compose">Docker Compose <a class="anchor" href="#docker-compose" title="Permalink">¶</a></h2>

Docker Compose starts Miniflux and its PostgreSQL database together. This is the fastest way to get started.

1. Save this file as `compose.yaml`:

    ```yaml
    services:
      miniflux:
        image: miniflux/miniflux:latest
        ports:
          - "80:8080"
        depends_on:
          db:
            condition: service_healthy
        environment:
          - DATABASE_URL=postgres://miniflux:secret@db/miniflux?sslmode=disable
          - RUN_MIGRATIONS=1
          - CREATE_ADMIN=1
          - ADMIN_USERNAME=admin
          - ADMIN_PASSWORD=test123
          # By default, read entries are deleted after 60 days and unread entries after 180 days.
          # Bookmarked and shared entries are kept.
          # Uncomment these lines to disable automatic deletion:
          # - CLEANUP_ARCHIVE_READ_DAYS=-1
          # - CLEANUP_ARCHIVE_UNREAD_DAYS=-1
      db:
        image: postgres:18
        environment:
          - POSTGRES_USER=miniflux
          - POSTGRES_PASSWORD=secret
          - POSTGRES_DB=miniflux
        volumes:
          # You may have to adjust the volume path depending on the version of Postgres
          # Postgres 18 uses /var/lib/postgresql
          # Postgres 17 and below uses /var/lib/postgresql/data
          # See https://hub.docker.com/_/postgres#pgdata
          - miniflux-db:/var/lib/postgresql
        healthcheck:
          test: ["CMD", "pg_isready", "-U", "miniflux"]
          interval: 10s
          start_period: 30s
    volumes:
      miniflux-db:
    ```

2. Replace the example passwords. The database password `secret` appears twice and both values must match. `test123` is the password of your admin account.
3. Start the containers: `docker compose up -d`.
4. Open `http://localhost/` and sign in with the `ADMIN_USERNAME` and `ADMIN_PASSWORD` values.

What the Miniflux variables do:

- `DATABASE_URL` defines the database connection parameters.
- `RUN_MIGRATIONS=1` runs the SQL migrations automatically.
- `CREATE_ADMIN`, `ADMIN_USERNAME`, and `ADMIN_PASSWORD` create the first admin user. You can remove them after the first start.

You can also configure an optional health check for Miniflux:

```yaml
miniflux:
  image: miniflux/miniflux:latest
  healthcheck:
    test: ["CMD", "/usr/bin/miniflux", "-healthcheck", "auto"]
```

There are more examples in the Git repository with Traefik and Caddy: https://github.com/miniflux/v2/tree/main/contrib/docker-compose

<h2 id="backup-restore">Backup and Restore <a class="anchor" href="#backup-restore" title="Permalink">¶</a></h2>

With the Compose setup above, run `pg_dump` and `pg_restore` inside the `db` service:

```bash
# Backup
docker compose exec -T db pg_dump -Fc -U miniflux miniflux > miniflux.dump

# Restore, with Miniflux stopped
docker compose stop miniflux
docker compose exec -T db pg_restore --clean --if-exists -U miniflux -d miniflux < miniflux.dump
docker compose start miniflux
```

Stop Miniflux before restoring, because the restore replaces the tables the running instance uses.
The commands also work against a database that `RUN_MIGRATIONS=1` already initialized, since `--clean --if-exists` drops the existing objects first.

<h2 id="docker">How to Run the Container Manually <a class="anchor" href="#docker" title="Permalink">¶</a></h2>

Without Docker Compose, you need a PostgreSQL database first. See [Database Configuration]({{< ref "database.md" >}}).

Pull the image and run the container:

```bash
docker run -d \
  -p 80:8080 \
  --name miniflux \
  -e "DATABASE_URL=postgres://miniflux:*password*@*dbhost*/miniflux?sslmode=disable" \
  -e "RUN_MIGRATIONS=1" \
  -e "CREATE_ADMIN=1" \
  -e "ADMIN_USERNAME=*username*" \
  -e "ADMIN_PASSWORD=*password*" \
  docker.io/miniflux/miniflux:latest
```

The command above runs the migrations and creates an admin account with the chosen username and password.

Once the container is started, open `http://localhost/` (port 80 in this example) and sign in.

<h2 id="registries">Images, Architectures, and Tags <a class="anchor" href="#registries" title="Permalink">¶</a></h2>

**Container Registries:**

Docker images are published to three different container registries:

- [Docker Hub Registry](https://hub.docker.com/r/miniflux/miniflux): `docker.io/miniflux/miniflux`
- [GitHub Container Registry](https://github.com/miniflux/v2/pkgs/container/miniflux): `ghcr.io/miniflux/miniflux`
- [Quay.io RedHat Container Registry](https://quay.io/repository/miniflux/miniflux): `quay.io/miniflux/miniflux`

**Architectures:**

- `amd64`
- `arm64`
- `arm/v7`
- `arm/v6`
- `riscv64`

**Tags:**

- `latest`: Latest stable version
- `2.3.7`: Specific version
- `nightly`: Development version

It is recommended to pin a specific version to avoid unexpected updates. The list of versions is on the [releases page](/releases.html).

Make sure to review the list of [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) to customize your installation.
