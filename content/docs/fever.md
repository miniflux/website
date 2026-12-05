---
title: Fever API
url: /docs/fever.html
---

Miniflux implements the Fever API (originally located at `https://feedafever.com/api`) in addition to its own [REST API](api.html). The
Fever API allows you to use existing mobile applications to read your
feeds instead of the web user interface.

To activate the Fever API, go to the integration section and choose a username and password.

![Fever API](/images/fever.png)

## Compatible Apps

The [third-party applications]({{< relref "/apps.md" >}}) page shows which apps connect with the Fever API.

## Notes

- Saving an entry will add a new bookmark and save the article.
- Only the JSON format is supported.
- Refreshing feeds is not possible with Reeder because no user information is sent.
- Links, sparks, and kindlings are not supported.
