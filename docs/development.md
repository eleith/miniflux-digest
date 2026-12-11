# Development

## Installation

install mise, fnox, docker and get up and running with

```bash
mkdir web/archive
mise docker build
mise docker up
```

## Live Reloading

[Air](https://github.com/air-verse/air) provides live reloading so you can make
`.go` and other changes.

however, any `config.yaml` changes will require a restart with

```bash
mise docker restart
```

## Preview

for working with the html output, you can use `https://localhost:3001/preview`

for working with themes, you can use `https://localhost:3001/config/themes`

## Email / LLM

currently, email / llm require wiring up a real miniflux / smtp endpoint in your
config and running with `run_at_startup: true`

## Contributing

please fork and make this your own and let me know how you made it better for you.

if you want to contribute back, please see [Philosophy](/docs/philosophy.md) and
[Testing](/docs/testing.md) and don't expect every contribution to be accepted,
but all will be considered!
