# Generate CI pipelines

ContainerHive generates CI pipeline configurations from your project definition, so you don't have to maintain pipeline
YAML by hand.

## Generating CI pipelines

Use `template ci` to generate a pipeline for your CI provider:

```bash
ch template ci --provider gitlab --output .gitlab-ci.yml
ch template ci --provider github --output .github/workflows/build.yml
```

### Supported providers

| Provider       | Flag value | Output                       |
|:---------------|:-----------|:-----------------------------|
| GitLab CI      | `gitlab`   | GitLab CI pipeline YAML      |
| GitHub Actions | `github`   | GitHub Actions workflow YAML |

### How it works

1. ContainerHive discovers your project and resolves image dependencies.
2. Jobs run as soon as the jobs they need have finished: an image's build waits for the images it depends on, its tests wait for its build. On GitLab, each image gets one stage, named after the image and ordered by dependency depth, that groups its build, test, and manifest jobs.
3. For each image, the pipeline includes jobs for building (per-platform), creating multi-arch manifests, and running
   tests.
4. If an image has a `latest_alias` configured, the highest semantic version tag is automatically retagged as the
   specified alias (for example, `latest`, `stable`).
5. The generated pipeline references the ContainerHive container image to run all commands.
6. Before builds, hadolint lints the Dockerfiles (enabled by default). Lint failures gate the build stage.
7. After successful builds, the pipeline generates an HTML and JSON report and publishes it to GitHub Pages or GitLab Pages.

### Options

| Flag             | Description                                                  |
|:-----------------|:-------------------------------------------------------------|
| `--provider`     | CI provider (`gitlab` or `github`), required                |
| `--output`       | Output path (default: stdout)                                |
| `--template-dir` | Custom template directory to override built-in templates     |
| `--artifacts`    | Upload/download build artifacts between jobs                 |
| `--version`      | ContainerHive version to use (default: current version)      |
| `--image-name`   | Container image name for `ch` (default: `ghcr.io/containerhive/containerhive` for `github`, `registry.gitlab.com/containerhive/containerhive` for `gitlab`) |

### Example with custom image

```bash
ch template ci \
  --provider github \
  --output .github/workflows/build.yml \
  --image-name ghcr.io/containerhive/containerhive \
  --version v1.0.0 \
  --artifacts
```

## Custom templates

For use cases beyond CI pipelines, the `template custom` command renders any Go template with full access to the project
context.

```bash
ch template custom --template my-template.gotpl --output output.yml
```

The `--output` value is itself rendered as a Go template with the same context as the template file, so the
destination can use values from the project:

```bash
ch template custom --template image.gotpl --output 'foo/{{ .Image.Name }}.yml'
```

When the output path references `.Image`, `ch` renders the template once per image and writes one file per
image. `.Image` refers to the current image in both the output path and the template content. Without
`.Image`, a single render writes a single file (and `.Image` is not available in the content). `ch` creates missing parent
directories in the output path automatically.

### Template context

Custom templates receive a `CIContext` with the following fields:

| Field             | Type   | Description                                                                                        |
|:------------------|:-------|:---------------------------------------------------------------------------------------------------|
| `Images`          | list   | All images (see below)                                                                             |
| `Platforms`       | list   | All unique platforms across all images                                                             |
| `Stages`          | list   | One stage per image, named after the image, in dependency order                                     |
| `Config`          | object | Registry and cache configuration (see below)                                                       |
| `Artifacts`       | bool   | Whether jobs pass build artifacts to each other (set by `template ci --artifacts`)                 |
| `TemplateOptions` | map    | Merged template options (defaults + `hive.yml`), same values the `option(key)` function returns     |
| `HasTagRanges`    | bool   | Whether any image defines `tag_ranges`                                                             |
| `TagRangeUnits`   | int    | Total version-cache tag units across all images (0 unless `HasTagRanges` is true)                   |
| `Command`         | string | The `ch template ci` command line. Only set by `template ci`, empty in custom templates            |
| `Version`         | string | `ch` version used in CI templates. Only set by `template ci`                                       |
| `ImageName`       | string | Container image name for `ch`. Only set by `template ci`                                           |
| `ProjectPath`     | string | `--project` value when it is not `.`. Only set by `template ci`                                    |

Each image in `Images` provides:

