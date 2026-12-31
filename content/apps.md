---
title: Third-Party Applications
description: Apps, web frontends, browser extensions, and tools that work with Miniflux
url: apps.html
aliases:
- /docs/apps.html
---

<div class="warning">
The applications below are developed independently.
They are not maintained, reviewed, or endorsed by the Miniflux project.
For help, contact their developers, not the Miniflux issue tracker.
</div>

<h2 id="connecting">Connecting an App <a class="anchor" href="#connecting" title="Permalink">¶</a></h2>

Most apps ask for the address of your Miniflux instance and one of these credentials:

- **Miniflux API**: create an API key in **Settings > API Keys**. See the [API reference]({{< relref "/docs/api.md" >}}).
- **Google Reader API**: in **Settings > Integrations**, activate the Google Reader API and choose a username and password. See [Google Reader API]({{< relref "/docs/google_reader.md" >}}).
- **Fever API**: in **Settings > Integrations**, activate the Fever API and choose a username and password. See [Fever API]({{< relref "/docs/fever.md" >}}).

Enter the address of your instance only, for example `https://reader.miniflux.app`, without `/v1/`, `/fever/`, or `/reader/api/0`, unless the app asks for the full endpoint.
For the remaining steps, see the website of the app.

<h2 id="apps">Mobile and Desktop Apps <a class="anchor" href="#apps" title="Permalink">¶</a></h2>

