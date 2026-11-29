package model

import "testing"

func TestIsDockerHubAddress(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"docker.io", true},
		{"docker.io/timoreymann", true},
		{"index.docker.io", true},
		{"index.docker.io/library", true},
		{"registry-1.docker.io", true},
		{"registry-1.docker.io/timoreymann/ci-go", true},
		{"ghcr.io", false},
		{"ghcr.io/timo-reymann", false},
		{"localhost:5000", false},
		{"127.0.0.1:5000", false},
		{"my-docker.io.example.com", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			if got := IsDockerHubAddress(tt.addr); got != tt.want {
				t.Errorf("IsDockerHubAddress(%q) = %v, want %v", tt.addr, got, tt.want)
			}
		})
	}
}

func TestEffectiveCompression(t *testing.T) {
	tr, fa := true, false
	tests := []struct {
		name        string
		compression string
		address     string
		override    *bool
		want        string
		degraded    bool
		wantErr     bool
	}{
		{name: "unset keeps gzip default", compression: "", address: "registry.example.com", want: ""},
		{name: "gzip normalizes to empty", compression: CompressionGzip, address: "registry.example.com", want: ""},
		{name: "zstd on OCI registry", compression: CompressionZstd, address: "ghcr.io/myorg", want: CompressionZstd},
		{name: "zstd with explicit docker media types errors", compression: CompressionZstd, address: "registry.example.com", override: &tr, wantErr: true},
		{name: "zstd with explicit OCI media types on Docker Hub", compression: CompressionZstd, address: "docker.io/myorg", override: &fa, want: CompressionZstd},
		{name: "zstd on Docker Hub auto-detect degrades", compression: CompressionZstd, address: "docker.io/myorg", want: "", degraded: true},
		{name: "address argument wins over config address", compression: CompressionZstd, address: "registry-1.docker.io", want: "", degraded: true},
		{name: "unknown value errors", compression: "brotli", address: "ghcr.io/myorg", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &RegistryConfig{Address: "ghcr.io/myorg", Compression: tt.compression, DockerMediaTypes: tt.override}
			got, degraded, err := cfg.EffectiveCompression(tt.address)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got compression %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("EffectiveCompression() = %q, want %q", got, tt.want)
			}
			if degraded != tt.degraded {
				t.Errorf("degraded = %v, want %v", degraded, tt.degraded)
			}
		})
	}
}
