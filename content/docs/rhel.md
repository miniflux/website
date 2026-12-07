---
title: RHEL Installation
description: Instructions to install Miniflux on RHEL distros
url: docs/rhel.html
---

This document describes how to install the official Miniflux package on RHEL-compatible Linux distributions such as Red Hat Enterprise Linux, Fedora, CentOS Stream, Rocky Linux, or AlmaLinux.

The RPM package is available for `x86_64`. On other architectures, use [Docker]({{< ref "docker.md" >}}) or the [precompiled binary]({{< ref "binary.md" >}}).
The Miniflux daemon is supervised by systemd.

Make sure to [install and configure PostgreSQL]({{< ref "database.md" >}}) before installing Miniflux.

- [Installing Miniflux from the YUM Repository](#rpm-repo) (recommended)
- [Installing the RPM Package Manually](#rpm-package)
- [Configuring Miniflux](#configuration)

<h2 id="rpm-repo">Installing Miniflux from the YUM Repository <a class="anchor" href="#rpm-repo" title="Permalink">¶</a></h2>

With the YUM repository, Miniflux is upgraded along with the rest of your system.

Create the file `/etc/yum.repos.d/miniflux.repo`:

```
[miniflux]
name=Miniflux Repository
baseurl=https://repo.miniflux.app/yum/
enabled=1
gpgcheck=0
```

Then install the package:

```bash
sudo dnf install -y miniflux
```

Then [configure Miniflux](#configuration).

<h2 id="rpm-package">Installing the RPM Package Manually <a class="anchor" href="#rpm-package" title="Permalink">¶</a></h2>

1. Download the RPM package from the [GitHub Releases page](https://github.com/miniflux/v2/releases), for example `miniflux-2.x.x-1.0.x86_64.rpm`.
2. Install the package: `sudo dnf install ./miniflux-2.x.x-1.0.x86_64.rpm`.

Then [configure Miniflux](#configuration).

<h2 id="configuration">Configuring Miniflux <a class="anchor" href="#configuration" title="Permalink">¶</a></h2>

1. Set `DATABASE_URL` in `/etc/miniflux.conf`, for example:

    ```bash
    DATABASE_URL=user=miniflux password=secret dbname=miniflux2 sslmode=disable
    ```

2. Create the database schema: `sudo miniflux -migrate -config-file /etc/miniflux.conf`.
3. Create an admin user: `sudo miniflux -create-admin -config-file /etc/miniflux.conf`.
4. Enable and start the service: `sudo systemctl enable --now miniflux`.
5. Check that it is running: `systemctl status miniflux`.
6. Open `http://127.0.0.1:8080/` on the server and sign in with your admin account.

Miniflux only listens on `127.0.0.1:8080` by default.
To reach it from other machines, put a [reverse proxy]({{< relref "howto" >}}#reverse-proxy) in front of it or change `LISTEN_ADDR` in `/etc/miniflux.conf`.

<p class="info">
Systemd reads the environment variables from the file <code>/etc/miniflux.conf</code>.
You must restart the service to apply any new values.
</p>

The configuration file installed by the package sets `RUN_MIGRATIONS=1`, so database migrations run automatically when the service restarts after an upgrade.
Read [Upgrading Miniflux]({{< relref "upgrade" >}}) before upgrading.

Make sure to review the list of [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) to customize your installation.

<div class="warning">
The previous repository URL <code>https://rpm.miniflux.app/x86_64/</code> is deprecated in favor of <code>https://repo.miniflux.app/yum/</code>.
</div>
