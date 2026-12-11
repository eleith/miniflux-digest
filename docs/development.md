# Development

To work on the UI without real feeds or credentials, save this as `config.yaml` in a fresh checkout:

```yaml
miniflux:
  host: https://reader.example.org
  api_token: fixture-only
digests:
  - title: Preview
    schedule: "@yearly"
```

From the repository root:

```sh
mkdir -p web/archive
docker compose -f docker-compose.dev.yml up --build
```

Make `web/archive` writable by the container user (`1000:1000`). Open [the preview](http://localhost:3001/preview/). Air rebuilds when you edit the templates, styles, or [fixture](../internal/webserver/preview/fixture.yaml). Recreate the container after changing `config.yaml`, including `ui.theme`.

The preview doesn't contact Miniflux. Scheduled jobs still run; leave `run_on_startup` off if you only want to work on the preview. See [Testing](testing.md) before opening a PR.
