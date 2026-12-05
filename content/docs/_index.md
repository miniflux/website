---
title: Documentation
description: Miniflux's Documentation
aliases:
- /docs/services.html
---
## Administration Guide

- [Requirements]({{< relref requirements >}})
- [Installation Instructions]({{< relref installation >}})
    - [Docker Installation]({{< ref "docker.md" >}})
    - [Debian/Ubuntu/Raspberry Pi OS Installation]({{< ref "debian.md" >}})
    - [RHEL/Fedora Installation]({{< ref "rhel.md" >}})
    - [Manual Binary Installation]({{< ref "binary.md" >}})
    - [Alpine Linux Installation]({{< ref "alpine.md" >}}) (community package)
    - [Database Configuration]({{< ref "database.md" >}})
- [Third-Party Hosting and Platforms]({{< relref third_party_hosting >}})
- [Configuration Parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md)
- [Command Line Usage](https://github.com/miniflux/v2/blob/main/docs/cli.md)
- [Upgrading the Application]({{< relref upgrade >}})
- [How-To's]({{< relref howto >}})
- [Migration from Older Versions]({{< relref migration >}})

## User Guide

- [Filter, Rewrite and Scraper Rules](https://github.com/miniflux/v2/blob/main/docs/rules.md)
- [Third-Party Applications]({{< relref "/apps.md" >}})
    - [Fever API]({{< relref "fever.md" >}})
    - [Google Reader API]({{< relref "google_reader.md" >}})
- [Integrations]({{< relref "integrations.md" >}})
    - [Matrix]({{< relref "matrix.md" >}})
    - [Ntfy]({{< relref "ntfy.md" >}})
    - [RSS-Bridge]({{< relref "rss_bridge.md" >}})
    - [Telegram]({{< relref "telegram.md" >}})
    - [Webhooks](https://github.com/miniflux/v2/blob/main/docs/webhooks.md)

## Development Guide

- [Development Guide](https://github.com/miniflux/v2/blob/main/CONTRIBUTING.md)
- [Internationalization](https://github.com/miniflux/v2/blob/main/internal/locale/README.md)
- [API reference]({{< relref api >}})
