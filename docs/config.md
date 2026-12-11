# Configuration Reference

Start with [config.yaml.example](../config.yaml.example), saved as `config.yaml`. Use [config.schema.json](../config.schema.json) for editor validation and completion.

## Environment Variables

Config values support [Compose interpolation](https://docs.docker.com/reference/compose-file/interpolation/), for example `api_token: "${MINIFLUX_API_TOKEN:?}"`. Use `$$` for a literal dollar sign.


## Miniflux (`miniflux`)

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `host` | String | - | **Required.** The URL of your Miniflux instance, including any deployment path (e.g., `https://reader.example.com/rss`). |
| `api_token` | String | - | **Required.** Your Miniflux API Key. Create one in Miniflux under **Settings > API Keys**. |

## SMTP (`smtp`)

Leave `smtp` unset for web-only digests.

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `host` | String | - | SMTP hostname. Required if any digest sets `email.to`. |
| `port` | Int | `587` | SMTP port (1–65535); `0` uses the default. |
| `user` | String | - | SMTP username. |
| `password` | String | - | SMTP password. |
| `ssl` | Bool | `false` | `true` for implicit TLS (typically port 465); `false` requires STARTTLS. |

## AI (`ai`)

These settings apply to all digests that use `view: ai`.

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `api_key` | String | - | Google Gemini API key. Required if any digest uses `view: ai`. |
| `model` | String | `gemini-3.5-flash-lite` | Gemini model ID. |
| `thinking_level` | String | Model default | One of `minimal`, `low`, `medium`, `high`, or `xhigh`, if supported by the model. Flash-Lite does not support `xhigh`; Hydrogen does not support `minimal`. |

## Appearance (`ui`)

Set `ui.theme` to choose one palette for all digests, such as `moss-teal`. See [Themes](themes.md) for a side-by-side preview. Omit it or use `default` to keep the original look. The schema offers completion for all theme names, and the browser follows the reader's light or dark system preference.

Restart the app after changing the theme. It applies to newly generated pages and HTML email attachments. Saved archives keep their original look unless regenerated.

If you used the top-level `ui:` key to hold a YAML anchor, rename the key but leave the anchor and its aliases unchanged.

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

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `to` | String | - | Recipient address. Required to send email. |
| `from` | String | - | Sender address. Required to send email. |
| `attach_files` | Bool | `true` | Attach each group's HTML file. |

### Filters (`digests[].filters`)

| Field | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `logic` | String | `OR` | Match any configured field with `OR`, or all configured fields with `AND`. |
| `feed_titles` | String[] | - | Exact matches for the RSS feed title. |
| `category_titles` | String[] | - | Exact matches for the Miniflux category title. |
| `site_urls` | String[] | - | Prefix matches for the site URL. (Legacy: `feed_urls`) |
| `entry_urls` | String[] | - | Prefix matches for the entry's URL. |
| `feed_title_patterns` | String[] | - | Regex matches for the feed title. |
| `category_title_patterns` | String[] | - | Regex matches for the category title. |
| `site_url_patterns` | String[] | - | Regex matches for the site URL. (Legacy: `feed_url_patterns`) |
| `entry_url_patterns` | String[] | - | Regex matches for the entry URL. |

Within a field, any matching value or pattern is enough. Exact and prefix matches are case-sensitive; regex uses Go syntax.

### Categories (`digests[].categories`)

For `view: ai`, list the allowed topics with a required `title` and optional `description`. Entries that do not fit go to `Uncategorized`. Omit the list to let Gemini choose the topics.
