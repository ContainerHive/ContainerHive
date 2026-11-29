package registry

import "testing"

func TestResolveDockerMediaTypes(t *testing.T) {
	tr, fa := true, false
	tests := []struct {
		name     string
		address  string
		override *bool
		want     bool
	}{
		{"auto: docker hub", "docker.io/foo", nil, true},
		{"auto: ghcr", "ghcr.io/foo", nil, false},
		{"override true beats non-hub", "ghcr.io/foo", &tr, true},
		{"override false beats hub", "docker.io/foo", &fa, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveDockerMediaTypes(tt.address, tt.override); got != tt.want {
				t.Errorf("resolveDockerMediaTypes(%q, %v) = %v, want %v", tt.address, tt.override, got, tt.want)
			}
		})
	}
}
