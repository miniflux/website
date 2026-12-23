---
title: Installation Instructions
description: Instructions to install Miniflux on your own server
url: docs/installation.html
---

Miniflux is a single program that stores its data in a PostgreSQL database.
Pick one of the installation methods below. If you are not sure, start with Docker Compose: it is the fastest way to get a working instance.

- [What You Need](#requirements)
- [Quick Start with Docker Compose](#quick-start)
- [Official Installation Methods](#packages)
- [Community Packages](#community-packages)
- [After Installing](#next-steps)

<h2 id="requirements">What You Need <a class="anchor" href="#requirements" title="Permalink">¶</a></h2>

- A server or computer running Linux, macOS, FreeBSD, or OpenBSD. See the full list of [requirements]({{< relref "requirements" >}}).
- PostgreSQL 11 or later. Docker Compose sets it up for you. For the other methods, follow the [Database Configuration]({{< ref "database.md" >}}) guide first.

<h2 id="quick-start">Quick Start with Docker Compose <a class="anchor" href="#quick-start" title="Permalink">¶</a></h2>

1. Install [Docker](https://docs.docker.com/engine/install/) with the Compose plugin.
2. Save the [Docker Compose example]({{< ref "docker.md" >}}#docker-compose) as `compose.yaml` and replace the example passwords.
3. Start Miniflux and its database: `docker compose up -d`.
4. Open `http://localhost/` and sign in with the admin username and password you chose.

<h2 id="packages">Official Installation Methods <a class="anchor" href="#packages" title="Permalink">¶</a></h2>

These methods are maintained by the Miniflux project and are updated with every release.

Method                                   |  Best for                                                      |  Guide
-----------------------------------------|----------------------------------------------------------------|------------------------------------------------
Docker                                   |  Any system that runs Docker, including Raspberry Pi            |  [Docker Installation]({{< ref "docker.md" >}})
Debian, Ubuntu, Raspberry Pi OS          |  Debian-based servers, with an APT repository                  |  [Debian Installation]({{< ref "debian.md" >}})
RHEL, Fedora, Rocky Linux, AlmaLinux     |  RPM-based servers (x86_64), with a YUM repository             |  [RPM Installation]({{< ref "rhel.md" >}})
Precompiled binary                       |  Any other Linux, macOS, FreeBSD, or OpenBSD system            |  [Manual Installation]({{< ref "binary.md" >}})
Source code                              |  Developers and unsupported platforms                          |  [Building Miniflux](https://github.com/miniflux/v2/blob/main/CONTRIBUTING.md#building)

Packages and binaries are attached to each release on the [GitHub Releases page](https://github.com/miniflux/v2/releases).

<h2 id="community-packages">Community Packages <a class="anchor" href="#community-packages" title="Permalink">¶</a></h2>

These packages are maintained by Linux distributions and operating systems, not by the Miniflux project.
They may lag behind the latest release. Report packaging issues to their maintainers.

Platform      |  Package
--------------|------------------------------------------------------------------------------------------------------
Alpine Linux  |  https://git.alpinelinux.org/aports/tree/community/miniflux ([installation guide]({{< ref "alpine.md" >}}))
Arch Linux    |  https://archlinux.org/packages/extra/x86_64/miniflux/
Debian        |  https://packages.debian.org/trixie/miniflux
Ubuntu        |  https://packages.ubuntu.com/noble/miniflux
FreeBSD       |  https://www.freshports.org/www/miniflux/
Nix           |  https://github.com/NixOS/nixpkgs/tree/master/pkgs/by-name/mi/miniflux

<h2 id="next-steps">After Installing <a class="anchor" href="#next-steps" title="Permalink">¶</a></h2>

- Sign in with the admin account you created during installation.
- Set [`BASE_URL`](https://github.com/miniflux/v2/blob/main/docs/configuration.md#base_url) to the address you will use to reach Miniflux.
- Packages and binaries listen on `127.0.0.1:8080` by default, so Miniflux is only reachable from the server itself.
  Put a [reverse proxy]({{< relref "howto" >}}#reverse-proxy) in front of it, or change [`LISTEN_ADDR`](https://github.com/miniflux/v2/blob/main/docs/configuration.md#listen_addr).
  The Docker image listens on all interfaces.
- Serve Miniflux over HTTPS, for example with [Let's Encrypt]({{< relref "howto" >}}#lets-encrypt).
- Entries are deleted on a schedule: read entries after 60 days and unread entries after 180 days by default, while bookmarked and shared entries are kept. Archived entries are removed from the database and cannot be imported again, so adjust [`CLEANUP_ARCHIVE_READ_DAYS`](https://github.com/miniflux/v2/blob/main/docs/configuration.md#cleanup_archive_read_days) and [`CLEANUP_ARCHIVE_UNREAD_DAYS`](https://github.com/miniflux/v2/blob/main/docs/configuration.md#cleanup_archive_unread_days) before you rely on Miniflux to keep old entries.
- Review the [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) and read how to [upgrade Miniflux]({{< relref "upgrade" >}}).

Some companies offer one-click installers or hosting for Miniflux. They are not maintained by the Miniflux project: see [Third-Party Hosting and Platforms]({{< ref "third_party_hosting.md" >}}).
