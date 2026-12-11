# Miniflux Digest

Miniflux digests, an antidote to my doom scrolling.

![Digest overview showing topic cards with story previews and entry counts](docs/images/overview.png)

Get unread [Miniflux](https://miniflux.app/) entries on your schedule, on the web or in your inbox. You can filter feeds and group related stories. The feeds can wait.

## Get started

You'll need Docker Compose and a Miniflux API token (**Settings → API Keys**).

In a new directory, save this as `compose.yaml`:

```yaml
services:
  miniflux-digest:
    image: ghcr.io/eleith/miniflux-digest:1
    restart: unless-stopped
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./archive:/app/web/archive
    ports:
      - "127.0.0.1:3000:8080"
```

Save this beside it as `config.yaml`. Replace the URL and token.

```yaml
miniflux:
  host: https://reader.example.org
  api_token: YOUR_MINIFLUX_API_TOKEN
digests:
  - title: Daily
    schedule: "@daily"
    run_on_startup: true
```

```sh
mkdir -p archive
docker compose up -d
```

The first run happens at startup. If there are unread entries, look for a dated folder in `archive/daily/` and open `http://localhost:3000/archive/daily/YYYY-MM-DD/` with that date.

Let the feeds come to you. Not the other way around.

## Documentation

- [Configuration](docs/config.md)
- [Screenshots](docs/screenshots.md)
- [Themes](docs/themes.md)
- [Development](docs/development.md)
- [Testing](docs/testing.md)
- [Philosophy](docs/philosophy.md)

[Apache 2.0](LICENSE.md) · [Mastodon](https://toot.eleith.com/@eleith) · [Bluesky](https://bsky.app/profile/eleith.com)
## Acknowledgements

* 🙏 The [Miniflux project](https://github.com/miniflux/v2) for showing us the
light after google reader's demise.
