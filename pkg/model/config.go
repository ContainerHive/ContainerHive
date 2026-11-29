package model

import (
	"fmt"
	"strings"
)

const DistDirName = "dist"

// HiveParentPlaceholder is the source-Dockerfile token that pkg/rendering
// substitutes with a concrete __hive__/<image>:<tag> reference at generate
// time. Lint and rendering both depend on it, so it lives here to avoid
// divergence between consumers.
const HiveParentPlaceholder = "__hive_parent__"

// Secrets represents a collection of named secrets
// This is a type alias to the secrets.Secrets type
type Secrets map[string]Secret

// Secret represents a named secret with its value configuration
// This is a simplified version for the model package
type Secret struct {
	SourceType string `yaml:"source,omitempty" json:"source,omitempty" jsonschema:"Source type of the secret (env, plain). If omitted, auto-detected from value."`
	Value      string `yaml:"value" json:"value" jsonschema:"Value of the secret (env var name or plain text)"`
}

// SecretValue represents how a secret value should be resolved
type SecretValue struct {
	SourceType string `yaml:"source,omitempty" json:"source,omitempty" jsonschema:"Source type of the secret (env, plain). If omitted, auto-detected from value."`
	Value      string `yaml:"value" json:"value" jsonschema:"Value of the secret (env var name or plain text)"`
}

// VariantConfig defines a variant in the image definition YAML file.
type VariantConfig struct {
	Name      string            `yaml:"name" json:"name" jsonschema:"Name of the variant"`
	TagSuffix string            `yaml:"tag_suffix" json:"tag_suffix" jsonschema:"Suffix to append to the tag name for this variant"`
	Build     string            `yaml:"build,omitempty" json:"build,omitempty" jsonschema:"Build backend for this variant (dockerfile, nix, chisel). Omit to auto-detect from the variant build entrypoint."`
	Nix       *NixConfig        `yaml:"nix,omitempty" json:"nix,omitempty" jsonschema:"Nix flake build configuration for this variant, applies when build is nix"`
	Chisel    *ChiselConfig     `yaml:"chisel,omitempty" json:"chisel,omitempty" jsonschema:"Chisel build configuration for this variant, applies when build is chisel"`
	Config    *ImageRunConfig   `yaml:"config,omitempty" json:"config,omitempty" jsonschema:"Runtime configuration of the built image for this variant (nix, chisel backend)"`
	Versions  Versions          `yaml:"versions" json:"versions,omitempty" jsonschema:"Versions to use for this variant"`
	BuildArgs BuildArgs         `yaml:"build_args" json:"build_args,omitempty" jsonschema:"Build args to add for this variant"`
	Platforms []string          `yaml:"platforms,omitempty" json:"platforms,omitempty" jsonschema:"Target platforms for this variant (e.g. linux/amd64)"`
	Report    ReportConfig      `yaml:"report" json:"report,omitempty" jsonschema:"Report metadata"`
	Labels    map[string]string `yaml:"labels,omitempty" json:"labels,omitempty" jsonschema:"Custom OCI image labels applied to this variant. Overrides tag and image labels."`
}

// ReportConfig holds report-related metadata for an image or variant.
type ReportConfig struct {
	Icon *string `yaml:"icon" json:"icon" jsonschema:"Icon slug for devicon (e.g. go-original)"`
}

// LatestAliasConfig configures automatic latest-alias assignment for an image.
type LatestAliasConfig struct {
	Tag       string `yaml:"tag" json:"tag" jsonschema:"Alias tag name to assign to the highest semantic version (e.g. latest, stable),required"`
	OnMissing string `yaml:"on_missing,omitempty" json:"on_missing,omitempty" jsonschema:"Behaviour when no semantic tags are found: error (default), warning, silent"`
}

