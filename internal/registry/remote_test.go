package registry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/ContainerHive/ContainerHive/pkg/model"
)

func TestRemoteRegistry(t *testing.T) {
	t.Run("returns configured address", func(t *testing.T) {
		reg := NewRemoteRegistry("docker.io/myorg")
		if reg.Address() != "docker.io/myorg" {
			t.Errorf("expected docker.io/myorg, got %s", reg.Address())
		}
	})

	t.Run("is not local", func(t *testing.T) {
		reg := NewRemoteRegistry("docker.io/myorg")
		if reg.IsLocal() {
			t.Error("expected IsLocal() to be false")
		}
	})

	t.Run("start and stop are no-ops", func(t *testing.T) {
		reg := NewRemoteRegistry("docker.io/myorg")
		if err := reg.Start(t.Context()); err != nil {
			t.Fatalf("unexpected error from Start: %v", err)
		}
		if err := reg.Stop(t.Context()); err != nil {
			t.Fatalf("unexpected error from Stop: %v", err)
		}
	})
}

func TestRemoteRegistry_Push(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping remote push integration test")
	}

	t.Run("pushes OCI tar to remote registry", func(t *testing.T) {
		zot := NewZotRegistry("")
		if err := zot.Start(t.Context()); err != nil {
			t.Fatalf("failed to start zot: %v", err)
		}
		t.Cleanup(func() { zot.Stop(t.Context()) })

		reg := NewRemoteRegistry(zot.Address())
		tarPath := buildOCITar(t)

		if err := reg.Push(t.Context(), "myapp", "v1.0.0", tarPath); err != nil {
			t.Fatalf("push failed: %v", err)
		}

		resp, err := http.Get(fmt.Sprintf("http://%s/v2/_catalog", zot.Address()))
		if err != nil {
			t.Fatalf("catalog request failed: %v", err)
		}
		defer resp.Body.Close()

		var catalog struct {
			Repositories []string `json:"repositories"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&catalog); err != nil {
			t.Fatalf("failed to decode catalog: %v", err)
		}

		found := false
		for _, repo := range catalog.Repositories {
			if repo == "myapp" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected 'myapp' in catalog, got %v", catalog.Repositories)
		}
	})

	t.Run("fails with invalid tar path", func(t *testing.T) {
		reg := NewRemoteRegistry("localhost:9999")
		err := reg.Push(t.Context(), "myapp", "v1.0.0", "/nonexistent/image.tar")
		if err == nil {
			t.Error("expected error for nonexistent tar path")
		}
	})
}

func TestNewRegistry_CI(t *testing.T) {
	t.Run("uses hive.yml registry address in CI", func(t *testing.T) {
		t.Setenv("CI", "true")
		t.Setenv("CONTAINER_HIVE_REGISTRY", "")
		reg, err := NewRegistry("", &model.RegistryConfig{Address: "registry.example.com"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if reg.IsLocal() {
			t.Error("expected remote registry in CI mode")
		}
		if reg.Address() != "registry.example.com" {
			t.Errorf("expected registry.example.com, got %s", reg.Address())
		}
	})

	t.Run("CONTAINER_HIVE_REGISTRY env var takes precedence over hive.yml", func(t *testing.T) {
		t.Setenv("CI", "true")
		t.Setenv("CONTAINER_HIVE_REGISTRY", "ghcr.io/myorg")
		reg, err := NewRegistry("", &model.RegistryConfig{Address: "registry.example.com"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if reg.Address() != "ghcr.io/myorg" {
			t.Errorf("expected ghcr.io/myorg, got %s", reg.Address())
		}
	})

	t.Run("errors when CI is set but no registry configured", func(t *testing.T) {
		t.Setenv("CI", "true")
		t.Setenv("CONTAINER_HIVE_REGISTRY", "")
		_, err := NewRegistry("", nil)
		if err == nil {
			t.Error("expected error when no registry is configured in CI")
		}
	})

	t.Run("returns zot registry when CI is not set", func(t *testing.T) {
		t.Setenv("CI", "")
		reg, err := NewRegistry("", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reg.IsLocal() {
			t.Error("expected local (zot) registry when CI not set")
		}
	})
}

func TestNewRegistry_Compression(t *testing.T) {
	tests := []struct {
		name        string
		address     string
		compression string
		dockerMedia *bool
		want        string
		wantErr     bool
	}{
		{
			name:        "unset keeps gzip default",
			address:     "registry.example.com",
			compression: "",
			want:        "",
		},
		{
			name:        "explicit gzip normalizes to empty",
			address:     "registry.example.com",
			compression: model.CompressionGzip,
			want:        "",
		},
		{
			name:        "zstd on OCI registry",
			address:     "registry.example.com",
			compression: model.CompressionZstd,
			want:        model.CompressionZstd,
		},
		{
			name:        "zstd on Docker Hub auto-detect degrades to gzip",
			address:     "docker.io/myorg",
			compression: model.CompressionZstd,
			want:        "",
		},
		{
			name:        "zstd with explicit docker media types errors",
			address:     "registry.example.com",
			compression: model.CompressionZstd,
			dockerMedia: boolPtr(true),
			wantErr:     true,
		},
		{
			name:        "zstd with explicit OCI media types",
			address:     "docker.io/myorg",
			compression: model.CompressionZstd,
			dockerMedia: boolPtr(false),
			want:        model.CompressionZstd,
		},
		{
			name:        "unknown value errors",
			address:     "registry.example.com",
			compression: "brotli",
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CI", "true")
			t.Setenv("CONTAINER_HIVE_REGISTRY", tt.address)
			cfg := &model.RegistryConfig{Compression: tt.compression}
			if tt.dockerMedia != nil {
				cfg.DockerMediaTypes = tt.dockerMedia
			}
			reg, err := NewRegistry("", cfg)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got registry with compression %q", reg.Compression())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := reg.Compression(); got != tt.want {
				t.Errorf("Compression() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("local zot registry accepts zstd", func(t *testing.T) {
		t.Setenv("CI", "")
		reg, err := NewRegistry("", &model.RegistryConfig{Compression: model.CompressionZstd})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := reg.Compression(); got != model.CompressionZstd {
			t.Errorf("Compression() = %q, want %q", got, model.CompressionZstd)
		}
	})

	t.Run("local zot registry rejects unknown compression", func(t *testing.T) {
		t.Setenv("CI", "")
		_, err := NewRegistry("", &model.RegistryConfig{Compression: "brotli"})
		if err == nil {
			t.Error("expected error for unknown compression without CI")
		}
	})
}

// boolPtr returns a pointer to b, for the tri-state DockerMediaTypes config.
func boolPtr(b bool) *bool {
	return &b
}

func TestNewRegistry_WarnsOnSilentGzip(t *testing.T) {
	tests := []struct {
		name        string
		address     string
		compression string
		wantWarning bool
	}{
		{
			name:        "zstd on Docker Hub auto-detect warns",
			address:     "docker.io/myorg",
			compression: model.CompressionZstd,
			wantWarning: true,
		},
		{
			name:        "zstd on OCI registry does not warn",
			address:     "ghcr.io/myorg",
			compression: model.CompressionZstd,
			wantWarning: false,
		},
		{
			name:        "gzip on Docker Hub does not warn",
			address:     "docker.io/myorg",
			compression: model.CompressionGzip,
			wantWarning: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			t.Setenv("CI", "true")
			t.Setenv("CONTAINER_HIVE_REGISTRY", tt.address)
			_, err := NewRegistry("", &model.RegistryConfig{Compression: tt.compression})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			warned := strings.Contains(buf.String(), "is ignored")
			if warned != tt.wantWarning {
				t.Errorf("warning logged = %v, want %v (log: %s)", warned, tt.wantWarning, buf.String())
			}
		})
	}
}
