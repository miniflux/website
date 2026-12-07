---
title: Debian Installation
description: Instructions to install Miniflux on Debian GNU/Linux
url: docs/debian.html
---

This document describes how to install the official Miniflux package on Debian, Ubuntu, Raspberry Pi OS, and other Debian-based distributions.

The package is available for `amd64`, `arm64`, `armhf` (32-bit Raspberry Pi), and `riscv64`.
The Miniflux daemon is supervised by systemd.

Make sure to [install and configure PostgreSQL]({{< ref "database.md" >}}) before installing Miniflux.

- [Installing Miniflux from the APT Repository](#apt-repo) (recommended)
- [Installing the Debian Package Manually](#debian-package)
- [Configuring Miniflux](#configuration)

<h2 id="apt-repo">Installing Miniflux from the APT Repository <a class="anchor" href="#apt-repo" title="Permalink">¶</a></h2>

With the APT repository, Miniflux is upgraded along with the rest of your system.

Add the repository:

```bash
echo "deb [trusted=yes lang=none] https://repo.miniflux.app/apt/ /" | sudo tee /etc/apt/sources.list.d/miniflux.list > /dev/null
```

Update the list of packages and install Miniflux:

```bash
sudo apt update
sudo apt install miniflux
```

Then [configure Miniflux](#configuration).

<h2 id="debian-package">Installing the Debian Package Manually <a class="anchor" href="#debian-package" title="Permalink">¶</a></h2>

1. Download the package for your architecture from the [GitHub Releases page](https://github.com/miniflux/v2/releases), for example `miniflux_2.x.x_amd64.deb`.
2. Install the package: `sudo apt install ./miniflux_2.x.x_amd64.deb`.

Then [configure Miniflux](#configuration).

<h2 id="configuration">Configuring Miniflux <a class="anchor" href="#configuration" title="Permalink">¶</a></h2>

1. Set `DATABASE_URL` in `/etc/miniflux.conf`, for example:

    ```bash
    DATABASE_URL=user=miniflux password=secret dbname=miniflux2 sslmode=disable
    ```

2. Create the database schema: `sudo miniflux -migrate -config-file /etc/miniflux.conf`.
3. Create an admin user: `sudo miniflux -create-admin -config-file /etc/miniflux.conf`.
4. Restart the service: `sudo systemctl restart miniflux`.
5. Check that it is running: `systemctl status miniflux`.
6. Open `http://127.0.0.1:8080/` on the server and sign in with your admin account.

Miniflux only listens on `127.0.0.1:8080` by default.
To reach it from other machines, put a [reverse proxy]({{< relref "howto" >}}#reverse-proxy) in front of it or change `LISTEN_ADDR` in `/etc/miniflux.conf`.

<p class="info">
Systemd reads the environment variables from the file <code>/etc/miniflux.conf</code>.
You must restart the service to apply the new values.
</p>

The configuration file installed by the package sets `RUN_MIGRATIONS=1`, so database migrations run automatically when the service restarts after an upgrade.
Read [Upgrading Miniflux]({{< relref "upgrade" >}}) before upgrading.

Make sure to review the list of [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) to customize your installation.

<div class="warning">
The previous repository URL <code>https://apt.miniflux.app/</code> is deprecated in favor of <code>https://repo.miniflux.app/apt/</code>.
</div>