// NixConfig configures the Nix flake build backend for an image or variant.
// It only applies when Build is nix.
//
// ContainerHive builds the installable by convention: packages.<system>.default
// with system mapped from the target platform. Flakes must define that
// attribute.
type NixConfig struct {
	// BuilderImage is the container image that provides nix for the build.
	// Empty uses the built-in default builder image.
	BuilderImage string `yaml:"builder_image,omitempty" json:"builder_image,omitempty" jsonschema:"Container image providing nix for the build (e.g. nixos/nix:2.31). Empty uses the ContainerHive nix helper image."`
	// ExtraArgs holds additional arguments passed to nix build.
	ExtraArgs []string `yaml:"extra_args,omitempty" json:"extra_args,omitempty" jsonschema:"Additional arguments passed to nix build (e.g. --impure)"`
	// Parent mounts a parent image rootfs into the build. Hive references
	// (`__hive__/<name>:<tag>`) resolve through the local build cache or the
	// registry, like Dockerfile references, and add the build order edge
	// without an explicit depends_on. Plain image references resolve through
	// the registry. The flake output overlays the parent rootfs.
	Parent string `yaml:"parent,omitempty" json:"parent,omitempty" jsonschema:"Parent image rootfs mounted into the nix build (e.g. __hive__/base:1.0 or ubuntu:22.04). The flake output overlays it."`
	// StoreCache keeps the nix store across builds in a persistent cache
	// mount. It warms rebuilds after a flake change inside one BuildKit
	// daemon. It does not survive a fresh daemon; the registry cache and
	// binary caches cover that.
	StoreCache *bool `yaml:"store_cache,omitempty" json:"store_cache,omitempty" jsonschema:"Keep the nix store across builds with a persistent cache mount (default false)"`
}

// StoreCacheEnabled reports whether the persistent nix store cache mount is
// active. The zero value keeps the default off.
func (c NixConfig) StoreCacheEnabled() bool {
	return c.StoreCache != nil && *c.StoreCache
}

// ChiselConfig configures the Chisel cut build backend for an image or
// variant. It only applies when Build is chisel.
//
// The slice selection and the release live in the chisel.yaml cut spec next
// to image.yml; this block configures how the build runs.
type ChiselConfig struct {
	// BuilderImage is the container image the build stages run in. The build
	// installs only what the image lacks: git and ca-certificates with
	// apt-get (so Debian or Ubuntu based), and the pinned chisel release
	// from GitHub when the image ships no chisel.
	// Empty uses the ContainerHive chisel helper image, which ships all three.
	BuilderImage string `yaml:"builder_image,omitempty" json:"builder_image,omitempty" jsonschema:"Container image providing the build base for the chisel build (e.g. ubuntu:24.04). Missing git, ca-certificates and chisel are added on top, so apt-get is needed unless the image ships them. Empty uses the ContainerHive chisel helper image."`
	// ChiselVersion pins the chisel release fetched for the build, e.g.
	// v1.5.1. Empty uses the chisel shipped by the builder image, or the
	// built-in default version when the image ships none.
	ChiselVersion string `yaml:"chisel_version,omitempty" json:"chisel_version,omitempty" jsonschema:"Chisel tool version for the build (e.g. v1.5.1). Downloaded unless the builder image already ships that version. Empty uses the version shipped by the builder image, or the default version."`
	// ExtraArgs holds additional arguments passed to chisel cut.
	ExtraArgs []string `yaml:"extra_args,omitempty" json:"extra_args,omitempty" jsonschema:"Additional arguments passed to chisel cut"`
	// Parent mounts a parent image rootfs into the build. Hive references
	// (`__hive__/<name>:<tag>`) resolve through the local build cache or the
	// registry, like Dockerfile references, and add the build order edge
	// without an explicit depends_on. Plain image references resolve through
	// the registry. The cut rootfs overlays the parent rootfs.
	Parent string `yaml:"parent,omitempty" json:"parent,omitempty" jsonschema:"Parent image rootfs mounted into the chisel build (e.g. __hive__/base:1.0 or ubuntu:22.04). The cut rootfs overlays it."`
	// Cache keeps the chisel release git checkout and the downloaded
	// packages across builds in a persistent cache mount. It warms rebuilds
	// inside one BuildKit daemon. It does not survive a fresh daemon.
	Cache *bool `yaml:"cache,omitempty" json:"cache,omitempty" jsonschema:"Keep the chisel release checkout and downloaded packages across builds with a persistent cache mount (default true)"`
}