| Field          | Type   | Description                                                    |
|:---------------|:-------|:---------------------------------------------------------------|
| `Name`         | string | Image name                                                     |
| `Tags`         | list   | All tags including variant-suffixed tags (base + variants)     |
| `Aliases`      | map    | Alias name to the exact tag it points at: semantic version series aliases (`1.2.3` → `1.2`, `1`) and `latest_alias`, including variant-suffixed ones. Same resolution as the registry retagging step |
| `Dependencies` | list   | Names of images this image depends on                          |
| `Depth`        | int    | Dependency depth (0 = no dependencies)                         |
| `Platforms`    | list   | Target platforms: union of the base tag and variant platforms. Plain `linux` platforms shorten to the architecture (`amd64`), others keep their full value (`linux/arm/v7`); use `platform_id` for identifiers |
| `ReadmePath`   | string | Path to the image's `README.md`, empty if it has none. Load the content with `read_file` |
| `ShardUnits`   | int    | Number of shard units (base + variant tags), the useful max   |
| `BuildShards`  | int    | Effective parallel for build jobs (min(ci_build_shards, ShardUnits)) |
| `TestShards`   | int    | Effective parallel for test jobs (min(ci_test_shards, ShardUnits))  |

`Config` exposes the project registry and cache configuration:

| Field                      | Type   | Description                                                        |
|:---------------------------|:-------|:-------------------------------------------------------------------|
| `Config.Registry.Address`  | string | Container registry address                                         |
| `Config.Registry.DockerMediaTypes` | bool | Force Docker-scheme media types (`null` = auto-detect)      |
| `Config.Registry.Compression` | string | Layer compression for pushed images (`gzip`, `zstd`; empty = gzip) |
| `Config.RegistryHost()`    | string | Registry hostname without path (for example, `docker.io/timoreymann` → `docker.io`) |
| `Config.Cache.Type`        | string | Cache backend: `s3` or `registry`                                  |
| `Config.Cache.Endpoint`    | string | S3 endpoint URL                                                    |
| `Config.Cache.Bucket`      | string | S3 bucket name                                                     |
| `Config.Cache.Region`      | string | S3 region                                                          |
| `Config.Cache.AccessKeyId` | string | S3 access key ID                                                   |
| `Config.Cache.SecretAccessKey` | string | S3 secret access key. Available, but avoid rendering it into committed files |
| `Config.Cache.UsePathStyle` | bool  | Use path-style S3 URLs                                             |
| `Config.Cache.Ref`         | string | Registry cache ref (for example, `registry:5000/cache`)                    |
| `Config.Cache.Insecure`    | bool   | Allow insecure registry connections                                |

!!! note

    `Config.Registry` and `Config.Cache` are pointers and render as `<no value>` when unset. Guard with
    `{{ with .Config.Cache }}...{{ end }}`. `Registry.DockerMediaTypes` is a tri-state: unset means auto-detect.
    `Registry.Compression` is empty when unset (gzip default).

The context also provides helper methods, callable like functions:

| Method                 | Description                                                              |
|:-----------------------|:-------------------------------------------------------------------------|
| `ChCmd()`              | The `ch` command prefix, including `-p <project>` when you set a project path |
| `Dist()`               | The `dist` directory path, prefixed with the project path when set       |
| `VersionCacheDir()`    | The `tag_ranges` version cache path, prefixed with the project path when set |

### Template functions