App                                                                                    | Platforms                                | Connects with                        | License
---------------------------------------------------------------------------------------|------------------------------------------|--------------------------------------|---------------------------------------------
[Blaze Feeds](https://blazefeeds.nikpatil.com/miniflux-app)                            | iOS, Android                             | Google Reader API                    | Freemium, proprietary
[Capy Reader](https://capyreader.com/)                                                 | Android                                  | Miniflux API                         | Open source
[Feedler](https://feedlerapp.com/)                                                     | iOS, macOS                               | Google Reader API                    | Freemium, proprietary (Miniflux sync is paid)
[FeedMe](https://play.google.com/store/apps/details?id=com.seazon.feedme)              | Android                                  | Fever API                            | Free, proprietary
[Fleuron](https://github.com/octalwise/fleuron)                                         | Android                                  | Miniflux API                         | Open source
[Fluent Reader](https://hyliu.me/fluent-reader/)                                       | Windows, macOS, Linux, iOS, Android      | Fever API or Google Reader API       | Open source, except the iOS and Android apps
[Flux Feed](https://apps.apple.com/app/flux-feed-for-miniflux/id6752505148)            | iOS                                      |                                      | Paid, proprietary
[FluxNews](https://github.com/KevinCFechtel/FluxNews)                                   | iOS, Android                             | Miniflux API                         | Open source
[FocusReader](https://play.google.com/store/apps/details?id=allen.town.focus.reader)   | Android                                  | Fever API                            | Freemium, proprietary
[Folio News](https://jumpstartmedia.nl/apps/folio-news/)                               | iOS, macOS                               | Google Reader API                    | Freemium, proprietary (Miniflux sync is paid)
[Kozue](https://kozue.app/en/)                                                         | Windows                                  | Miniflux API                         | Free, proprietary
[Lire](https://lireapp.com/)                                                           | iOS, macOS                               | Fever API and Miniflux API (both)    | Paid, proprietary
[Microflux](https://github.com/ConstantinCezarBegu/Microflux)                          | Android                                  | Miniflux API                         | Open source
[Miniflutt](https://github.com/DocMarty84/miniflutt)                                   | Android                                  | Miniflux API                         | Open source
[NetNewsWire](https://netnewswire.com/)                                                | iOS, macOS                               | Miniflux API or Google Reader API    | Open source
[Newsairy](https://qebapps.statichost.page/newsairy/)                                  | iOS, macOS                               |                                      | Freemium, proprietary (Miniflux sync is paid)
[Newsboat](https://newsboat.org/)                                                      | Terminal (Linux, macOS, BSD)             | Miniflux API                         | Open source
[NewsFlash](https://gitlab.com/news-flash/news_flash_gtk)                              | Linux                                    | Miniflux API                         | Open source
[Panda Reader](https://yuhangch.github.io/panda-reader/)                               | Windows, macOS, Linux                    | Miniflux API                         | Open source
[PoweReader](https://powereader.app/)                                                  | iOS, macOS                               | Miniflux API                         | Freemium, proprietary
[Read You](https://github.com/Ashinch/ReadYou)                                          | Android                                  | Google Reader API                    | Open source
[ReadKit](https://readkit.app/)                                                        | iOS, macOS                               |                                      | Freemium, proprietary
[Reeder Classic](http://reederapp.com/classic)                                         | iOS, macOS                               | Fever API or Google Reader API       | Paid, proprietary
[Reedux](https://reedux.app/)                                                          | Android, web                             |                                      | Free, proprietary
[Rex](https://github.com/reo-sam/rex-rss)                                              | Android, Windows, Linux                  | Miniflux API                         | Open source
[RSS Guard](https://github.com/martinrotter/rssguard)                                  | Windows, macOS, Linux, BSD, OS/2         | Google Reader API                    | Open source
[Skim](https://skim.pnut.pl/)                                                          | Android                                  | Miniflux API                         | Paid, proprietary
[SmartRSS](https://vinsonguo.github.io/introducing-smartrss)                           | iOS, Android, Windows, macOS, Linux      |                                      | Freemium, proprietary
[Unread](https://www.goldenhillsoftware.com/unread/)                                   | iOS, macOS                               | Fever API                            | Freemium, proprietary
[Uterik](https://uterik.com/)                                                          | iOS                                      | Miniflux API                         | Free, proprietary

<h2 id="web">Web Frontends <a class="anchor" href="#web" title="Permalink">¶</a></h2>

- [Fluxjs](https://github.com/PascalNoisette/fluxjs): responsive frontend to read your feeds on mobile or desktop.
- [Nextflux](https://github.com/electh/nextflux): web client built with React, with multiple accounts, background sync, and PWA support.
- [ReactFlux](https://github.com/electh/ReactFlux): modern interface with themes, article search, keyboard shortcuts, and feed management.
- [Reedux](https://reedux.app/): minimalist frontend built around gestures and multi-column layouts, also available as an Android app.
- [Reminiflux](https://github.com/reminiflux/reminiflux): three-pane layout similar to Google Reader and Tiny Tiny RSS.

<h2 id="extensions">Browser Extensions <a class="anchor" href="#extensions" title="Permalink">¶</a></h2>

- [Miniflux Companion](https://chromewebstore.google.com/detail/miniflux-companion/hiiapblnjbipppmmhgmembfdbkbhjogh): Chrome extension that shows Miniflux in a three-pane layout.
- [Tinyflux](https://github.com/jlsalvador/tinyflux): Chrome and Firefox extension with an unread counter, notifications, and article reading without leaving the current tab.

<h2 id="tools">Tools <a class="anchor" href="#tools" title="Permalink">¶</a></h2>

- [Miniflux-ai](https://github.com/Qetesh/miniflux-ai): adds summaries and translations generated by large language models such as Ollama, ChatGPT, or Gemini.
- [Miniflux-digest](https://github.com/eleith/miniflux-digest): builds scheduled digests of unread entries, available on the web or by email.

<h2 id="listing">Adding an App <a class="anchor" href="#listing" title="Permalink">¶</a></h2>

To be listed, open a pull request on the [website repository](https://github.com/miniflux/website) that adds one row or one line, in alphabetical order:

- Fill in the platforms, the API used to connect to Miniflux, and the license, or describe the project in one neutral sentence: no prices, rankings, or marketing claims.
- Do not add images or screenshots.
- Link to the page of your app.
- Entries whose links break or whose app is no longer maintained are removed.