// CacheEnabled reports whether the persistent chisel cache mount is active.
// The default is on: the zero value keeps the cache enabled.
func (c ChiselConfig) CacheEnabled() bool {
	return c.Cache == nil || *c.Cache
}

// ImageRunConfig captures the runtime configuration applied to the image
// built by the Nix or Chisel backends, since flakes and cut specs do not
// carry Dockerfile instructions.
type ImageRunConfig struct {
	Entrypoint []string          `yaml:"entrypoint,omitempty" json:"entrypoint,omitempty" jsonschema:"Entrypoint of the built image"`
	Cmd        []string          `yaml:"cmd,omitempty" json:"cmd,omitempty" jsonschema:"Default command of the built image"`
	Env        map[string]string `yaml:"env,omitempty" json:"env,omitempty" jsonschema:"Environment variables of the built image"`
	User       string            `yaml:"user,omitempty" json:"user,omitempty" jsonschema:"User of the built image, as uid[:gid]"`
	WorkingDir string            `yaml:"working_dir,omitempty" json:"working_dir,omitempty" jsonschema:"Workdir of the built image"`
}

// ImageDefinitionConfig is the parsed content of an image definition YAML file.
type ImageDefinitionConfig struct {
	Description string             `yaml:"description" json:"description,omitempty" jsonschema:"Description of the image"`
	Build       string             `yaml:"build,omitempty" json:"build,omitempty" jsonschema:"Build backend (dockerfile, nix, chisel). Omit to auto-detect from the build entrypoint."`
	Nix         *NixConfig         `yaml:"nix,omitempty" json:"nix,omitempty" jsonschema:"Nix flake build configuration, applies when build is nix"`
	Chisel      *ChiselConfig      `yaml:"chisel,omitempty" json:"chisel,omitempty" jsonschema:"Chisel build configuration, applies when build is chisel"`
	Config      *ImageRunConfig    `yaml:"config,omitempty" json:"config,omitempty" jsonschema:"Runtime configuration of the built image (nix, chisel backend)"`
	Tags        []*Tag             `yaml:"tags" json:"tags" jsonschema:"Tags to create for this image"`
	TagRanges   []*TagRange        `yaml:"tag_ranges,omitempty" json:"tag_ranges,omitempty" jsonschema:"Tag ranges generating tags from external version sources at discovery time"`
	Variants    []VariantConfig    `yaml:"variants" json:"variants,omitempty" jsonschema:"Variants to create for this image"`
	Versions    Versions           `yaml:"versions" json:"versions,omitempty" jsonschema:"Versions to use for this image"`
	BuildArgs   BuildArgs          `yaml:"build_args" json:"build_args,omitempty" jsonschema:"Build args to add for this image"`
	Secrets     Secrets            `yaml:"secrets" json:"secrets,omitempty" jsonschema:"Secrets to resolve for this image"`
	DependsOn   []string           `yaml:"depends_on" json:"depends_on,omitempty" jsonschema:"Names of other images in this project that must be built before this image"`
	Platforms   []string           `yaml:"platforms,omitempty" json:"platforms,omitempty" jsonschema:"Target platforms for this image (e.g. linux/amd64)"`
	LatestAlias *LatestAliasConfig `yaml:"latest_alias,omitempty" json:"latest_alias,omitempty" jsonschema:"Configure an alias pointing to the highest semantic version tag"`
	Report      ReportConfig       `yaml:"report" json:"report,omitempty" jsonschema:"Report metadata"`
	Labels      map[string]string  `yaml:"labels,omitempty" json:"labels,omitempty" jsonschema:"Custom OCI image labels applied to this image. Standard auto-derived OCI keys override these."`
}

// BuildKitConfig holds the BuildKit daemon connection settings.
type BuildKitConfig struct {
	Address string `yaml:"address" json:"address" jsonschema:"BuildKit daemon address (e.g. tcp://127.0.0.1:8502)"`
}