Templates have access to [Sprig](http://masterminds.github.io/sprig/) functions plus:

| Function                  | Description                                                                             |
|:--------------------------|:----------------------------------------------------------------------------------------|
| `resolve_base(name, tag)` | Produces an internal image reference (`__hive__/name:tag`) for inter-image dependencies |
| `option(key)`             | Returns the value of a template option from `hive.yml`, or empty string if not set      |
| `platform_id(platform)`   | Turns a platform into a value safe for job IDs and artifact names: `amd64` stays `amd64`, `linux/arm/v7` becomes `linux-arm-v7` |
| `platform_dir(platform)`  | Returns the `dist/` directory name of a platform, for example, `linux-amd64` for `amd64` |
| `platform_arch(platform)` | Returns the architecture of a platform, for example, `arm64` for `linux/arm64/v8` |
| `read_file(path)`         | Returns the content of a file, or an empty string for an empty path, for example `{{ .Image.ReadmePath \| read_file }}`. Fails if the file does not exist |

### Example custom template

```gotpl
{{- range .Images }}
Image: {{ .Name }}
  Tags: {{ range .Tags }}{{ . }}, {{ end }}
  Platforms: {{ range .Platforms }}{{ . }}, {{ end }}
  Dependencies: {{ range .Dependencies }}{{ . }}, {{ end }}
{{ end }}
```

## Overriding built-in CI templates

You can override the built-in CI templates by providing a custom template directory:

```bash
ch template ci --provider gitlab --template-dir ./my-templates --output .gitlab-ci.yml
```

The directory should contain `.gotpl` files following the same structure as the built-in templates. Files in the custom
directory take precedence over the built-in ones.

### Built-in template structure

```
templates/<provider>/
├── pipeline.yml.gotpl   (or workflow.yml.gotpl for GitHub)
├── build-job.yml.gotpl
├── lint-job.yml.gotpl
├── manifest-job.yml.gotpl
└── test-job.yml.gotpl
```

The entrypoint template includes the job templates as partials using `{{ template "build-job.yml.gotpl" . }}`.

## The `generate` command

Before building or generating CI configs, run `generate` to discover the project and render all configurations to
`dist/`:

```bash
ch generate
```

This processes `hive.yml` and all `image.yml` definitions, renders Dockerfiles and test templates, and prepares the
`dist/` directory for subsequent `build`, `test`, and `sbom` commands.

## Report generation

By default, the generated CI pipeline includes a `report` job that runs after all build jobs complete. This job
generates:

- `dist/report.html`: interactive HTML report with image details, tags, platforms, and SBOM data
- `dist/report.json`: machine-readable JSON report

### GitHub Pages

The HTML report is automatically deployed to GitHub Pages. Your repository must have Pages enabled in settings with the
source set to **GitHub Actions**.

### GitLab Pages

The pipeline uploads the report as a GitLab Pages artifact and exposes it as "ContainerHive Report" in the merge request widget. The
JSON report is also available as an artifact.

The `report` job has no `needs`. It sits in the `report` stage, which comes after the stage of every image, so GitLab
starts it when all earlier jobs have finished. GitLab limits `needs` to 50 entries, so listing every build job would
break the pipeline for projects with many images. The job downloads the artifacts of all earlier stages by default.
The `pages` job follows in the last stage and publishes the report.

Because the report only receives artifacts from earlier stages, `ch template ci --provider gitlab` rejects images named
`report` or `pages` while `ci_report` is on. GitHub Actions and `ch template custom` still accept these names. Rename the image or set the `ci_report` template
option to `false`.

## Lint job

By default, the generated CI pipeline includes a `lint` job that runs after the `generate` stage and before any build
stages. This job lints all plain Dockerfiles in the project using [hadolint](https://github.com/hadolint/hadolint)
via `ch lint`.

### GitLab Code Quality report

For GitLab CI, the lint job produces a [Code Quality report](https://docs.gitlab.com/ee/ci/testing/code_quality.html)
artifact that GitLab renders inline on merge requests. The report uses the `codeclimate` output format:

```bash
ch lint --format codeclimate=gl-code-quality-report.json
```

### GitHub Actions annotations

For GitHub Actions, use the `github-actions` output format to emit annotations inline on pull request diffs:

```bash
ch lint --format github-actions
```

Lint failures still cause the job to fail and gate subsequent build jobs. Without the `--format` flag, findings only
appear in the workflow log. Using `--format github-actions` makes them visible on the changed lines in the PR.

### Disabling linting

To turn off the lint job entirely, set `ci_lint` to `false` in your `hive.yml`:

```yaml
template_options:
  ci_lint: false
```

## Reducing SBOM size

Syft attaches CPEs to every component by default, which is a meaningful contributor to SBOM size on images with
many packages. Set `ci_sbom_generate_cpes` to `false` to pass `--no-cpe` to `ch sbom` in the generated GitLab CI
pipeline, trading CPE-based vulnerability matching for a smaller artifact. This helps if you're running into GitLab's
SBOM artifact size limits:

```yaml
template_options:
  ci_sbom_generate_cpes: "false"
```

## Cancelling outdated pipelines

By default, when a new pipeline starts on the same branch, the CI system cancels in-progress pipelines from earlier
commits to save CI resources. The `ci_cancel_outdated` option controls this behaviour.

### GitHub Actions

The generated workflow uses a `concurrency` group scoped to the workflow and branch. On a push to the default branch,
a new run cancels the previous in-progress run. Pull request runs use a unique group per run, so PR behaviour stays the
same (no cancellation, no queueing).

Requires `actions: read` permission (included in the generated workflow).

### GitLab CI

The generated pipeline sets `workflow:auto_cancel:on_new_commit: interruptible` (GitLab 16.9+) and marks all jobs as
`interruptible: true` via the `default` block (GitLab 15.9+). This forces auto-cancel of superseded in-progress
pipelines on the same ref, regardless of the project-level "Auto-cancel redundant pipelines" setting.

Note: GitLab's auto-cancel mechanism applies per ref. A new push to a merge request also cancels that MR's
superseded pipeline. There is no clean way to restrict cancellation to the default branch only.

To turn it off, set `ci_cancel_outdated` to `false` in your `hive.yml`:

```yaml
template_options:
  ci_cancel_outdated: "false"
```

## Change detection

Merge and pull request pipelines only build, test and finalize the images a change affects, see [Build only changed images](change-detection.md) for the rules and the provider differences. Configure which files count in [`change_detection`](../configuration/hive.md#change_detection).

To build every image in every pipeline, set `ci_change_detection` to `false` in your `hive.yml`:

```yaml
template_options:
  ci_change_detection: "false"
```

## Docker-in-Docker for test jobs

[`ch test`](cli.md#test) needs a Docker daemon. Both providers start the privileged
[`dind`](https://github.com/ContainerHive/helper-images/blob/main/images/dind/README.md) image from the
[ContainerHive helper images](https://github.com/ContainerHive/helper-images):

- **GitHub Actions** runs it as a container on the runner VM, with `--privileged`.
- **GitLab CI** runs it as a `dind` service. This needs a runner that allows privileged services, which GitLab.com
  hosted runners and most self-managed Docker executors do.

### Kubernetes runners without privileged pods

On a GitLab Kubernetes executor that forbids privileged pods, the privileged daemon does not start. Switch to the rootless
[`dind-rootless`](https://github.com/ContainerHive/helper-images/blob/main/images/dind-rootless/README.md) image with
`ci_dind_image`:

```yaml
template_options:
  ci_dind_image: ghcr.io/containerhive/helper-images/dind-rootless:29.9
```

The rootless daemon needs a user mapping that fits the pod (`hostUsers: false`), which is a cluster-side setting.
It does not start on GitHub-hosted runners, because they restrict unprivileged user namespaces.

To use the upstream image or your own mirror instead, set `ci_dind_image` to it, for example `docker:dind`.

The BuildKit daemon for the build jobs comes from the
[`buildkit`](https://github.com/ContainerHive/helper-images/blob/main/images/buildkit/README.md) helper image. Use
`ci_buildkit_image` and `ci_buildkit_version` to pin another one, for example the upstream `moby/buildkit`.

## Sharding build and test jobs

For GitLab CI, `ci_build_shards` and `ci_test_shards` set an upper bound on `parallel: N` for each build/test job. `ch` caps the
actual value per image at the number of shard units (base + variant tags) that image has. Images with fewer
tags than the configured value therefore never spawn empty jobs that no-op. See [Split work across shards](sharding.md) for the
full picture; you set the template option the same way as `ci_lint` earlier on this page:

Generated build and test jobs run once per platform and pass `--platform` to `ch`, which skips tags and variants that do
not support that platform (see [Selecting platforms](multi-platform.md#selecting-platforms-with-platform)).
Generated test jobs run on matching architecture runners. In GitLab, each job extends a shared
`.test-<platform>` (and `.build-<platform>`) base, which you can extend in your root `.gitlab-ci.yml` to add runner
tags. `<platform>` is the platform with `linux/` dropped for plain architectures and `/` replaced by `-` otherwise:
`amd64`, `arm64`, `linux-arm-v7`, `windows-amd64`. Job IDs and artifact names use the same form.

```yaml
.test-arm64:
  tags: [my-arm64-runner]
```

```yaml
template_options:
  ci_build_shards: "5"
  ci_test_shards: "5"
```

## Registry retention

Every generated pipeline pushes per-platform intermediate images into the registry, and with `--build-id` also snapshot
manifests and aliases. These accumulate over time, even for MRs that are never merged. Since `ch test` and
`ch finalize` need to pull these images, skipping pushes is not an option. Instead, configure a registry-level
retention policy to automatically clean up snapshot images after a few days.

See [Clean up registry images with retention policies](registry-retention.md) for per-provider setup instructions.
