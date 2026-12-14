---
title: Features
description: What Miniflux supports, from feed formats and privacy protections to integrations, authentication, and deployment.
url: features.html
---

Every feature in Miniflux exists to help you read feeds.
To learn what is deliberately left out, and why, see [Why Opinionated?]({{< relref "/opinionated.md" >}}).

<h2 id="reader">Feed Reader <a class="anchor" href="#reader" title="Permalink">¶</a></h2>

- Supported feed formats: Atom 0.3/1.0, RSS 1.0/2.0, and JSON Feed 1.0/1.1.
- Finds feeds from a website address, including YouTube channels and playlists, and GitHub profiles and repositories.
- [OPML](https://en.wikipedia.org/wiki/OPML) file import/export and URL import.
- Supports multiple attachments (podcasts, videos, music, and image enclosures).
- Plays audio and video attachments with adjustable playback speed, and remembers where you stopped.
- Plays YouTube videos directly inside Miniflux.
- Organizes articles using categories and bookmarks.
- Shows the estimated reading time of each article.
- Marks articles as read manually, when you view them, or when audio and video playback is almost complete.
- Automatically deletes old entries after a [configurable number of days](https://github.com/miniflux/v2/blob/main/docs/configuration.md#cleanup_archive_read_days).
- Shares individual articles publicly, or through your device's share menu.
- Fetches website icons (favicons).
- Provides full-text search (powered by PostgreSQL).
- Supports multiple users, with administrator accounts to manage them.
- Available in 25 languages: Arabic, Chinese (Simplified and Traditional), Dutch, English (US), Finnish, French, Galician, German, Greek, Hindi, Indonesian, Italian, Japanese, Korean, Polish, Portuguese (Brazilian), Romanian, Russian, Spanish, Swedish, Taiwanese POJ, Turkish, Ukrainian, and Vietnamese.

<h2 id="privacy">Privacy <a class="anchor" href="#privacy" title="Permalink">¶</a></h2>

- Removes pixel trackers.
- Strips tracking parameters from URLs (e.g., `utm_source`, `utm_medium`, `utm_campaign`, `fbclid`, etc.).
- Retrieves original links when feeds are sourced from FeedBurner.
- Opens external links with attributes `rel="noopener noreferrer" referrerpolicy="no-referrer"` for improved security.
- Sends the HTTP header `Referrer-Policy: no-referrer` to prevent referrer leakage.
- Provides a media proxy to avoid tracking and resolve mixed content warnings when using HTTPS.
- Plays YouTube videos from the privacy-focused domain `youtube-nocookie.com`, or through an [Invidious](https://invidious.io/) instance.
- Blocks external JavaScript to prevent tracking and enhance security.

<h2 id="bot">Feed Fetching <a class="anchor" href="#bot" title="Permalink">¶</a></h2>

- Respects and sends the `ETag`, `Last-Modified`, `If-None-Match`, `If-Modified-Since`, `Cache-Control`, and `Expires` headers, with a default polling interval of 1 hour.
- Updates feeds in the background using an internal scheduler or a traditional cron job.
- Allows configuration of a custom user agent.
- Supports adding custom cookies to feed requests (e.g., `name0=value0; name1=value1`).
- Supports proxies, globally or per feed.
- Optionally disables HTTP/2 to avoid fingerprinting by bot protection services.
- Optionally permits self-signed or invalid certificates (disabled by default).

<h2 id="content-manipulation">Content Manipulation <a class="anchor" href="#content-manipulation" title="Permalink">¶</a></h2>

- Fetches the original article and extracts only the relevant content using a local Readability parser.
- Allows custom scraper rules based on <abbr title="Cascading Style Sheets">CSS</abbr> selectors.
- Supports custom rewriting rules for content manipulation.
- Blocks or keeps articles with filter rules that match the title, URL, content, author, tags, or date, for all feeds or for a single feed.
- Shows the duration of YouTube, Nebula, Odysee, and Bilibili videos as reading time (disabled by default).

<h2 id="ui">User Interface <a class="anchor" href="#ui" title="Permalink">¶</a></h2>

- Stylesheet optimized for readability.
- Minimalist and distraction-free user interface.
- Responsive design that adapts to desktop, tablet, and mobile devices.
- Installable on your home screen as a progressive web app, with no app store needed.
- Keyboard shortcuts for efficient navigation.
- Optional touch gestures for navigation on mobile devices.
- Custom stylesheets and JavaScript to personalize the user interface.
- Themes:
    - Light (Sans-Serif)
    - Light (Serif)
    - Dark (Sans-Serif)
    - Dark (Serif)
    - System (Sans-Serif) – Automatically switches between Dark and Light themes based on system preferences.
    - System (Serif)

<h2 id="integrations">Integrations <a class="anchor" href="#integrations" title="Permalink">¶</a></h2>

- 25+ integrations with third-party services: bookmark managers and read-it-later services such as [Wallabag](https://www.wallabag.org/), [Readeck](https://readeck.org/en/), [Karakeep](https://karakeep.app/), [Linkding](https://github.com/sissbruecker/linkding), [Instapaper](https://www.instapaper.com/), and [Archive.org](https://archive.org/), and notification services such as [ntfy](https://ntfy.sh/), [Apprise](https://github.com/caronc/apprise), [Matrix](https://matrix.org), and [Telegram](https://telegram.org). See the [integrations guide]({{< relref "/docs/integrations.md" >}}) for the full list.
- Bookmarklet for subscribing to websites directly from any web browser.
- Webhooks for real-time notifications or custom integrations.
- Works with [third-party applications]({{< relref "/apps.md" >}}) through the Fever or Google Reader API.
- REST API with client libraries available in [Go](https://github.com/miniflux/v2/tree/main/client) and [Python](https://github.com/miniflux/python-client).

<h2 id="auth">Authentication <a class="anchor" href="#auth" title="Permalink">¶</a></h2>

- Local username and password.
- Passkeys ([WebAuthn](https://en.wikipedia.org/wiki/WebAuthn)).
- Google (OAuth2).
- Generic OpenID Connect.
- Reverse-Proxy authentication.

<h2 id="tech">Deployment and Operations <a class="anchor" href="#tech" title="Permalink">¶</a></h2>

- Self-hosted.
- Single static binary written in [Go](https://go.dev/), whose only runtime dependency is [PostgreSQL](https://www.postgresql.org/).
- All static files bundled into the binary using the Go `embed` package.
- Official Debian/RPM packages and pre-built binaries.
- Docker image on Docker Hub, GitHub Registry, and Quay.io Registry, with ARM and RISC-V architecture support.
- Automatic HTTPS with Let's Encrypt, or your own <abbr title="Transport Layer Security">TLS</abbr> certificates.
- [HTTP/2](https://en.wikipedia.org/wiki/HTTP/2) support when TLS is enabled.
- Systemd `sd_notify` support for process monitoring.
- [Prometheus](https://prometheus.io/) metrics endpoint.
- Follows the [Twelve-Factor App](https://12factor.net/) methodology.
- Low memory usage and a negligible amount of CPU, even with several hundred feeds.

<h2 id="security">Security and Engineering <a class="anchor" href="#security" title="Permalink">¶</a></h2>

- Sanitizes external content before rendering it.
- Enforces a [Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP) and a [Trusted Types policy](https://developer.mozilla.org/en-US/docs/Web/API/Trusted_Types_API) that permit only application JavaScript and block inline scripts and styles.
- Uses modern vanilla JavaScript only when necessary, and supports only modern browsers.
- Uses native lazy loading for images and iframes.
- Does not use any ORM or complicated frameworks.
- Uses a limited number of third-party Go dependencies.
- Has a comprehensive test suite, with both unit tests and integration tests.
