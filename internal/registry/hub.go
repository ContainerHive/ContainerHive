package registry

import "github.com/ContainerHive/ContainerHive/pkg/model"

// resolveDockerMediaTypes applies the override-before-auto-detect rule shared
// by every Registry implementation: an explicit config value always wins;
// otherwise fall back to address-based Docker Hub detection.
func resolveDockerMediaTypes(address string, override *bool) bool {
	if override != nil {
		return *override
	}
	return model.IsDockerHubAddress(address)
}
