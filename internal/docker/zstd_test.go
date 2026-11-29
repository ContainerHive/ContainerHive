package docker

import (
	"strings"
	"testing"

	"github.com/docker/docker/api/types/system"
)

func TestZstdSupportedFromInfo(t *testing.T) {
	tests := []struct {
		name         string
		driverStatus [][2]string
		want         bool
	}{
		{
			name:         "containerd image store supports zstd",
			driverStatus: [][2]string{{"driver-type", "io.containerd.snapshotter.v1"}, {"Backing Filesystem", "extfs"}},
			want:         true,
		},
		{
			name:         "legacy graph-driver store does not support zstd",
			driverStatus: [][2]string{{"Backing Filesystem", "extfs"}, {"Supports d_type", "true"}},
			want:         false,
		},
		{
			name:         "empty driver status does not support zstd",
			driverStatus: nil,
			want:         false,
		},
		{
			name:         "different driver-type value does not support zstd",
			driverStatus: [][2]string{{"driver-type", "something.else"}},
			want:         false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := system.Info{DriverStatus: tt.driverStatus}
			if got := zstdSupportedFromInfo(info); got != tt.want {
				t.Errorf("zstdSupportedFromInfo() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckZstdSupportMessage(t *testing.T) {
	// The error must name both the fix options, so a user on a legacy-store
	// daemon can act on it without reading the docs.
	err := checkZstdError()
	if err == nil {
		t.Fatal("expected error for unsupported store")
	}
	for _, want := range []string{"zstd", "containerd image store", "registry.compression"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error message misses %q: %s", want, err)
		}
	}
}

func TestCheckZstdSupport_DaemonUnreachable(t *testing.T) {
	// A daemon that does not answer must not fail the check: the later image
	// operation reports the real problem.
	t.Setenv("DOCKER_HOST", "tcp://127.0.0.1:1")

	client, err := NewClient()
	if err != nil {
		t.Fatal("NewClient failed:", err)
	}
	defer client.Close()

	if err := client.CheckZstdSupport(t.Context()); err != nil {
		t.Errorf("CheckZstdSupport() = %v, want nil for an unreachable daemon", err)
	}
}

func TestCheckZstdSupport_LiveDaemon(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}

	client, err := NewClient()
	if err != nil {
		t.Fatal("NewClient failed:", err)
	}
	defer client.Close()

	info, err := client.docker.Info(t.Context())
	if err != nil {
		t.Skip("no usable Docker daemon:", err)
	}

	err = client.CheckZstdSupport(t.Context())
	if got := err == nil; got != zstdSupportedFromInfo(info) {
		t.Errorf("CheckZstdSupport error presence = %v, want store detection %v", got, zstdSupportedFromInfo(info))
	}
}
