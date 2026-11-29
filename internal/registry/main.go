package registry

import (
	"context"
	"fmt"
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

// validateCompression checks a registry.compression config value against the
// resolved Docker-media-types setting. It returns the normalized value:
// "gzip" and empty both map to empty (BuildKit's gzip default). zstd requires
// OCI media types because the Docker image spec defines gzip layers only;
// BuildKit rejects the combination ("compression=zstd" conflicts with
// "oci-mediatypes=false").
func validateCompression(compression string, dockerMediaTypes bool) (string, error) {
	switch compression {
	case "", model.CompressionGzip:
		return "", nil
	case model.CompressionZstd:
		if dockerMediaTypes {
			return "", fmt.Errorf("registry.compression \"zstd\" requires OCI media types: Docker-scheme media types define gzip layers only. Remove docker_media_types or point compression=zstd at an OCI registry")
		}
		return model.CompressionZstd, nil
	default:
		return "", fmt.Errorf("unknown registry.compression %q (supported: gzip, zstd)", compression)
	}
}
