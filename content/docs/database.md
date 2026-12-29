---
title: Database Configuration
description: Instructions to configure PostgreSQL for Miniflux
url: docs/database.html
---

This document describes how to set up PostgreSQL for Miniflux. PostgreSQL 11 or later is required.

<p class="info">
If you use the <a href="{{< ref "docker.md" >}}#docker-compose">Docker Compose example</a>, you can skip this page: the Compose file already sets up PostgreSQL.
</p>

- [PostgreSQL Installation](#installation)
- [Database Creation](#creation)
- [Database Connection Parameters](#dsn)
- [Backup and Restore](#backup)
- [Troubleshooting](#troubleshooting)

<h2 id="installation">PostgreSQL Installation <a class="anchor" href="#installation" title="Permalink">¶</a></h2>

Install PostgreSQL with your package manager.

For example, on Debian or Ubuntu:

```bash
sudo apt install postgresql postgresql-contrib
```

<h2 id="creation">Database Creation <a class="anchor" href="#creation" title="Permalink">¶</a></h2>

Create a database user and a database owned by this user:

```bash
# Create a user named "miniflux" (you will be asked to choose a password)
sudo -u postgres createuser -P miniflux

# Create a database named "miniflux2" owned by this user
sudo -u postgres createdb -O miniflux miniflux2
```

Miniflux connects to this database with the following `DATABASE_URL` (replace `secret` with the password you chose):

```
user=miniflux password=secret dbname=miniflux2 sslmode=disable
```

<h2 id="dsn">Database Connection Parameters <a class="anchor" href="#dsn" title="Permalink">¶</a></h2>

Miniflux uses the Golang library [pq](https://github.com/lib/pq) to communicate with PostgreSQL.
The list of connection parameters is available on [this page](https://pkg.go.dev/github.com/lib/pq#hdr-Connection_String_Parameters).

The default value for `DATABASE_URL` is `user=postgres password=postgres dbname=miniflux2 sslmode=disable`.

You can also use the URL format: `postgres://miniflux:secret@localhost/miniflux2?sslmode=disable`.

Depending on your PostgreSQL setup, you might need to adjust the connection parameters accordingly.

<div class="warning">
With the URL format, special characters in the password (like <code>^</code>) must be URL encoded, otherwise you get the error <code>net/url: invalid userinfo</code>.
The <code>key=value</code> format shown above does not have this limitation.
</div>

<h2 id="backup">Backup and Restore <a class="anchor" href="#backup" title="Permalink">¶</a></h2>

All Miniflux data is stored in PostgreSQL, so backing up Miniflux means backing up its database.
Refer to the [PostgreSQL documentation](https://www.postgresql.org/docs/current/backup.html) for all the available options.

Take a custom-format dump. It is compressed, and `pg_restore` can restore it selectively:

```bash
# Backup
pg_dump -Fc miniflux2 -f miniflux.dump

# Restore, with Miniflux stopped
pg_restore --clean --if-exists -d miniflux2 miniflux.dump
```

A plain SQL dump works too, but restore it with `ON_ERROR_STOP` set. Otherwise `psql` keeps going after a failed statement and leaves the database half restored:

```bash
# Backup
pg_dump miniflux2 -f miniflux.sql

# Restore, with Miniflux stopped
psql -v ON_ERROR_STOP=1 miniflux2 < miniflux.sql
```

Stop Miniflux before restoring. A restore replaces the tables that a running instance still uses, and migrations only run at startup.

<h2 id="troubleshooting">Troubleshooting <a class="anchor" href="#troubleshooting" title="Permalink">¶</a></h2>

<span id="configuration"></span>
**Error: `pq: must be owner of extension hstore`**

Older versions of Miniflux required the `HSTORE` extension for PostgreSQL.
This is no longer the case since version 2.0.27, and Miniflux 2.2.14 includes a SQL migration that removes the extension.

This error means you initially created the `hstore` extension as a different database user than the one you are currently using for Miniflux.
To fix it, run the following SQL command as a superuser on the Miniflux database:

```sql
DROP EXTENSION hstore;
```
