# Configuration Reference

## Environment Variables

Config values support [Compose
interpolation](https://docs.docker.com/reference/compose-file/interpolation/),
for example `api_token: "${MINIFLUX_API_TOKEN:?}"`. Use `$$` for a literal
dollar sign.

## Schema

Use [config.schema.json](../config.schema.json) for editor
validation and completion.

## Miniflux (`miniflux`)

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `host` | String | - | Yes | The URL of your Miniflux instance (e.g., `https://reader.example.com/rss`). |
| `api_token` | String | - | Yes | Your Miniflux API Key. Create one in Miniflux under **Settings > API Keys**. |

## SMTP (`smtp`)

Leave `smtp` unset for web-only digests.

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `host` | String | - | If any digest sets `email.to` | SMTP hostname. |
| `port` | Int | `587` | No | SMTP port (1–65535); `0` uses the default. |
| `user` | String | - | No | SMTP username. |
| `password` | String | - | No | SMTP password. |
| `ssl` | Bool | `false` | No | `true` for implicit TLS (typically port 465); `false` requires STARTTLS. |

## AI (`ai`)

These settings apply to all digests that use `view: ai`.

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `api_key` | String | - | If any digest uses `view: ai` | Google Gemini API key. |
| `model` | String | `gemini-3.5-flash-lite` | No | Gemini model ID. |
| `thinking_level` | String | Model default | No | One of `minimal`, `low`, `medium`, `high`, or `xhigh`, if supported by the model. Not all models support any or all values. |

## Appearance (`ui`)

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `theme` | String | default | No | See [Themes](themes.md) for allowed values |

## Digests (`digests`)

Define at least one digest. First match wins; put any unfiltered digest last.

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `title` | String | - | Yes | Display title. Its URL slug must be unique (e.g., `My Digest` and `My-Digest` conflict). |
| `schedule` | String | - | Yes | Cron expression (`0 8 * * *`) or descriptor (`@daily`, `@weekly`, `@every 2h`). |
| `host` | String | - | For email | Base URL where recipients can reach the archives (e.g., `https://digest.example.com`). |
| `view` | String | `date` | No | Group by date, Miniflux `category`, or `ai` (topics with story groups). |
| `email` | Object | - | No | Sender, recipient, and attachment settings. |
| `filters` | Object | - | No | Rules for including entries. |
| `categories` | Array | - | No | Fixed topic list for `view: ai`. |
| `compress` | Bool | `true` | No | Minify the HTML. |
| `mark_as_read` | Bool | `false` | No | Mark included entries as read in Miniflux after archiving. |
| `run_on_startup` | Bool | `false` | No | Run once at startup, in addition to the schedule. |
| `send_if_empty` | Bool | `true` | No | If email is enabled, send a notice even when there are no entries. |

### Email (`digests[].email`)

Email has a plain-text body with a link to the online digest when it has entries.

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `to` | String | - | For email | Recipient address. |
| `from` | String | - | For email | Sender address. |
| `attach_files` | Bool | `true` | No | Attach each group's HTML file. |

### Filters (`digests[].filters`)

| Field | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `logic` | String | `OR` | No | Match any configured field with `OR`, or all configured fields with `AND`. |
| `feed_titles` | String[] | - | No | Exact matches for the RSS feed title. |
| `category_titles` | String[] | - | No | Exact matches for the Miniflux category title. |
| `site_urls` | String[] | - | No | Prefix matches for the site URL. (Legacy: `feed_urls`) |
| `entry_urls` | String[] | - | No | Prefix matches for the entry's URL. |
| `feed_title_patterns` | String[] | - | No | Regex matches for the feed title. |
| `category_title_patterns` | String[] | - | No | Regex matches for the category title. |
| `site_url_patterns` | String[] | - | No | Regex matches for the site URL. (Legacy: `feed_url_patterns`) |
| `entry_url_patterns` | String[] | - | No | Regex matches for the entry URL. |

Within a field, any matching value or pattern is enough. Exact and prefix
matches are case-sensitive; regex uses Go syntax.

### Categories (`digests[].categories`)

For `view: ai`, list the allowed topics with a required `title` and optional
`description`. Entries that do not fit go to `Uncategorized`. Omit the list to
let Gemini choose the topics.
