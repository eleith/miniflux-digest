# Changelog

This project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Choose from 48 light/dark themes with [`ui.theme`](docs/config.md#appearance-ui).
- Browse all theme pairs at `/config/themes`.

### Changed

- Prepare topic-page data separately from archive file writes so previews can reuse it.

### Fixed

- Include unread entries beyond the first 1,000 when building a digest from Miniflux.
- Skip email and leave entries unread if writing the digest archive fails.
- Make digest pages easier to navigate with a keyboard or screen reader.
- Improve text contrast in both color schemes without fading viewed cards.

### Removed

- Remove the standalone preview script and its Make targets. Use `/preview/` in the Docker development build for frontend testing.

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

[Unreleased]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.2.0...main
[1.2.0]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.1.7...v1.2.0