// CacheConfig configures the build cache backend (S3 or registry).
type CacheConfig struct {
	// Type discriminates the cache backend: "s3" or "registry"
	Type string `yaml:"type" json:"type" jsonschema:"Cache type (s3, registry),required"`

	// S3 fields (type: s3)
	Endpoint        string `yaml:"endpoint,omitempty" json:"endpoint,omitempty" jsonschema:"S3 endpoint URL"`
	Bucket          string `yaml:"bucket,omitempty" json:"bucket,omitempty" jsonschema:"S3 bucket name"`
	Region          string `yaml:"region,omitempty" json:"region,omitempty" jsonschema:"S3 region"`
	AccessKeyId     string `yaml:"access_key_id,omitempty" json:"access_key_id,omitempty" jsonschema:"S3 access key ID"`
	SecretAccessKey string `yaml:"secret_access_key,omitempty" json:"secret_access_key,omitempty" jsonschema:"S3 secret access key"`
	UsePathStyle    bool   `yaml:"use_path_style,omitempty" json:"use_path_style,omitempty" jsonschema:"Use path-style S3 URLs"`

	// Registry fields (type: registry)
	Ref      string `yaml:"ref,omitempty" json:"ref,omitempty" jsonschema:"Registry cache ref (e.g. registry:5000/cache)"`
	Insecure bool   `yaml:"insecure,omitempty" json:"insecure,omitempty" jsonschema:"Allow insecure registry connections"`
}

// Layer compression algorithms accepted by registry.compression. An empty
// value keeps the BuildKit default (gzip).
const (
	CompressionGzip = "gzip"
	CompressionZstd = "zstd"
)

// IsDockerHubAddress reports whether addr targets Docker Hub. Accepts the
// three canonical spellings (docker.io, index.docker.io, registry-1.docker.io)
// with or without a trailing repository path. Docker Hub's frontend rejects
// PUTs of pure OCI image indexes with an HTML 400; callers use this to decide
// whether to emit Docker-scheme media types instead.
func IsDockerHubAddress(addr string) bool {
	host := addr
	if i := strings.Index(addr, "/"); i >= 0 {
		host = addr[:i]
	}
	switch host {
	case "docker.io", "index.docker.io", "registry-1.docker.io":
		return true
	}
	return false
}

// ZstdDegradedWarning is the log message for a registry.compression "zstd"
// setting that resolves to Docker-scheme media types: zstd layers exist only
// in the OCI media-type scheme, so the build degrades to gzip.
const ZstdDegradedWarning = "registry.compression \"zstd\" is ignored: the registry resolves to Docker-scheme media types, so layers push as gzip"

// ZstdDegradedHint is the fix hint logged with ZstdDegradedWarning.
const ZstdDegradedHint = "set docker_media_types: false for OCI media types, or keep gzip"

// EffectiveCompression validates and normalizes the compression setting
// against the registry address (the caller passes the effective address,
// which may come from the environment rather than this config) and the
// Docker-media-types override. "gzip" and empty normalize to empty
// (BuildKit's gzip default). zstd requires OCI media types because the
// Docker image spec defines gzip layers only:
//   - an explicit docker_media_types: true is an error
//   - the Docker Hub auto-detect case (override unset, Docker Hub address)
//     degrades to gzip; the degraded return tells the caller to warn
func (c *RegistryConfig) EffectiveCompression(address string) (compression string, degraded bool, err error) {
	switch c.Compression {
	case "", CompressionGzip:
		return "", false, nil
	case CompressionZstd:
		if c.DockerMediaTypes != nil {
			if *c.DockerMediaTypes {
				return "", false, fmt.Errorf("registry.compression \"zstd\" requires OCI media types: Docker-scheme media types define gzip layers only. Remove docker_media_types or point compression=zstd at an OCI registry")
			}
			return CompressionZstd, false, nil
		}
		if IsDockerHubAddress(address) {
			return "", true, nil
		}
		return CompressionZstd, false, nil
	default:
		return "", false, fmt.Errorf("unknown registry.compression %q (supported: gzip, zstd)", c.Compression)
	}
}

