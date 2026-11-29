Home
===

<figure markdown="span">
![Logo](./images/logo_with_text_line.png){ width="512" }
</figure>

Swarm it. Build it. Run it. Managing container base and library images has never been easier.

ContainerHive turns a directory of Dockerfiles into a dependency-aware build: it works out the build order, builds with BuildKit, runs your tests, generates SBOMs, and writes the CI pipeline.

```
images/
├── base/      # Dockerfile: FROM ubuntu:24.04
└── node/      # Dockerfile: FROM __hive__/base:1.0.0
```

```bash
ch generate && ch build && ch test
```

<div class="grid cards" markdown>

- :material-rocket-launch:{ .lg .middle } **New here?**

    ---

    Go from an empty directory to a first tested build in a few minutes. Not sure ContainerHive fits your use case? Read why it exists first.

    [:octicons-arrow-right-24: Get started](./getting-started.md)

    [:octicons-arrow-right-24: Why ContainerHive?](./why-containerhive.md)

- :material-book-open-variant:{ .lg .middle } **Already using it?**

    ---

    Look up commands and flags, `hive.yml` and `image.yml` fields, or how to wire ContainerHive into your CI provider.

    [:octicons-arrow-right-24: Command-line reference](./usage/cli.md)

    [:octicons-arrow-right-24: Configuration](./configuration/hive.md)

    [:octicons-arrow-right-24: CI integration](./usage/ci-integration.md)

</div>

## Features

- **Next-gen builds**: powered by BuildKit, the modern container image builder behind Docker.
- **Multi-platform ready**: build and push images for any architecture in a single workflow.
- **YAML-driven management**: define and maintain image sets and variants declaratively.
- **Reproducible layers**: guarantee consistent, bit-for-bit identical builds every time (given the same inputs).
- **Testing built in**: validate images as part of the build process, no extra tooling needed.
- **Smart caching**: optimized caching via S3 or registry backends, no manual tuning required.
- **SBOM generation**: generate CycloneDX SBOMs for all built images using Syft.
- **CI pipeline generation**: generate GitLab CI and GitHub Actions pipelines from your project definition.
- **Bring your own BuildKit**: connect to any BuildKit instance: a local daemon, a shared cluster service, or a sidecar in a hardened Kubernetes environment.

## Requirements

- [BuildKit](https://github.com/moby/buildkit) daemon (`ch dev buildkitd start` can run one for you)
- S3-compatible storage for caching (optional)

Prebuilt binaries are available for Linux and macOS (64-bit and ARM 64-bit), plus a Docker image. See [Install ContainerHive](./installation.md).
