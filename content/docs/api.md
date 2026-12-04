---
title: API Reference
url: /docs/api.html
---

Miniflux has a REST API to manage feeds, categories, entries and users.

Table of Contents:

- [Authentication](#authentication)
- [Clients](#clients)
    - [Golang Client](#go-client)
    - [Python Client](#python-client)
- [API Endpoints](#endpoints)

<h2 id="authentication">Authentication <a class="anchor" href="#authentication" title="Permalink">¶</a></h2>

The API supports two authentication mechanisms:

- Per-application API keys, sent in the `X-Auth-Token` HTTP header. This is the preferred method.
- HTTP Basic authentication with the account username and password.

To generate a new API key, go to **Settings > API Keys > Create a new API key**.

### API Token Authentication Example

```bash
curl -H "X-Auth-Token: your-token" https://miniflux.example.org/v1/me
```

### HTTP Basic Authentication Example

```bash
curl -u your-miniflux-username https://miniflux.example.org/v1/me
```

<h2 id="clients">Clients <a class="anchor" href="#clients" title="Permalink">¶</a></h2>

There are two official API clients, one written in Go and another one
written in Python.

<h3 id="go-client">Golang Client <a class="anchor" href="#go-client" title="Permalink">¶</a></h3>

- Repository: <https://github.com/miniflux/v2/tree/main/client>
- Reference: <https://pkg.go.dev/miniflux.app/v2/client>

Installation:

```bash
go get -u miniflux.app/v2/client
```

Usage Example:

```go
package main

import (
    "fmt"

    miniflux "miniflux.app/v2/client"
)

func main() {
    // Authentication using username/password.
    client := miniflux.NewClient("https://miniflux.example.org", "admin", "secret")

    // Authentication using API token.
    client := miniflux.NewClient("https://miniflux.example.org", "My secret token")

    // Fetch all feeds.
    feeds, err := client.Feeds()
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(feeds)
}
```

<h3 id="python-client">Python Client <a class="anchor" href="#python-client" title="Permalink">¶</a></h3>

- Repository: <https://github.com/miniflux/python-client>
- PyPi: <https://pypi.org/project/miniflux/>

Installation:

```bash
pip install miniflux
```

Usage example:

```python
import miniflux

# Authentication using username/password
client = miniflux.Client("https://miniflux.example.org", "my_username", "my_secret_password")

# Authentication using an API token
client = miniflux.Client("https://miniflux.example.org", api_key="My Secret Token")

# Get all feeds
feeds = client.get_feeds()

# Refresh a feed
client.refresh_feed(123)

# Discover subscriptions from a website
subscriptions = client.discover("https://example.org")

# Create a new feed, with a personalized user agent and with the crawler enabled
feed_id = client.create_feed("http://example.org/feed.xml", 42, crawler=True, user_agent="GoogleBot")

# Fetch 10 starred entries
entries = client.get_entries(starred=True, limit=10)

# Fetch last 5 feed entries
feed_entries = client.get_feed_entries(123, direction='desc', order='published_at', limit=5)

# Update a feed category
client.update_feed(123, category_id=456)
```

<h2 id="endpoints">API Endpoints <a class="anchor" href="#endpoints" title="Permalink">¶</a></h2>

The endpoint reference is maintained with the source code, so it is updated in the same change as the API itself:

- [REST API reference](https://github.com/miniflux/v2/blob/main/internal/api/README.md)

It documents every endpoint with its parameters, responses and errors, as well as status codes, error responses, and the filters shared by the entry endpoints.

The reference on the `main` branch describes the development version. To read the reference that matches your installation, open the same file from your release tag on GitHub. Releases up to 2.3.6 do not include it.

The Fever and Google Reader compatible APIs are documented in the same way:

- [Fever API reference](https://github.com/miniflux/v2/blob/main/internal/fever/README.md)
- [Google Reader API reference](https://github.com/miniflux/v2/blob/main/internal/googlereader/README.md)
