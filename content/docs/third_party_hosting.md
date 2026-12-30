---
title: Third-Party Hosting and Platforms
description: Companies that offer one-click installers or hosting for Miniflux
url: docs/third_party_hosting.html
aliases:
- /docs/cloudron.html
---

<div class="warning">
The services below are run by independent companies.
They are not operated, reviewed, or endorsed by the Miniflux project.
For help, contact the provider, not the Miniflux issue tracker.
</div>

To install Miniflux yourself, follow the [installation instructions]({{< ref "installation.md" >}}).

<h2 id="providers">Providers <a class="anchor" href="#providers" title="Permalink">¶</a></h2>

Provider   |  What it is                                                                                      |  Links
-----------|--------------------------------------------------------------------------------------------------|--------------------------------------------------------------
1ClickOps  |  One-click installer that runs Miniflux and PostgreSQL on a server you rent.                   |  [Miniflux page](https://www.1clickops.com/apps/miniflux)
Appdonia   |  One-click app installer for your own server.                                                    |  [Miniflux page](https://appdonia.com/self-host/miniflux)
Cloudron   |  App platform installed on your own server. The Miniflux package is maintained by the Cloudron team. |  [Install](https://cloudron.io/button.html?app=app.miniflux.cloudronapp), [Forum](https://forum.cloudron.io/category/144/miniflux), [Package source](https://git.cloudron.io/packages/miniflux-app)
Cloudzy    |  One-click app image that deploys Miniflux with Docker Compose on a VPS you rent from Cloudzy. |  [Miniflux page](https://cloudzy.com/marketplace/miniflux)
Gregale    |  Hosting for Miniflux with managed PostgreSQL and separate tasks for feed refreshes.                |  [Miniflux setup](https://github.com/gregale-dev/miniflux-postgres#readme), [Database roles](https://gregale.dev/docs/postgres-connect-app#choose-the-access-level)
Hostim     |  Managed hosting: a one-click template runs Miniflux with managed PostgreSQL and persistent database storage. |  [Miniflux page](https://hostim.dev/docs/templates/miniflux/), [Deploy](https://console.hostim.dev/dashboard?preview=1&modal=1&template=miniflux)
Hostinger  |  One-click Docker template that deploys Miniflux on a VPS you rent from Hostinger.             |  [Miniflux page](https://www.hostinger.com/applications/miniflux)
NodeRings  |  One-click deploy of Miniflux on a VPS from a choice of independent providers.  |  [Miniflux page](https://noderings.com/deploy/miniflux)
Pethost    |  Hosting platform for Docker Compose projects; a one-click template runs Miniflux and PostgreSQL. |  [Miniflux page](https://pethost.dev/templates/miniflux/)
PlayNHost  |  Managed hosting: Miniflux and PostgreSQL installed for you on their own server, with an HTTPS address and nightly backups. |  [Miniflux page](https://playnhost.com/apps/miniflux/)
Weeny Cloud |  One-click Docker template that runs Miniflux and PostgreSQL on a VM you administer.         |  [Miniflux page](https://weeny.cloud/deploy/miniflux)

<h2 id="listing">Adding a Provider <a class="anchor" href="#listing" title="Permalink">¶</a></h2>

To be listed, open a pull request on the [website repository](https://github.com/miniflux/website) that adds one row to the table above:

- Keep the description to one neutral sentence: no pricing, rankings, or marketing claims.
- Link to the page of your service that is about Miniflux.
- Your users get support from you, not from the Miniflux project.
- Entries whose links break or whose service is discontinued are removed.
