# Changelog

This project follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Set the Gemini model and thinking level in `config.yaml` without rebuilding. Use `config.schema.json` for editor validation and completion.

### Fixed

- Require entry IDs in AI groups and subgroups so replies with only group titles no longer silently leave articles unassigned.
- Show articles only once when some story-clustering batches fail.

[Unreleased]: https://git.eleith.com/eleith/miniflux-digest/compare/v1.1.7...main
