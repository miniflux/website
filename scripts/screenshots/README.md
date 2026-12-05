# Screenshots

Generates the Miniflux screenshots used on the website, in light and dark mode:

```sh
cd scripts/screenshots
go run .
```

Requirements: Go, Docker with Compose, and Chrome or Chromium (set `CHROME_PATH`
if it is not found automatically).

The program:

1. Renders the made-up feeds in `sites/*/feed.xml.tmpl`, with dates relative to now,
   and generates a silent audio file for the podcast episode.
2. Starts Postgres, Miniflux (`miniflux/miniflux:latest`) and an nginx server for
   the made-up websites with `docker compose`.
3. Subscribes to the feeds through the API.
4. Captures each screen with the browser emulating `prefers-color-scheme: light`
   and `dark`, at twice the CSS size.
5. Writes `static/images/<name>.png` and `<name>-dark.png`, then stops everything.

Options:

- `-only overview,comics`: take only some screenshots.
- `-keep`: leave Miniflux running at http://localhost:18080 (`admin` / `screenshots`)
  to look around. Stop it with `docker compose down --volumes`.
- `-port 18080`: use another local port.
- `MINIFLUX_IMAGE=miniflux/miniflux:2.3.6 go run .`: use another Miniflux image.

Use the `screenshot` shortcode to display them, it picks the dark variant
automatically when the visitor prefers a dark color scheme:

```
{{< screenshot src="/images/overview.png" alt="Unread entries" >}}
```
