package registry

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/ContainerHive/ContainerHive/pkg/model"
)

// Registry manages an OCI registry for staging local base images.
type Registry interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Address() string
	Push(ctx context.Context, imageName, tag, ociTarPath string) error
	IsLocal() bool
	UseDockerMediaTypes() bool
	// Compression returns the layer compression for pushed images. Empty
	// means the BuildKit default (gzip); "zstd" selects zstd.
	Compression() string
}

// NewRegistry creates a Registry based on the environment.
// In CI (CI env var set), it returns a remote registry passthrough.
// The registry address is resolved with the following precedence:
//  1. CONTAINER_HIVE_REGISTRY env var
//  2. registry.address from hive.yml (passed via registryConfig)
//
// Otherwise, it returns an embedded zot registry for local builds.
// The dataDir parameter sets persistent storage for the local registry;
// if empty, a temporary directory is used.
func NewRegistry(dataDir string, registryConfig *model.RegistryConfig) (Registry, error) {
	if ci := os.Getenv("CI"); ci != "" {
		remoteAddr := os.Getenv("CONTAINER_HIVE_REGISTRY")
		if remoteAddr == "" && registryConfig != nil && registryConfig.Address != "" {
			remoteAddr = registryConfig.Address
		}
		if remoteAddr == "" {
			return nil, fmt.Errorf("CI detected but no registry configured: set CONTAINER_HIVE_REGISTRY env var or registry.address in hive.yml")
		}
		var override *bool
		if registryConfig != nil {
			override = registryConfig.DockerMediaTypes
		}
		reg := NewRemoteRegistryWithMediaTypes(remoteAddr, override)
		if registryConfig != nil {
			if err := reg.setCompression(registryConfig.Compression); err != nil {
				return nil, err
			}
			warnOnSilentGzip(registryConfig.Compression, reg.Compression(), remoteAddr)
		}
		return reg, nil
	}
	zot := NewZotRegistry(dataDir)
	if registryConfig != nil {
		if err := zot.setCompression(registryConfig.Compression); err != nil {
			return nil, err
		}
	}
	return zot, nil
}

// warnOnSilentGzip logs when a requested zstd compression silently degrades
// to gzip. The only path that can degrade is the auto-detected Docker Hub
// case: an explicit docker_media_types: true fails validation instead. The
// warning fires once per registry setup, not per build.
func warnOnSilentGzip(requested, effective, address string) {
	if requested == model.CompressionZstd && effective == "" {
		slog.Warn("registry.compression \"zstd\" is ignored: the registry resolves to Docker-scheme media types, so layers push as gzip",
			"registry", address,
			"hint", "set docker_media_types: false for OCI media types, or keep gzip")
	}
}

// validateCompression checks a registry.compression config value against the
// Docker-media-types setting. It returns the normalized value: "gzip" and
// empty both map to empty (BuildKit's gzip default). zstd requires OCI media
// types because the Docker image spec defines gzip layers only:
//   - an explicit docker_media_types: true is an error
//   - the Docker Hub auto-detect case (override nil, Docker Hub address)
//     degrades to gzip so the caller can warn instead of fail
func validateCompression(compression string, address string, override *bool) (string, error) {
	switch compression {
	case "", model.CompressionGzip:
		return "", nil
	case model.CompressionZstd:
		if override != nil {
			if *override {
				return "", fmt.Errorf("registry.compression \"zstd\" requires OCI media types: Docker-scheme media types define gzip layers only. Remove docker_media_types or point compression=zstd at an OCI registry")
			}
			return model.CompressionZstd, nil
		}
		if IsDockerHubAddress(address) {
			return "", nil
		}
		return model.CompressionZstd, nil
	default:
		return "", fmt.Errorf("unknown registry.compression %q (supported: gzip, zstd)", compression)
	}
}
