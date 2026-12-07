---
title: Manual Binary Installation
description: Instructions to install the Miniflux binary manually
url: docs/binary_installation.html
---

This document describes how to install the precompiled Miniflux binary.
Use it on systems without an official package, such as other Linux distributions, macOS, FreeBSD, or OpenBSD.

Make sure to [install and configure PostgreSQL]({{< ref "database.md" >}}) before installing Miniflux.

1. Download the binary for your system from the [GitHub Releases page](https://github.com/miniflux/v2/releases).
   The files are named after the operating system and architecture, for example `miniflux-linux-amd64`, `miniflux-linux-arm64`, `miniflux-darwin-arm64`, or `miniflux-freebsd-amd64`.
   A `.sha256` file with the checksum is published next to each binary.
   On a Raspberry Pi, use `miniflux-linux-arm64` with a 64-bit OS, `miniflux-linux-armv7` with a 32-bit OS on a Pi 2 or later, and `miniflux-linux-armv6` on a Pi 1, Zero, or Zero W.
2. Install it as `/usr/local/bin/miniflux`:

    ```bash
    sudo install -m 755 miniflux-linux-amd64 /usr/local/bin/miniflux
    ```

3. Set the database connection parameters:

    ```bash
    export DATABASE_URL="user=miniflux password=secret dbname=miniflux2 sslmode=disable"
    ```

4. Create the database schema: `miniflux -migrate`.
5. Create an admin user: `miniflux -create-admin`.
6. Start the application: `miniflux`.
7. Open `http://127.0.0.1:8080/` and sign in with your admin account.

Miniflux only listens on `127.0.0.1:8080` by default.
To reach it from other machines, put a [reverse proxy]({{< relref "howto" >}}#reverse-proxy) in front of it or change `LISTEN_ADDR`.

<p class="info">
It is recommended to configure a process manager like systemd or supervisord to supervise the Miniflux daemon.
The <a href="https://github.com/miniflux/v2/blob/main/packaging/systemd/miniflux.service">systemd unit used by the official packages</a> is a good starting point.
</p>

You can also [build the application from the source code](https://github.com/miniflux/v2/blob/main/CONTRIBUTING.md#building).

Make sure to review the list of [configuration parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md) to customize your installation.
