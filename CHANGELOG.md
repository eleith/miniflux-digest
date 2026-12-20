# Changelog

This project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.4.0] - 2026-12-20

### Changed

- **Breaking configuration change:** Replace the family-accent theme matrix with ten [color themes](docs/themes.md). Before restarting, replace any retired `ui.theme` ID with a supported ID or `default`. Unknown IDs still fail validation. Saved archives keep their original appearance.
- Make visited articles easier to spot, clarify hover and keyboard focus, and make article shortcuts follow the focused article.
- Run the development Docker Compose stack through fnox to load secrets from the local keychain.

## [1.3.0] - 2026-12-11

### Added

- Choose from 48 light/dark themes with [`ui.theme`](docs/config.md#appearance-ui). Browse them at `/config/themes`.
- Add a [quick start](README.md#get-started) and [screenshots](docs/screenshots.md).

### Changed

- Highlight only the clickable parts of cards and story headings on hover.
- Track opened topics and articles as browser-local visits instead of marking them read. Miniflux's `mark_as_read` setting is unchanged.
- Replace the standalone preview script with `/preview/` in the Docker development build.

Saved archives keep their original appearance and behavior unless regenerated.

### Fixed

- Fetch all unread Miniflux entries, including those beyond the first 1,000.
- Skip email and leave entries unread if writing the archive fails.
- Keep Miniflux reader links working for installs under a subpath.
- Improve keyboard navigation, screen reader support, and text contrast.

## [1.2.0] - 2026-12-10

### Added

- Use [Compose-style environment interpolation](docs/config.md#environment-variables) in `config.yaml`.
- Set the Gemini model and thinking level in `config.yaml` without rebuilding. Use `config.schema.json` for editor validation and completion.

### Changed

- Replace generated topic summaries with a preview of the three largest stories and a total story count.
- Show entry counts on topic sections and let readers collapse each section.

### Fixed

- Require entry IDs in AI groups and subgroups so replies with only group titles no longer silently leave articles unassigned.
- Show articles only once when some story-clustering batches fail.

### Security

- Update Go networking and text dependencies, gRPC, OpenTelemetry, and go-mail to address security advisories.

[Unreleased]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.4.0...main
[1.4.0]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.3.0...v1.4.0
[1.3.0]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.2.0...v1.3.0
[1.2.0]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.1.7...v1.2.0
