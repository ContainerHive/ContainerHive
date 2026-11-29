# Build only changed images

Change detection works out which images a change affects, so a merge or pull request pipeline does not have to rebuild the whole project.

## How it works

`ch changes` checks every changed file against these rules, in order:

1. It matches a [`treat_as_global`](../configuration/hive.md#change_detection) pattern: it affects every image.
2. It matches an [`exclude`](../configuration/hive.md#change_detection) pattern: `ch` ignores it.
3. It is inside an image directory (the directory holding `image.yml`, including variants): it changes that image.
   A symlinked `images` directory counts as the directory it points to. Pointing the link elsewhere changes the link itself, which rebuilds every image.
4. Anything else counts as unmatched. By default an unmatched file affects every image. Pass `--unmatched ignore` to drop unmatched files.

A change affects the changed image and every image that directly or transitively depends on it. Dependencies are the same as in [`ch graph`](cli.md#graph): `FROM __hive__/...`, `parent` references and `depends_on`.

For `base -> python -> pre-commit`, where `pre-commit` depends on `python`:

| Changed file | Affected images |
|:-------------|:----------------|
| `images/pre-commit/Dockerfile` | `pre-commit` |
| `images/python/image.yml` | `python`, `pre-commit` |
| `images/base/Dockerfile` | `base`, `python`, `pre-commit` |
| `README.md` | none (excluded by default) |
| `.pre-commit-config.yaml` | all (global by default) |

## Compute the affected images

Compare `HEAD` with a base revision. ContainerHive diffs against their merge base, the same diff a merge request shows:

```bash
ch changes --base origin/main
```

The command prints one affected image per line. Use `--format json` for the full result, including the changed images and the reason for a global rebuild.

Without git, pass the changed files yourself, relative to the project root. List both paths of a moved file, so the image it moved away from counts as changed too:

```bash
git diff --no-renames --name-only origin/main... | ch changes --files-from -
```

`git diff` prints paths relative to the repository root. The preceding command therefore needs the project root to be the repository root. For a project in a subdirectory, use `--base`, which converts the paths itself, or convert them yourself. Paths of files outside the project start with `../`, which only counts for image directories there, such as a symlinked `images` directory.

If `ch` cannot compute the diff, for example because the clone is shallow and the base commit is missing, it treats every image as affected. Fetch the full history, or at least the base commit, in CI.

## Limit a pipeline to the affected images

`--write` stores the result as `dist/changes.json`. Run it after `ch generate`, which clears `dist/`, and so does the global `--generate` flag. A stale change set therefore never limits a later build:

```bash
ch generate --build-id "$ID"
ch changes --base "$BASE" --write
ch build --build-id "$ID"
```

While `dist/changes.json` exists, `build`, `test`, `finalize` and `sbom` only process affected images. With explicit [filters](filtering.md), `ch` drops unaffected images from the filters.

With a [build ID](build-ids.md), a dependency that was not rebuilt has no `-build.<id>` tag. The build then pulls the dependency's production tag from the registry instead, so that tag must exist, which it does after a regular build of the default branch.

## Generated CI pipelines

[Generated pipelines](ci-integration.md#change-detection) use change detection by default. Pipelines on the default branch, on tags, and on schedules still build every image.

| | GitHub Actions | GitLab CI |
|:--|:--|:--|
| Applies to | `pull_request` events | Merge request pipelines, and push pipelines of branches other than the default branch |
| Compared against | The pull request base | The merge request target branch, or the default branch for branch pipelines |
| Unaffected images | Jobs show as skipped | Jobs are not created (`rules:changes`) |
| Unmatched files | Rebuild every image | Ignored |

GitLab decides which jobs exist when it creates the pipeline, from static `rules:changes` paths. Those paths cannot express a catch-all for any other file, so on GitLab unmatched files never trigger a build. Add such files to `treat_as_global` if they should. For the same reason the GitLab `generate` job runs `ch changes --strict`: if `ch` cannot compute the diff, the pipeline fails instead of expecting jobs that GitLab did not create. GitLab `rules:changes:compare_to` with variables needs GitLab 17.2 or later.

The image jobs carry rules for merge request pipelines, so `generate`, `lint` and `report` get an explicit rule as well. Projects that use `workflow:rules`, such as the `Workflows/MergeRequest-Pipelines` template, run one pipeline per change. A project without `workflow:rules` also gets a merge request pipeline next to the branch pipeline while a merge request is open. Add `workflow:rules` to choose one of them.

GitLab accepts at most 50 paths in one `rules:changes` rule. An image whose directories, dependency directories, and `treat_as_global` patterns add up to more gets no change rule. GitLab always creates its jobs, and `dist/changes.json` makes them skip the work when the image is not affected.

## Configure the rules

See [`change_detection`](../configuration/hive.md#change_detection) for the patterns and their defaults.