// RegistryConfig holds the container registry connection settings.
type RegistryConfig struct {
	Address string `yaml:"address" json:"address" jsonschema:"Container registry address"`
	// DockerMediaTypes forces Docker-scheme media types for image manifests
	// and the multi-arch manifest list instead of OCI. Unset (nil) enables
	// auto-detect: Docker Hub addresses (docker.io / index.docker.io /
	// registry-1.docker.io) default to Docker-scheme; everything else stays
	// OCI. Set explicitly for Docker Hub mirrors or proxies that need the
	// same handling.
	DockerMediaTypes *bool `yaml:"docker_media_types,omitempty" json:"docker_media_types,omitempty" jsonschema:"Force Docker-scheme media types. Omit for auto-detect (Docker Hub auto-enables)."`
	// Compression selects the layer compression algorithm for pushed images:
	// gzip (default) or zstd. zstd produces smaller images that pull faster,
	// but only consumers that support zstd layers can pull them: containerd,
	// CRI-O, Podman, Kubernetes, or Docker Engine with the containerd image
	// store. Docker Engine with the legacy image store rejects zstd layers.
	// zstd requires OCI media types and is rejected for Docker-scheme
	// registries such as Docker Hub.
	Compression string `yaml:"compression,omitempty" json:"compression,omitempty" jsonschema:"Layer compression for pushed images (gzip, zstd). Omit for gzip. zstd needs consumers that support zstd layers (containerd, CRI-O, Podman, Kubernetes, or Docker Engine with the containerd image store); the legacy Docker image store cannot pull zstd layers."`
}

// LabelsConfig holds project-level OCI image label values applied to every
// built image. Url and Documentation support %image% and %tag% placeholders.
// Custom carries arbitrary user-defined labels; keys colliding with the
// standard fields above or with auto-derived OCI labels are ignored.
type LabelsConfig struct {
	Vendor        string            `yaml:"vendor,omitempty" json:"vendor,omitempty" jsonschema:"Vendor name applied as org.opencontainers.image.vendor"`
	Authors       string            `yaml:"authors,omitempty" json:"authors,omitempty" jsonschema:"Authors applied as org.opencontainers.image.authors"`
	Url           string            `yaml:"url,omitempty" json:"url,omitempty" jsonschema:"URL applied as org.opencontainers.image.url. Supports %image% and %tag% placeholders."`
	Documentation string            `yaml:"documentation,omitempty" json:"documentation,omitempty" jsonschema:"Documentation URL applied as org.opencontainers.image.documentation. Supports %image% and %tag% placeholders."`
	Custom        map[string]string `yaml:"custom,omitempty" json:"custom,omitempty" jsonschema:"Arbitrary custom labels applied to every built image. Standard OCI keys are reserved and override these."`
}

// LintConfig configures Dockerfile linting via hadolint. Only plain Dockerfiles
// are linted; Dockerfiles with a templating extension (e.g. Dockerfile.gotpl)
// are skipped because hadolint cannot parse Go-template syntax.
type LintConfig struct {
	Ignored           []string          `yaml:"ignored,omitempty" json:"ignored,omitempty" jsonschema:"Rule IDs to ignore (e.g. DL3000)"`
	TrustedRegistries []string          `yaml:"trusted_registries,omitempty" json:"trusted_registries,omitempty" jsonschema:"Registries hadolint treats as trusted (suppresses DL3026)"`
	LabelSchema       map[string]string `yaml:"label_schema,omitempty" json:"label_schema,omitempty" jsonschema:"Expected LABEL keys and their validation types"`
	StrictLabels      *bool             `yaml:"strict_labels,omitempty" json:"strict_labels,omitempty" jsonschema:"Fail on labels missing from label_schema"`
	FailureThreshold  string            `yaml:"failure_threshold,omitempty" json:"failure_threshold,omitempty" jsonschema:"Lowest severity that causes a non-zero exit (error, warning, info, style, ignore). Defaults to error."`
}

// ProjectReportConfig represents the report configuration for a project.
type ProjectReportConfig struct {
	StyleSheet string `yaml:"styleSheet,omitempty" json:"styleSheet,omitempty"`
}

