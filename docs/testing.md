# Testing

From the repository root, use the Go version in [go.mod](../go.mod) and the golangci-lint version in [PR checks](../.woodpecker/pr-checks.yml).

```sh
make vendor
make lint
make test
make test-coverage
```

Aim to keep code coverage above 70%. CI reports coverage on PRs and fails below 60%.

No Miniflux or Gemini account needed. If you change the preview, run its tests too:

```sh
GOFLAGS=-tags=devpreview make test
```

For UI changes, open the [dev preview](development.md) in light and dark mode and try it with the keyboard. The fixture stays the same, which is the idea.
