# Use build IDs for merge requests

The `--build-id` flag appends a unique identifier to all image tags, allowing multiple builds to coexist in the same registry without overwriting each other. This is essential for merge request (MR) / pull request (PR) workflows where you want to build, test, and preview images before merging.

## How it works

When you pass `--build-id`, all tags get a `-build.<id>` suffix:

| Tag | Build ID | Result |
|:----|:---------|:-------|
| `1.0.0` | `mr-42` | `1.0.0-build.mr-42` |
| `1.0.0` | `build-1234` | `1.0.0-build.build-1234` |

The `-build.` infix keeps suffixed tags unambiguous: nobody can mistake `26.06-build.22` for a patch release `26.06.22`.

This applies to:

- Platform-specific push tags (for example, `1.0.0.linux-amd64-build.mr-42`)
- Multi-arch manifest tags created by `finalize` (for example, `1.0.0-build.mr-42`)
- Semantic version aliases created by `finalize` (for example, `1-build.mr-42`, `1.0-build.mr-42`)

## Recommended MR/PR workflow

### 1. Build with a build ID

Use the MR/PR number or CI job ID as the build ID:

```bash
# GitLab CI
ch --build-id "mr-${CI_MERGE_REQUEST_IID}" build

# GitHub Actions
ch --build-id "pr-${GITHUB_EVENT_NUMBER}" build
```

### 2. Finalize with the same build ID

```bash
ch --build-id "mr-${CI_MERGE_REQUEST_IID}" finalize
```

This creates manifests like `my-image:1.0.0-build.mr-42` and aliases like `my-image:1-build.mr-42`.

### 3. Test with the same build ID

```bash
ch --build-id "mr-${CI_MERGE_REQUEST_IID}" test
```

### 4. Merge and build without build ID

On the main branch, build without `--build-id` to produce the final tags:

```bash
ch build
ch finalize
```

This creates the clean `my-image:1.0.0` tag and aliases `my-image:1.0`, `my-image:1`.

### Dependencies that were not rebuilt

With [change detection](change-detection.md), a pipeline may skip a dependency. A skipped dependency has no `-build.<id>` tag, so dependent images pull its production tag (for example, `base:1.0`) instead.

## Why use build IDs

Without build IDs, concurrent MR builds would overwrite each other's tags in the registry. Build IDs solve this by namespacing tags per MR:

- **MR 42** pushes `1.0.0-build.mr-42`, which is safe to test and preview
- **MR 43** pushes `1.0.0-build.mr-43`, which doesn't conflict with MR 42
- **Main branch** pushes `1.0.0`, the final, clean tag after merge

## Flag placement

`--build-id` is a global flag, placed before the subcommand:

```bash
ch --build-id "mr-42" build
ch --build-id "mr-42" finalize
ch --build-id "mr-42" test
ch --build-id "mr-42" sbom
```

Use the same build ID across all commands in a single pipeline run to keep tags consistent.

## Cleanup

Build-ID suffixed images accumulate in the registry on every MR/PR run, even if the MR is never merged. Set up a
retention policy to automatically clean up these snapshots after a few days. Tags containing `-build.` are safe to
delete because production tags (for example, `1.0.0`) never carry the `-build.` infix.

See [Clean up registry images with retention policies](registry-retention.md) for per-provider setup instructions.