// DefaultChangeDetectionExclude lists the files that never trigger a build
// when change_detection.exclude is not set.
var DefaultChangeDetectionExclude = []string{
	"renovate.json",
	"renovate.json5",
	".renovaterc",
	".renovaterc.json",
	".github/renovate.json",
	".github/renovate.json5",
	"README.md",
	"CONTRIBUTING.md",
	"mkdocs.yml",
	"styles/**",
	".gitignore",
	".gitattributes",
}

// DefaultChangeDetectionTreatAsGlobal lists the files that rebuild every
// image when change_detection.treat_as_global is not set.
var DefaultChangeDetectionTreatAsGlobal = []string{
	".pre-commit-config.yaml",
	"hive.yml",
	"hive.yaml",
	"container-hive.yml",
	"container-hive.yaml",
}

// ChangeDetectionConfig configures which changed files trigger which image
// builds in merge and pull request pipelines. Patterns are doublestar globs
// relative to the project root. A set list replaces its default.
type ChangeDetectionConfig struct {
	Exclude       []string `yaml:"exclude,omitempty" json:"exclude,omitempty" jsonschema:"Glob patterns of files that never trigger a build. Replaces the default list."`
	TreatAsGlobal []string `yaml:"treat_as_global,omitempty" json:"treat_as_global,omitempty" jsonschema:"Glob patterns of files that rebuild every image. Win over exclude. Replaces the default list."`
}

// ExcludePatterns returns the exclude patterns, or the defaults when unset.
func (c *ChangeDetectionConfig) ExcludePatterns() []string {
	if c == nil || c.Exclude == nil {
		return DefaultChangeDetectionExclude
	}
	return c.Exclude
}

// TreatAsGlobalPatterns returns the treat_as_global patterns, or the defaults
// when unset.
func (c *ChangeDetectionConfig) TreatAsGlobalPatterns() []string {
	if c == nil || c.TreatAsGlobal == nil {
		return DefaultChangeDetectionTreatAsGlobal
	}
	return c.TreatAsGlobal
}

// HiveProjectConfig is the top-level project configuration from hive.yml.
type HiveProjectConfig struct {
	BuildKit        *BuildKitConfig        `yaml:"buildkit,omitempty" json:"buildkit,omitempty" jsonschema:"BuildKit daemon configuration"`
	Cache           *CacheConfig           `yaml:"cache,omitempty" json:"cache,omitempty" jsonschema:"Build cache configuration"`
	Registry        *RegistryConfig        `yaml:"registry,omitempty" json:"registry,omitempty" jsonschema:"Container registry configuration"`
	Platforms       []string               `yaml:"platforms,omitempty" json:"platforms,omitempty" jsonschema:"Default target platforms for all images (e.g. linux/amd64)"`
	TemplateOptions map[string]string      `yaml:"template_options,omitempty" json:"template_options,omitempty" jsonschema:"Custom template variables available via the option function in CI and custom templates"`
	Labels          *LabelsConfig          `yaml:"labels,omitempty" json:"labels,omitempty" jsonschema:"Project-level OCI image labels applied to every built image"`
	Lint            *LintConfig            `yaml:"lint,omitempty" json:"lint,omitempty" jsonschema:"Dockerfile linting configuration (hadolint)"`
	Report          ProjectReportConfig    `yaml:"report,omitempty" json:"report" jsonSchema:"Report customization"`
	ChangeDetection *ChangeDetectionConfig `yaml:"change_detection,omitempty" json:"change_detection,omitempty" jsonschema:"Change detection for merge and pull request pipelines"`

	// CacheDir and VersionCacheTTL configure ContainerHive's own local cache
	// for external version lookups made by tag_ranges. This is distinct
	// from Cache above, which configures the BuildKit build cache.
	CacheDir        string `yaml:"cache_dir,omitempty" json:"cache_dir,omitempty" jsonschema:"Directory for ContainerHive's local caches (tag_ranges external version lookups). Overridden by CONTAINER_HIVE_CACHE_DIR. Defaults to the XDG cache directory. Not the build cache configured by 'cache'."`
	VersionCacheTTL string `yaml:"version_cache_ttl,omitempty" json:"version_cache_ttl,omitempty" jsonschema:"Default TTL for cached tag_ranges external version lookups, as a Go duration (e.g. 6h). Defaults to 1h."`
}
