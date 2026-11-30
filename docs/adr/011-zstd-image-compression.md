---
id: "011"
status: accepted
date: 2026-11-29
---

# Opt-in zstd layer compression for pushed images

## Context and problem statement

BuildKit compresses image layers with gzip by default. zstd compresses the same layers smaller and
decompresses faster, so images download and pull quicker. The container image specification (OCI) defines a zstd
layer media type, and BuildKit exports `compression=zstd` on its `image` and `oci` exporters. The question:
should ContainerHive publish zstd images, and what breaks for the consumers that pull them?

## Decision drivers

* Smaller images in the registry and faster pulls for consumers
* Every consumer that pulls a published image must decompress the layers
* `ch test` loads the built image tar into a Docker daemon with `docker load`
* zstd layers exist only in the OCI media-type scheme; the Docker image specification defines gzip layers only
* Docker Hub auto-detection forces Docker-scheme media types

## Considered options

* Option 1: keep gzip everywhere (status quo)
* Option 2: switch the default to zstd
* Option 3: opt-in `registry.compression: zstd` per project, gzip stays the default

## Decision outcome

Chosen option: `registry.compression` in `hive.yml` selects the layer compression for pushed images.
The values are `gzip` (default) and `zstd`. When the project sets `zstd`, ContainerHive passes
`compression=zstd` and `force-compression=true` to both the `image` (push) and the `oci` (tar) exporters,
so the pushed image and the tar in `dist/` compress identically. `force-compression` converts layers that
the build reuses from a gzip parent image or cache; without it those layers would stay gzip and the image
would mix compression algorithms.

ContainerHive rejects `compression: zstd` with an explicit `docker_media_types: true`. This is a project
policy: Docker-scheme media types define gzip layers only, so the combination cannot produce a valid image
for consumers of that scheme. BuildKit does not enforce it for zstd. The Docker Hub auto-detect path
degrades `zstd` to gzip with a warning instead of failing, so a project that does not target Docker Hub
media types explicitly still builds.

### Consumer compatibility

| Consumer                                              | Pulls zstd images |
|:------------------------------------------------------|:------------------|
| containerd, CRI-O, Podman, Kubernetes                 | Yes |
| Docker Engine 29+ with the containerd image store     | Yes |
| Docker Engine with the legacy image store             | No: `docker pull` and `docker load` reject zstd layers |
| `ch test` on a daemon with the legacy image store     | No: `ch test` fails early with a clear error |

The legacy Docker image store is the reason this stays opt-in. A project sets `compression: zstd` only when
its consumers run modern runtimes. The failure mode on an old daemon is an obscure load error, so a project
should not switch until it knows its consumers.

### Rejected: zstd as the default

A default switch breaks `docker pull` for every consumer on a legacy-store daemon, including MR preview
images that external testers pull. The gzip default keeps all existing consumers working, and the per-project
opt-in limits the blast radius to projects that choose it.

## Rejected: lazy-pulling image formats

estargz and zstd:chunked split layers for per-layer lazy pulls on Kubernetes. BuildKit can export estargz,
but ContainerHive does not build for them: lazy pulling is not a project goal.

## Pros and cons of the options

### Opt-in per project (chosen)

* Good, because existing projects and consumers keep working unchanged
* Good, because each project decides based on its known consumer base
* Bad, because a project can ship zstd images and still break external pullers that the project does not
  control

### Gzip everywhere (status quo)

* Good, because no consumer can fail
* Bad, because images stay larger and pulls stay slower than needed

## Links

* [BuildKit exporters: compression](https://docs.docker.com/build/exporters/#compression)
* [containerd image store with Docker Engine](https://docs.docker.com/engine/storage/containerd/)

<!-- markdownlint-disable-file MD013 -->
