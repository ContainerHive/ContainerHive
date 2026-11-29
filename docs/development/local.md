# Set up local development

If you want to work on ContainerHive you can do so, easily.

Before starting to develop make sure you have read
the [Contribution Guidelines](https://github.com/ContainerHive/ContainerHive/blob/main/CONTRIBUTING.md).

## Requirements

Make sure to install the following tools:

- [Go](https://go.dev/doc/install)
- [GNU make](https://www.gnu.org/software/make/)
- [Docker](https://docs.docker.com/get-docker/)
- [pre-commit](https://pre-commit.com/)

## Run

```sh
go run ./cmd/ch/ -h
```

## Test

Run tests and show the coverage report in your default browser.

```sh
make test-coverage-report
```

Run specific package tests:

```sh
go test ./internal/dependency/...
```

Skip integration tests:

```sh
go test -short ./...
```

## Build

Build binaries for all platforms.

```sh
make build
```

## Generate embedded resources

Required before building.

```sh
make generate
```

## Preview documentation

Preview the properdocs documentation locally with hot-reload for changes.

```sh
pip install -r requirements-docs.txt
properdocs serve
```

## Lint documentation prose

[Vale](https://vale.sh/) checks the prose in `docs/`, `README.md` and `CONTRIBUTING.md` against the Google developer documentation style guide, with the
project's own choices in `.vale.ini`: active voice, sentence-case headings, and `specification` rather than `spec`. [Install Vale](https://vale.sh/docs/install), download the style package once, then lint:

```sh
vale sync
vale docs README.md CONTRIBUTING.md
```

Pull requests that change these files get Vale alerts on the lines they add. The check is advisory and does not fail the
build. The pre-commit hook stops a commit only on error-level alerts.

When Vale flags a correct project term, add it to `.vale/styles/config/vocabularies/ContainerHive/accept.txt`.

## AI usage

This project uses AI tooling (Claude Code and Mistral AI models) to assist with development. All AI-generated or AI-assisted changes are **human-reviewed** and applied responsibly. This is not AI slop. Contributors must uphold the same standard. AI tools are welcome, but the person submitting a change must understand, review, and own it.
