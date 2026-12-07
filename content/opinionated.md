---
title: Why Opinionated?
description: What makes Miniflux different, and why some features are deliberately left out.
url: opinionated.html
aliases:
- /faq.html
---

Miniflux is minimalist software. **The purpose of this application is to read feeds**. _Nothing else_.

<h2 id="simplicity">Focus on Simplicity <a class="anchor" href="#simplicity" title="Permalink">¶</a></h2>

- Having a gazillion features makes the software hard to maintain, troubleshoot, and increases the number of bugs.
- This software doesn't try to satisfy everyone's needs.
- Miniflux works with other tools instead of replacing them: articles you want to keep go to a read-later service or a bookmark manager, notifications go to services like ntfy or Apprise, and other clients connect through the APIs. See the [integrations guide]({{< relref "/docs/integrations.md" >}}) and the [third-party applications]({{< relref "/apps.md" >}}).

<h2 id="ui">Why is the user interface ugly? <a class="anchor" href="#ui" title="Permalink">¶</a></h2>

- The Miniflux layout is optimized for quickly scanning entries.
- The design of Miniflux is inspired by [Hacker News](https://news.ycombinator.com/), [Lobsters](https://lobste.rs/), and [Pinboard](https://pinboard.in/).

<h2 id="feature-request">Why are you not developing my feature request? <a class="anchor" href="#feature-request" title="Permalink">¶</a></h2>

- Developing software takes a lot of time. Don't expect anyone to work for free.
- As mentioned above, the number of features is intentionally limited. Nobody likes bloatware.
- Improving existing features is more important than adding new ones.
- If you need a feature, consider contributing to the project, following the [pull request guidelines](https://github.com/miniflux/v2/blob/main/CONTRIBUTING.md#pull-requests).

<h2 id="plugins">Why is there no plugin system? <a class="anchor" href="#plugins" title="Permalink">¶</a></h2>

- Because this software has a minimalist approach.
- Because implementing a plugin system increases the complexity of the software.
- Because people do not maintain their plugins after a while.

To customize Miniflux, use custom CSS and JavaScript in the settings, scraper and rewrite rules, [integrations]({{< relref "/docs/integrations.md" >}}), webhooks, or the [REST API]({{< relref "/docs/api.md" >}}).

<h2 id="golang">Why choose Golang as the programming language? <a class="anchor" href="#golang" title="Permalink">¶</a></h2>

[Go](https://go.dev/) is probably the best choice for self-hosted software:

- Go is a simple programming language.
- Running code concurrently is built into the language.
- It's faster than scripting languages like PHP or Python.
- The application is a single statically compiled binary: drop the executable on your server and run it.
- No dependency hell: you don't have to worry about which version of PHP or Python is installed on your machine.
- Packaging the software using RPM/Debian/Docker is straightforward.

<h2 id="postgresql">Why PostgreSQL? <a class="anchor" href="#postgresql" title="Permalink">¶</a></h2>

Miniflux is compatible only with [PostgreSQL](https://www.postgresql.org/).

- Miniflux 2 was designed as a [Twelve-Factor App](https://12factor.net/) to run in ephemeral containers: nothing is stored on the local file system. [SQLite](https://www.sqlite.org/) is excellent, but it keeps data in a local file, which doesn't fit this design.
- Miniflux uses `jsonb/inet` data types, window functions, full-text search, and handles user timezones with PostgreSQL.
- Miniflux does not use ORMs because they abstract away powerful features provided by the database.
- Supporting multiple databases increases the complexity of the software.
- We do not have the resources to test the software with all major versions of MySQL, MariaDB, SQLite, and others.
- PostgreSQL is powerful, rock solid, and a great independent open-source software.

<h2 id="js-framework">Why no JavaScript framework? <a class="anchor" href="#js-framework" title="Permalink">¶</a></h2>

Miniflux uses JavaScript only where it's necessary.

- Server-side template rendering is very simple and fast enough for this kind of application.
- Using JavaScript frameworks increases complexity.
- The JavaScript ecosystem is constantly changing; sticking to the standard is more sustainable.
- Having too many dependencies is challenging to maintain in the long term and can introduce security vulnerabilities.

<h2 id="es6">Why only modern browsers? <a class="anchor" href="#es6" title="Permalink">¶</a></h2>

Miniflux uses modern vanilla JavaScript and web APIs, such as the Fetch API, without a transpiler.

- Current web browsers update automatically and support modern JavaScript.
- Using a JavaScript transpiler introduces another set of unnecessary dependencies.

<h2 id="mobile-app">Why is there no mobile application? <a class="anchor" href="#mobile-app" title="Permalink">¶</a></h2>

Using the web UI on your smartphone is not so bad:

- Miniflux is a [progressive web app](https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps).
- The layout adapts to the screen size (responsive design).
- You can add the application to the home screen like any native application.
- You can swipe entries horizontally to change their status.
- The web browser is a pretty good sandbox; the application cannot access the data stored on your phone.
- It's cross-platform: works on iOS and Android.

The development of mobile clients is left to the open-source community:

- Developing a native mobile application for each platform (iOS and Android) and different devices (smartphones and tablets) takes a lot of work.
- The main developer of Miniflux is not a mobile application developer.
- You have to pay a fee to publish your app on the store, even if your app doesn't make any money.

Many [third-party applications]({{< relref "/apps.md" >}}) already connect to Miniflux through the [Fever]({{< relref "/docs/fever.md" >}}), [Google Reader]({{< relref "/docs/google_reader.md" >}}), or [REST]({{< relref "/docs/api.md" >}}) API.
