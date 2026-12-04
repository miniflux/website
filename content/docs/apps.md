---
title: Third-Party Applications
url: /docs/apps.html
---

Table of Contents

- [Capy Reader](https://capyreader.com/) (Android / FOSS)
- [Feedler](#feedler) (iOS/macOS / Freemium / Proprietary)
- [FeedMe](https://play.google.com/store/apps/details?id=com.seazon.feedme&hl=en) (Android / Free / Proprietary)
- [Fleuron](#fleuron) (Android / FOSS)
- [Fluent Reader](https://hyliu.me/fluent-reader/) (All platforms / FOSS except iPhone and Android non-free versions)
- [Fluxjs](#fluxjs) (Web frontend)
- [FluxNews](#fluxnews) (iOS / Android / FOSS)
- [FocusReader](https://play.google.com/store/apps/details?id=allen.town.focus.reader) (Android / Freemium / Proprietary)
- [Kozue](#kozue) (Windows / Free / Proprietary)
- [Lire](#lire) (iOS/macOS / Paid / Proprietary)
- [Microflux](#microflux) (Android)
- [Miniflutt](#miniflutt) (Android)
- [Miniflux-ai](#miniflux-ai) (Adds AI summaries, translations, and AI news based on RSS content)
- [Miniflux Companion](#miniflux-companion) (Chrome/Chromium extension / FOSS)
- [Miniflux-digest](#miniflux-digest) (docker / web / smtp / FOSS)
- [NetNewsWire](https://netnewswire.com/) (iOS/macOS / FOSS)
- [Newsairy](https://qebapps.statichost.page/newsairy/newsairy/)  (iOS/macOS / Freemium / Proprietary)
- [Newsboat](https://github.com/newsboat/newsboat) (Text console / FOSS)
- [NewsFlash](https://gitlab.com/news-flash/news_flash_gtk) (Linux / FOSS)
- [Panda Reader](#panda-reader) (Windows / macOS / Linux / FOSS)
- [PoweReader](#powereader) (iOS/macOS / Freemium / Proprietary)
- [ReactFlux](#ReactFlux) (Web frontend)
- [Read You](#readyou) (Android / FOSS)
- [ReadKit](https://readkit.app/) (iOS/macOS / Freemium / Proprietary)
- [Reeder Classic](http://reederapp.com/classic) (iOS/macOS / Paid / Proprietary)
- [Reedux](#reedux) (Android / Web frontend / Free / Proprietary)
- [Reminiflux](#reminiflux) (Web frontend)
- [RSS Guard](https://github.com/martinrotter/rssguard) (Windows, Linux, BSD, OS/2, or macOS / FOSS)
- [Skim](https://skim.pnut.pl/) (Android / Paid / Proprietary)
- [Telegram](https://telegram.org/)
- [Tinyflux](#tinyflux) (Chrome/Firefox extension / FOSS)
- [Unread](https://www.goldenhillsoftware.com/unread/) (iOS/macOS / Freemium / Proprietary)
- [SmartRSS](https://vinsonguo.github.io/introducing-smartrss) (iOS/Android / Freemium / Proprietary)
- [Flux Feed](https://apps.apple.com/app/flux-feed-for-miniflux/id6752505148) (iOS / Paid / Proprietary)

<h2 id="feedler">Feedler <a class="anchor" href="#feedler" title="Permalink">¶</a></h2>

Feedler is an RSS reader for iPhone, iPad and Mac. It connects to Miniflux through the Google Reader API and syncs categories, read and unread states and starred articles in both directions. It also reads the full article from feeds that only give a summary, groups the news your feeds share into Trending Stories, and summarizes articles on device with Apple Intelligence. A Miniflux account requires Feedler Unlimited, an optional subscription.

![Feedler](/images/feedler.jpg)

### Configuration

1. In Miniflux: go to **Settings > Integrations**, activate the Google Reader integration and define a username and password.

![Google Reader API](/images/google-reader-api.png)

2. In Feedler: on the Accounts page, tap **+**, then **Miniflux**. Enter the address of your Miniflux server (for example `https://reader.miniflux.app`), then the username and the password defined in step 1 (in the **Username** and **API password** fields), and tap **Sign In**.

![Feedler Settings](/images/feedler_settings.png)

- Use the server address only, without `/reader/api/0` or any other path.
- Miniflux keeps every feed in a category: a feed added from Feedler without one is filed under **Feeds**.

Links: [Official website](https://feedlerapp.com/), [App Store](https://apps.apple.com/app/id6777101828)

<h2 id="fleuron">Fleuron <a class="anchor" href="#fleuron" title="Permalink">¶</a></h2>

Fleuron is an Android app built specifically for Miniflux, designed around Material You.

<img title="Screenshot" src="https://octalwise.com/fleuron/assets/feeds.png" width="250">
<img title="Screenshot" src="https://octalwise.com/fleuron/assets/entry.png" width="250">

Links: [Google Play](https://play.google.com/store/apps/details?id=com.octalwise.fleuron), [GitHub](https://github.com/octalwise/fleuron)

<h2 id="fluxjs">Fluxjs <a class="anchor" href="#fluxjs" title="Permalink">¶</a></h2>

Fluxjs is a responsive design frontend. You can browse your RSS feeds from your mobile or desktop.

Links: [GitHub](https://github.com/PascalNoisette/fluxjs)

<h2 id="fluxnews">FluxNews <a class="anchor" href="#fluxnews" title="Permalink">¶</a></h2>

A privacy-first Newsreader and Podcast player for the Miniflux backend. 
It synchronizes seamlessly with the Miniflux API to bring your favorite articles and podcasts to all your devices - including your car.

Enjoy full offline support, intuitive gestures, a true OLED black mode, and a powerful new media engine for an uninterrupted listening experience.

Links: [GitHub](https://github.com/KevinCFechtel/FluxNews), [iOS App Store](https://apps.apple.com/us/app/flux-news/id6761262233), [Google Play](https://play.google.com/store/apps/details?id=de.circle_dev.flux_news), [F-Droid](https://f-droid.org/packages/de.circle_dev.flux_news/)

<h2 id="kozue">Kozue <a class="anchor" href="#kozue" title="Permalink">¶</a></h2>

Kozue is a feed reader for Windows. It connects to Miniflux through the Miniflux REST API with an API key and syncs categories, read and unread states and starred articles in both directions. It can ask Miniflux for the full text of an article, import and export OPML, and read offline. It has keyboard shortcuts, screen reader support and 13 languages, and no telemetry.

### Configuration

1. Create a new API key in Miniflux (**Settings > API Keys**).
2. In Kozue: on first start, choose **Miniflux** (or go to **Settings > Connection > Add account**). Enter the address of your Miniflux server (for example `https://reader.miniflux.app`) and the API key, then click **Connect**.

- Use the server address only, without `/v1/`.

Links: [Official website](https://kozue.app/en/), [Microsoft Store](https://apps.microsoft.com/detail/9N1N12TKRVL7), [GitHub](https://github.com/kozue-app/kozue)

<h2 id="lire">Lire <a class="anchor" href="#lire" title="Permalink">¶</a></h2>

Lire can sync with Miniflux. It uses both the Fever API and the Miniflux API.

![Screenshot](https://lireapp.com/iOS.png)

### Configuration

1. Enable the Fever integration in Miniflux and define a Fever username and password (Go to **Settings > Integrations**).

![Fever API](/images/lire_fever_settings.png)

2. Create a new Miniflux API Key in **Settings > API Keys**.

![Miniflux API Key](/images/lire_miniflux_api_key.png)

3. Enter the connection information created above in Lire settings (select Miniflux in the list of self-hosted sync services).

![Lire Settings](/images/lire_settings.png)

- Make sure to copy and paste the entire API Key (double-check for typos).
- Do not use `/v1/` or `/fever/` in the Miniflux URL. For example, the URL is `https://reader.miniflux.app` for the hosted version of Miniflux.

Links: [Official website](https://lireapp.com/), [iOS App Store](http://itunes.apple.com/app/lire/id1531976425?ls=1&mt=8), [Mac App Store](https://apps.apple.com/us/app/lire/id1482527526?ls=1&mt=12)

<h2 id="microflux">Microflux <a class="anchor" href="#microflux" title="Permalink">¶</a></h2>

This reader has features that cannot be provided to form a conventional web page.

Features:

- Offline persistence and sync
- Multiple accounts can be stored
- Material design and animations
- Dark and light modes
- Articles display an image preview
- Notifications

Links: [GitHub](https://github.com/ConstantinCezarBegu/Microflux)

<h2 id="miniflutt">Miniflutt <a class="anchor" href="#miniflutt" title="Permalink">¶</a></h2>

Features:

- Online reading
- Audio and video playback
- Article search
- Share article
- Open article in external browser
- Dark theme available on night mode
- Download most common files (documents, images and videos)
- Articles are grouped by categories / feeds.
- All articles from a category / feed can be marked as read.
- Fetch read and/or unread articles
- Set favorites
- Feed and category management

Links: [Google Play](https://play.google.com/store/apps/details?id=be.martinelli.miniflutt),
[GitHub](https://github.com/DocMarty84/miniflutt)

<h2 id="miniflux-ai">Miniflux-ai <a class="anchor" href="#miniflux-ai" title="Permalink">¶</a></h2>

This project integrates with Miniflux to fetch RSS feed content via API or webhook.
It then utilizes large language models (e.g., Ollama, ChatGPT, LLaMA, Gemini) to generate summaries, translations, and AI-driven news insights.

Links: [GitHub](https://github.com/Qetesh/miniflux-ai)

<h2 id="miniflux-companion">Miniflux Companion <a class="anchor" href="#miniflux-companion" title="Permalink">¶</a></h2>

Brings Miniflux to a familiar three-pane interface through a Chrome extension, while letting users choose between the enhanced reader and the standard Miniflux interface; no separate application required.

Links: [Chrome Web Store](https://chromewebstore.google.com/detail/miniflux-companion/hiiapblnjbipppmmhgmembfdbkbhjogh)

<h2 id="miniflux-digest">Miniflux-digest <a class="anchor" href="#miniflux-digest" title="Permalink">¶</a></h2>

This tool creates digests from your Miniflux RSS feed entries.

Unread entries are fetched on a user defined schedule (expressed with a cron-like
expression) and digests are made available on the web and/or as offline
attachments in your inbox.

Other configuration options are supported such as auto digest summaries, auto
entry grouping/categorization, mark as read after digest and more.

![Screenshot](/images/miniflux-digest-screenshot-2.png)
![Screenshot](/images/miniflux-digest-screenshot.png)

Links: [GitHub](https://github.com/eleith/miniflux-digest)

## Panda Reader

Panda Reader is an open-source desktop RSS reader for Windows, macOS, and Linux. It connects to Miniflux through the REST API and syncs feeds, articles, and reading state. Local subscriptions and offline article storage are also supported.

Links: [GitHub](https://github.com/yuhangch/panda-reader), [Website](https://yuhangch.github.io/panda-reader/)

<h2 id="powereader">PoweReader <a class="anchor" href="#powereader" title="Permalink">¶</a></h2>

PoweReader is an RSS reader for iPhone and Mac. It connects to Miniflux through the Miniflux REST API with an API key, and syncs categories, unread and starred status in both directions. Reading and syncing are free; AI summaries and translation require an optional subscription.

### Configuration

1. Create a new API key in Miniflux (**Settings > API Keys**).
2. In PoweReader, add a Miniflux account and enter the API endpoint (for example `https://miniflux.example.org/v1`) and the API key.

Links: [Official website](https://powereader.app/), [App Store](https://apps.apple.com/app/id6479644903), [Setup guide](https://powereader.app/services/miniflux)

<h2 id="ReactFlux">ReactFlux <a class="anchor" href="#ReactFlux" title="Permalink">¶</a></h2>

ReactFlux is a third-party web frontend for Miniflux, aimed at providing a more user-friendly reading experience.

Key features include:

- Modern interface design
- Responsive layout
- Support for dark mode and custom themes
- Article search with Google-like syntax
- Feed and group management
- Keyboard shortcuts
- Automatically mark articles as read when scrolling
- Batch update the host of filtered subscription URLs (useful for replacing RSSHub instances)
- Batch refresh recently errored subscriptions
- De-duplicate articles by hash, title, or URL when loading the list
- i18n supports (include: English / Español / 简体中文)
- Other features waiting for you to discover...

Links: [GitHub](https://github.com/electh/ReactFlux)

<h2 id="reedux">Reedux <a class="anchor" href="#reedux" title="Permalink">¶</a></h2>

Minimalistic web frontend and native Android app, inspired by Reeder and partly by Material Design. Focused on gesture navigation and multi column layout on both web and foldables. Both web and Android version are only around 150 kB.

Links: [Official website](https://reedux.app/), [Google Play](https://play.google.com/store/apps/details?id=app.reedux)

<h2 id="reminiflux">Reminiflux <a class="anchor" href="#reminiflux" title="Permalink">¶</a></h2>

Reminiflux is an alternative web frontend. It offers a look and feel which is more similar to
Google Reader and TT-RSS with a 3-paned display showing the list of feeds, items and an article.

Links: [GitHub](https://github.com/reminiflux/reminiflux)

<h2 id="tinyflux">Tinyflux <a class="anchor" href="#tinyflux" title="Permalink">¶</a></h2>

Tinyflux is a lightweight browser extension that brings a clean reading experience to Miniflux without leaving the current tab. It works with Chrome, Firefox, Edge, and other modern browsers, with an unread count badge, in-browser article reading, optional notifications and sidebar, dark and light themes, bookmarks, quick actions, and translations in English, Spanish, Chinese, French, and German.

Links: [GitHub](https://github.com/jlsalvador/tinyflux), [Chrome Web Store](https://chromewebstore.google.com/detail/tinyflux/ffhphofcfffnehjhcmmgnfolidhdfenl), [Firefox Add-ons](https://addons.mozilla.org/firefox/addon/tinyflux/)

<h2 id="readyou">Read You <a class="anchor" href="#readyou" title="Permalink">¶</a></h2>

Read You is a free and open-source Android RSS reader designed based on Material You.

![Read You](/images/read-you.png)

Features:
- Subscribe to RSS links
- Import or export OPML files
- Notification of new articles
- Article readability optimization
- Full content parse for original articles
- Multi-account
- Read aloud
- Android widget

### Configuration

1. In Miniflux: Go to **Settings > Integrations**. Activate the Google Reader integration and define a username and password.

![Google Reader API](/images/google-reader-api.png)

2. In Read You: click on the Settings gear icon ⚙️, go to **"Accounts" > "Add accounts" > "Google Reader"**.  Enter the connection information created in step 1.

<video controls src="/images/read-you-add-account.mp4" />

Links: [GitHub](https://github.com/Ashinch/ReadYou), [F-Droid](https://f-droid.org/packages/me.ash.reader/)

