---
title: Alpine Linux Installation
description: Instructions to install Miniflux on Alpine Linux
url: docs/alpine.html
---

[Alpine Linux](https://alpinelinux.org/) is a lightweight Linux distribution that is perfectly suited for running Miniflux.

<p class="info">
This package is maintained by the Alpine Linux community, not by the Miniflux project.
Report packaging issues to <a href="https://gitlab.alpinelinux.org/alpine/aports/-/issues">Alpine Linux</a>.
</p>

An APK package is available from the community repository (it was in testing previously).

Edit the file `/etc/apk/repositories` to enable the Edge repository: `http://dl-cdn.alpinelinux.org/alpine/edge/community`, and then run `apk update`.

The Miniflux installation is as simple as running:

```bash
apk add miniflux miniflux-openrc miniflux-doc
```

Do not forget to install PostgreSQL:

```bash
apk add postgresql postgresql-contrib
```

Then create the database as described in [Database Configuration]({{< ref "database.md" >}}).

On Alpine Linux, the Miniflux process is supervised by `supervise-daemon` from [OpenRC](https://github.com/OpenRC/openrc) (there is no Systemd).
The log file `/var/log/miniflux.log` is rotated with `logrotate`.

In this context, the configuration file `/etc/miniflux.conf` is used instead of environment variables:

```bash
# /etc/miniflux.conf

LOG_DATE_TIME=yes
LISTEN_ADDR=127.0.0.1:8080
DATABASE_URL=user=postgres password=secret dbname=miniflux2 sslmode=disable

# Run SQL migrations automatically:
# RUN_MIGRATIONS=1
```

To finalize the installation, create the database schema and the first user:

```bash
miniflux -c /etc/miniflux.conf -migrate
miniflux -c /etc/miniflux.conf -create-admin
```

Finally, start the application:

```bash
service miniflux start
```

Open `http://127.0.0.1:8080/` and sign in with your admin account.
To reach Miniflux from other machines, put a [reverse proxy]({{< relref "howto" >}}#reverse-proxy) in front of it or change `LISTEN_ADDR`.

Make sure to take a look at the list of [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) to customize your installation.
