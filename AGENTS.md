# ContainerHive

Go CLI tool for managing container image builds with dependency resolution.

## Build & Test

- **Run all tests:** `make coverage`
- **Run specific package tests:** `go test ./internal/dependency/...`
- **Run architecture tests:** `go test -run TestPackageDirections -v .`
- **Run best practices tests:** `go test -run TestContextParameterBestPractices -v .`
- **Skip integration tests:** `go test -short ./...`
- **Generate embedded resources:** `make generate` (required before build)
- **Build:** `make build` (uses `-tags prod`)
- **Generate JSON schemas:** `make generate-json-schema`

## Project Structure

- `cmd/ch/`: CLI entry point (`urfave/cli/v3`), thin glue code
- `pkg/`: public API packages
- `internal/`: private implementation
- `test-project/`: E2E test fixture for CI provider integration testing
- Strict layering: `cmd` -> `pkg` -> `internal`. No backwards reference. Enforced by architecture tests.

## Documentation

- Documentation site built with properdocs + mkdocs-material (`docs/`)
- Preview locally: `pip install -r requirements-docs.txt && properdocs serve`
- Verify before pushing: `properdocs build --strict` (catches broken links and nav problems)
- Navigation managed via `docs/.nav.yml` (awesome-nav plugin). The file lists pages explicitly, so add every new page there.
- ADRs managed via mkdocs-decision-records plugin
- Hosted at [container-hive.eu](https://container-hive.eu/)
- JSON schemas in `schemas/`, published to the docs site

### Keep docs in sync with the code

Documentation is part of the change, not a follow-up. In the same PR:

- **CLI changes** (commands, flags, env vars, defaults, output formats): update `docs/usage/cli.md`, and `docs/configuration/environment.md` for env vars. Check flags against `ch <command> --help`.
- **Config changes** (`hive.yml`, `image.yml`, `test.yml` fields): update `docs/configuration/*`, and regenerate the JSON schemas with `make generate-json-schema`.
- **Feature changes or removals**: update the matching page in `docs/usage/` or `docs/how-it-works/`, and any example in `docs/getting-started.md` or the README that the change affects.
- **New features**: add a page (or section) and register it in `docs/.nav.yml`. Explain behavior and when to use it, not just the flags.
- **Design decisions** with real trade-offs get an ADR in `docs/adr/` (copy `000-TEMPLATE.md`).
- Keep entry pages (`README.md`, `docs/index.md`, `docs/getting-started.md`) short and working. Details belong in the reference pages. Never duplicate long text between them, link instead.

### Writing style

[Vale](https://vale.sh/) defines the prose style in `docs/`, `README.md` and `CONTRIBUTING.md`, not taste. `.vale.ini` is the source of truth.

- **Style:** the Google developer documentation style, plus the project's own choices in `.vale.ini`:
  - Active voice. Name who acts: `ch renders the template`, not `the template is rendered`.
  - Sentence-case headings. Product names such as GitHub Actions keep their capitals.
  - Write `specification`, not `spec`.
  - No em dashes. Readers take them as a sign of careless or AI-generated writing. Use a comma, a colon,
    parentheses, or a new sentence.
  - At most 30 words per sentence. Split long sentences, or turn a list of clauses into a bulleted list.
  - Spell out `for example` and `that is` instead of the Latin abbreviations.
  - Passive voice, em dashes, Latin abbreviations and long sentences are errors and fail the check.
  - Avoid contractions; write `does not`.
  - Lowercase after a colon in running text and in `**Returns:**`-style labels.
- **Check before pushing:** run `vale sync` once, then `vale docs README.md CONTRIBUTING.md` (or `vale <file>` for the pages you changed). New or
  changed lines must have no errors or warnings. Suggestions are advisory.
- **Fix the prose, not the config.** Never turn off a rule, lower its level, or raise `MinAlertLevel` to get a clean run.
  Changing a style choice is a separate change with its reason as a comment in `.vale.ini`.
- **Correct terms flagged by spell check:** add product names and identifiers to
  `.vale/styles/config/vocabularies/ContainerHive/accept.txt`. Use a pattern such as `[Cc]hisel` when both casings are
  correct. Never add a typo.
- **Preferred terms** live in `.vale/styles/ContainerHive/Terms.yml`. Each pair needs a test;
  run `vale test --coverage .vale/styles/ContainerHive`.
- Keep meaning first: if a rewrite would change what a sentence says, leave the alert. Mention it in the PR.

## Workflow

- GitHub PRs for all changes
- CI runs on CircleCI

### Commits and pushing

- Never force-push. Do not amend or rebase commits that are already pushed. Add a follow-up commit instead.
- Keep commits granular: one logical change per commit. A review fix, a new test, and a documentation update each get their own commit.
- Answer review feedback with new commits on the same branch, so every round stays reviewable.
- Add the `Co-Authored-By` trailer that names the model used to write the commit.

## Code Style

- Always use early returns to reduce nesting and improve readability.
- No external testing libraries. Tests must use only the standard `testing` package.
- Use `if` + `t.Errorf`/`t.Fatalf` for assertions. No testify, gomega, or similar.
- Use table-driven tests and `t.Run` subtests where appropriate.
- Integration tests must guard with `testing.Short()` and `t.Skip` so `-short` skips them.
