# Testing

in your terminal, run

```sh
make vendor
make lint
make test
make test-coverage
```

## Coverage

Testing is an art. keep tests light and focused on internal logic and things
that might break in the future.

CI reports coverage on PRs and will fail if the app falls below 60%.
