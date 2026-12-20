# Testing

Run `make check` (or `mise run check`) to vendor dependencies, lint, and run the
Go tests. Run `make test-coverage` for the Go coverage report. CI enforces a
60% floor; prioritize tests that protect application behavior over raising the
percentage.

## Browser checks

Use the digest preview for UI changes. Tab through a selected article's title
and footer links, try `j`/`k` and `v`/`V`, and collapse and reopen a topic. Check
that reading an article marks it visited and that scrolling alone does not.
Use `/config/themes` to check text and focus contrast in light, dark, and
forced-colors modes when changing palettes or shared card styles.
