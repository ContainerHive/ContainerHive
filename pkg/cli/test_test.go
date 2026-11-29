package cli

import (
	"testing"

	"github.com/ContainerHive/ContainerHive/pkg/model"
)

func TestBuildsZstdLayers(t *testing.T) {
	boolPtr := func(b bool) *bool { return &b }

	tests := []struct {
		name    string
		ci      string
		envAddr string
		config  *model.RegistryConfig
		want    bool
		wantErr bool
	}{
		{name: "no registry config", config: nil, want: false},
		{name: "gzip default", config: &model.RegistryConfig{Address: "ghcr.io/org"}, want: false},
		{name: "zstd on OCI registry", config: &model.RegistryConfig{Address: "ghcr.io/org", Compression: model.CompressionZstd}, want: true},
		{name: "zstd degrades on Docker Hub", config: &model.RegistryConfig{Address: "docker.io/org", Compression: model.CompressionZstd}, want: false},
		{name: "zstd on Docker Hub with OCI media types", config: &model.RegistryConfig{Address: "docker.io/org", Compression: model.CompressionZstd, DockerMediaTypes: boolPtr(false)}, want: true},
		{name: "zstd with docker media types errors", config: &model.RegistryConfig{Address: "ghcr.io/org", Compression: model.CompressionZstd, DockerMediaTypes: boolPtr(true)}, wantErr: true},
		{name: "unknown compression errors", config: &model.RegistryConfig{Compression: "brotli"}, wantErr: true},
		{name: "CI env address overrides config", ci: "true", envAddr: "docker.io/org", config: &model.RegistryConfig{Address: "ghcr.io/org", Compression: model.CompressionZstd}, want: false},
		{name: "env address ignored outside CI", envAddr: "docker.io/org", config: &model.RegistryConfig{Address: "ghcr.io/org", Compression: model.CompressionZstd}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CI", tt.ci)
			t.Setenv("CONTAINER_HIVE_REGISTRY", tt.envAddr)

			got, err := buildsZstdLayers(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("buildsZstdLayers() = %v, want %v", got, tt.want)
			}
		})
	}
}
