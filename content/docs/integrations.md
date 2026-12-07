---
title: Integrations
description: Send entries from Miniflux to bookmark managers, read-it-later services, and notification services
url: /docs/integrations.html
aliases:
- /docs/betula.html
- /docs/instapaper.html
- /docs/karakeep.html
- /docs/notion.html
- /docs/nunux_keeper.html
- /docs/pinboard.html
- /docs/pocket.html
- /docs/wallabag.html
---

Integrations send entries from Miniflux to other services.
Each user enables them in **Settings > Integrations**, and several integrations can be active at the same time.

There are two kinds of integrations:

- **[Save articles](#save)**: Miniflux sends an entry when you save it with the **Save** button, the `s` keyboard shortcut, or the REST API. In apps connected with the Google Reader API or the Fever API, starring an entry also sends it.
- **[Notifications](#notifications)**: Miniflux sends the new entries found each time a feed is refreshed.

By default, Miniflux refuses to send requests to private networks.
If a service runs on your local network or on the same machine as Miniflux, the administrator must set `INTEGRATION_ALLOW_PRIVATE_NETWORKS=1`.
See [Configuration Parameters](https://github.com/miniflux/v2/blob/main/docs/configuration.md).

<h2 id="save">Save Articles <a class="anchor" href="#save" title="Permalink">¶</a></h2>

Service                                 | What it is                                    | What you need
----------------------------------------|-----------------------------------------------|------------------------------------
[Archive.org](#archiveorg)              | Web archive (Wayback Machine)                 | Nothing
[Betula](#betula)                       | Self-hosted bookmarking service               | Server URL, token
[Cubox](#cubox)                         | Read-it-later and bookmarking service         | API link
[Espial](#espial)                       | Self-hosted bookmark server                   | URL, API key
[Instapaper](#instapaper)               | Read-it-later service                         | Username, password
[Karakeep](#karakeep)                   | Bookmark manager, can be self-hosted          | API endpoint, API key
[LinkAce](#linkace)                     | Self-hosted bookmark archive                  | URL, API token
[Linkding](#linkding)                   | Self-hosted bookmark manager                  | URL, API token
[LinkTaco](#linktaco)                   | Bookmarking service                           | API token, organization slug
[Linkwarden](#linkwarden)               | Bookmark manager, can be self-hosted          | URL, access token
[Notion](#notion)                       | Note-taking application                       | Integration secret, page ID
[Nunux Keeper](#nunux-keeper)           | Personal content curation service             | API URL, API key
[Omnivore](#omnivore)                   | Read-it-later application, self-hosted only   | API endpoint, API key
[Pinboard](#pinboard)                   | Bookmarking service                           | API token
[Raindrop](#raindrop)                   | Bookmark manager                              | Test token, collection ID
[Readeck](#readeck)                     | Self-hosted read-it-later application         | URL, API token
[Readwise Reader](#readwise)            | Read-it-later service                         | Access token
[Shaarli](#shaarli)                     | Self-hosted bookmarking service               | URL, API secret
[Shiori](#shiori)                       | Self-hosted bookmark manager                  | URL, username, password
[Wallabag](#wallabag)                   | Read-it-later application, can be self-hosted | URL, API client, username, password

Fields such as tags are optional.

<h3 id="archiveorg">Archive.org <a class="anchor" href="#archiveorg" title="Permalink">¶</a></h3>

Miniflux asks the [Wayback Machine](https://web.archive.org/) to archive the page of the entry.
There is nothing to configure.
Pages already archived in the last 15 days are not archived again.

<h3 id="betula">Betula <a class="anchor" href="#betula" title="Permalink">¶</a></h3>

[Betula](https://betula.mycorrhiza.wiki) is a self-hosted bookmarking service.

- **Betula server URL**: the root URL of your Betula installation, for example `https://links.example.org`.
- **Betula Token**: a Betula session token. Copy it in Betula from **Your profile > Sessions > Copy token**.

<h3 id="cubox">Cubox <a class="anchor" href="#cubox" title="Permalink">¶</a></h3>

[Cubox](https://cubox.cc/) is a read-it-later and bookmarking service.

- **Cubox API link**: your personal save link, for example `https://cubox.pro/c/api/save/xxx`. See the [Cubox documentation](https://help.cubox.cc/save/api/) to find it.

<h3 id="espial">Espial <a class="anchor" href="#espial" title="Permalink">¶</a></h3>

[Espial](https://github.com/jonschoning/espial) is a self-hosted bookmark server.

- **Espial API Endpoint**: the root URL of your Espial instance.
- **Espial API key**: generate it in the Espial settings.
- **Espial Tags**: tags added to each bookmark.

<h3 id="instapaper">Instapaper <a class="anchor" href="#instapaper" title="Permalink">¶</a></h3>

[Instapaper](https://www.instapaper.com/) is a read-it-later service.

- **Instapaper Username** and **Instapaper Password**: the credentials of your Instapaper account.

<h3 id="karakeep">Karakeep <a class="anchor" href="#karakeep" title="Permalink">¶</a></h3>

[Karakeep](https://karakeep.app/) (formerly Hoarder) is a bookmark manager that can also be self-hosted.

- **Karakeep API key**: in Karakeep, click on the user icon in the top right corner, then **User Settings > API Keys > New API Key**. Give it a name and click **Create**.
- **Karakeep API Endpoint**: the full URL of the bookmarks endpoint, for example `https://karakeep.example.com/api/v1/bookmarks`. Saving fails if you enter only the root URL.
- **Karakeep Tags**: a comma-separated list of tags.

<h3 id="linkace">LinkAce <a class="anchor" href="#linkace" title="Permalink">¶</a></h3>

[LinkAce](https://www.linkace.org/) is a self-hosted bookmark archive. Miniflux uses version 2 of the LinkAce API.

- **LinkAce API Endpoint**: the root URL of your LinkAce instance.
- **LinkAce API key**: create an API token in the LinkAce user settings.
- **LinkAce Tags**: tags added to each link.
- **Mark link as private** and **Disable link check** set the matching options on each link.

<h3 id="linkding">Linkding <a class="anchor" href="#linkding" title="Permalink">¶</a></h3>

[Linkding](https://github.com/sissbruecker/linkding) is a self-hosted bookmark manager.

- **Linkding API Endpoint**: the root URL of your Linkding instance.
- **Linkding API key**: the REST API token shown in Linkding under **Settings > Integrations**.
- **Linkding Tags**: tags added to each bookmark.
- **Mark bookmark as unread**: marks the bookmark as unread in Linkding.

<h3 id="linktaco">LinkTaco <a class="anchor" href="#linktaco" title="Permalink">¶</a></h3>

[LinkTaco](https://linktaco.com/) is a bookmarking service.

- **LinkTaco API Token**: a personal access token. Create it at <https://linktaco.com/oauth2/personal>.
- **Organization Slug**: the slug of the LinkTaco organization that receives the links.
- **Tags**: up to 10 comma-separated tags.
- **Visibility**: public or private. Private links require a paid LinkTaco account.

<h3 id="linkwarden">Linkwarden <a class="anchor" href="#linkwarden" title="Permalink">¶</a></h3>

[Linkwarden](https://linkwarden.app/) is a bookmark manager that can also be self-hosted.

- **Linkwarden Base URL**: the root URL of your Linkwarden instance.
- **Linkwarden API key**: create an access token in Linkwarden under **Settings > Access Tokens**.
- **Linkwarden Collection ID**: optional. The ID of the collection that receives the links. If empty, Linkwarden chooses the collection.

<h3 id="notion">Notion <a class="anchor" href="#notion" title="Permalink">¶</a></h3>

[Notion](https://www.notion.com/) is a note-taking application. Miniflux adds each saved entry to a Notion page.

1. Go to <https://www.notion.so/my-integrations> and click on **New Integration**.
1. Fill in the required fields and select your workspace.
1. Once submitted, open the **Secret** tab of your integration and copy the secret. Paste it in **Notion Secret Token** in Miniflux.
1. In Notion, create a new page and open the `...` menu in the top right corner.
1. Under **Add Connections**, select the integration created earlier.
1. Open the `...` menu again and click on **Copy link**. The link looks like `https://www.notion.so/<user>/<page-name>-1429989fe8ac4effbc8f57f56486db54?pvs=4`. The **Notion Page ID** is the last part of the path: `1429989fe8ac4effbc8f57f56486db54`.

<h3 id="nunux-keeper">Nunux Keeper <a class="anchor" href="#nunux-keeper" title="Permalink">¶</a></h3>

[Nunux Keeper](https://github.com/nunux-keeper) is a personal content curation service.

- **Nunux Keeper API Endpoint**: the root URL of your instance. For the hosted version, use `https://api.nunux.org/keeper`.
- **Nunux Keeper API key**: in Nunux Keeper, open the settings, go to **API key**, and choose **Regenerate API key**.

<h3 id="omnivore">Omnivore <a class="anchor" href="#omnivore" title="Permalink">¶</a></h3>

[Omnivore](https://github.com/omnivore-app/omnivore) is a read-it-later application.
The hosted service shut down in November 2024. The integration works with self-hosted instances.

- **Omnivore API key**: create an API key in the Omnivore settings.
- **Omnivore API Endpoint**: the GraphQL endpoint of your instance, ending with `/api/graphql`.

<h3 id="pinboard">Pinboard <a class="anchor" href="#pinboard" title="Permalink">¶</a></h3>

[Pinboard](https://pinboard.in/) is a bookmarking service.

- **Pinboard API Token**: your API token, not your password. It is shown in Pinboard under **Settings > Password**, in the format `username:XXXXXXXX`.
- **Pinboard Tags**: tags added to each bookmark.
- **Mark bookmark as unread**: marks the bookmark as unread in Pinboard.

<h3 id="raindrop">Raindrop <a class="anchor" href="#raindrop" title="Permalink">¶</a></h3>

[Raindrop](https://raindrop.io/) is a bookmark manager.

- **(Test) Token**: in Raindrop, go to **Settings > Integrations**, create an application, and create a test token for it.
- **Collection ID**: the ID of the collection that receives the bookmarks. It is the number at the end of the collection address in the Raindrop web app.
- **Tags**: a comma-separated list of tags.

<h3 id="readeck">Readeck <a class="anchor" href="#readeck" title="Permalink">¶</a></h3>

[Readeck](https://readeck.org/en/) is a self-hosted read-it-later application.

- **Readeck URL**: the root URL of your Readeck instance.
- **Readeck API key**: create an API token in your Readeck profile.
- **Readeck Labels**: labels added to each bookmark.
- **Send only URL**: Readeck fetches the page itself instead of receiving the content of the entry.
- **Automatically push new entries to Readeck**: sends every new entry of every feed to Readeck, without waiting for you to save it.

<h3 id="readwise">Readwise Reader <a class="anchor" href="#readwise" title="Permalink">¶</a></h3>

[Readwise Reader](https://readwise.io/read) is a read-it-later service.

- **Readwise Reader Access Token**: copy it from <https://readwise.io/access_token>.

<h3 id="shaarli">Shaarli <a class="anchor" href="#shaarli" title="Permalink">¶</a></h3>

[Shaarli](https://github.com/shaarli/Shaarli) is a self-hosted bookmarking service.

- **Shaarli URL**: the root URL of your Shaarli instance.
- **Shaarli API Secret**: in Shaarli, open **Tools > Configure your Shaarli**, enable the REST API, and copy the API secret.

<h3 id="shiori">Shiori <a class="anchor" href="#shiori" title="Permalink">¶</a></h3>

[Shiori](https://github.com/go-shiori/shiori) is a self-hosted bookmark manager.

- **Shiori API Endpoint**: the root URL of your Shiori instance.
- **Shiori Username** and **Shiori Password**: the credentials of your Shiori account.

<h3 id="wallabag">Wallabag <a class="anchor" href="#wallabag" title="Permalink">¶</a></h3>

[Wallabag](https://wallabag.org/) is a read-it-later application that can also be self-hosted.

- **Wallabag Base URL**: the root URL of your instance. For the hosted version, use `https://app.wallabag.it/`.
- **Wallabag Client ID** and **Wallabag Client Secret**: in Wallabag, go to **API clients management** and choose **Create a new client**.
- **Wallabag Username** and **Wallabag Password**: the credentials of your Wallabag account.
- **Wallabag Tags**: tags added to each entry.
- **Send only URL**: Wallabag fetches the page itself instead of receiving the content of the entry.

<h2 id="notifications">Notifications <a class="anchor" href="#notifications" title="Permalink">¶</a></h2>

Service                                 | What it is                                    | What you need
----------------------------------------|-----------------------------------------------|------------------------------------
[Apprise](#apprise)                     | Notification gateway for many services        | Apprise API URL, service URLs
[Discord](#discord)                     | Chat application                              | Webhook URL
[Gotify](#gotify)                       | Self-hosted push notification server          | Server URL, application token
[Matrix]({{< relref "matrix.md" >}})    | Decentralized chat network                    | See the [Matrix guide]({{< relref "matrix.md" >}})
[Ntfy]({{< relref "ntfy.md" >}})        | Push notification service                     | See the [Ntfy guide]({{< relref "ntfy.md" >}})
[Pushover](#pushover)                   | Push notification service                     | Application token, user key
[Slack](#slack)                         | Team chat application                         | Webhook URL
[Telegram]({{< relref "telegram.md" >}})| Messaging application                         | See the [Telegram guide]({{< relref "telegram.md" >}})

Ntfy and Pushover send notifications only for the feeds where you enable them, in the settings of each feed.
The other services receive the new entries of all your feeds.

<h3 id="apprise">Apprise <a class="anchor" href="#apprise" title="Permalink">¶</a></h3>

[Apprise](https://github.com/caronc/apprise) sends notifications to many services through one interface.
Miniflux sends them through an [Apprise API](https://github.com/caronc/apprise-api) server.

- **Apprise API URL**: the root URL of your Apprise API server, for example `http://apprise:8080`.
- **Apprise service URLs**: a comma-separated list of Apprise URLs, for example `tgram://<token>/<chat_id>/`. See the [Apprise wiki](https://github.com/caronc/apprise/wiki) for the format of each service.

To send the entries of one feed to other services, set its own service URLs in the settings of that feed.

<h3 id="discord">Discord <a class="anchor" href="#discord" title="Permalink">¶</a></h3>

[Discord](https://discord.com/) is a chat application.

- **Discord Webhook link**: in Discord, open the settings of the channel, go to **Integrations > Webhooks**, create a webhook, and copy its URL.

<h3 id="gotify">Gotify <a class="anchor" href="#gotify" title="Permalink">¶</a></h3>

[Gotify](https://gotify.net/) is a self-hosted server for sending and receiving push notifications.

- **Gotify server URL**: the root URL of your Gotify server.
- **Gotify token**: in Gotify, go to **Apps > Create Application** and copy the token of the application.
- **Gotify priority**: a number from 0 to 10.

<h3 id="pushover">Pushover <a class="anchor" href="#pushover" title="Permalink">¶</a></h3>

[Pushover](https://pushover.net/) is a push notification service.

- **Pushover application API token**: register an application at <https://pushover.net/apps/build> and copy its API token.
- **Pushover user key**: shown on your Pushover dashboard.
- **Pushover device**: optional. Send notifications only to this device.
- **Pushover URL prefix**: optional. The address of a server compatible with the Pushover API. The default is `https://api.pushover.net`.

Then, in the settings of each feed, enable Pushover and choose the priority of its notifications.

<h3 id="slack">Slack <a class="anchor" href="#slack" title="Permalink">¶</a></h3>

[Slack](https://slack.com/) is a team chat application.

- **Slack Webhook link**: an incoming webhook URL for your workspace. See the [Slack documentation](https://api.slack.com/messaging/webhooks).

<h2 id="feed-discovery">Feed Discovery <a class="anchor" href="#feed-discovery" title="Permalink">¶</a></h2>

[RSS-Bridge]({{< relref "rss_bridge.md" >}}) generates feeds for websites that don't publish one.
When Miniflux can't find a feed at the address you add, it asks your RSS-Bridge instance.

<h2 id="webhooks">Webhooks <a class="anchor" href="#webhooks" title="Permalink">¶</a></h2>

Miniflux can send events to your own URL when new entries are found and when you save an entry.
See [Webhooks](https://github.com/miniflux/v2/blob/main/docs/webhooks.md).

<h2 id="removed">Removed Integrations <a class="anchor" href="#removed" title="Permalink">¶</a></h2>

- **Pocket**: removed in Miniflux 2.2.10, after the service shut down on [July 8, 2025](https://support.mozilla.org/en-US/kb/future-of-pocket).
