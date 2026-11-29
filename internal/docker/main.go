package docker

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ContainerHive/ContainerHive/internal/ocistore"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/system"
	dockerClient "github.com/docker/docker/client"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/daemon"
)

// Client wraps the Docker client library for image operations.
type Client struct {
	docker *dockerClient.Client
}

// Close releases the underlying Docker client connection.
func (c *Client) Close() error {
	return c.docker.Close()
}

// NewClient creates a new Docker client configured from environment variables.
func NewClient() (*Client, error) {
	docker, err := dockerClient.NewClientWithOpts(dockerClient.FromEnv, dockerClient.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return &Client{
		docker,
	}, nil
}

// HasImage checks whether the Docker daemon already has the given image.
func (c *Client) HasImage(ctx context.Context, imageRef string) bool {
	_, _, err := c.docker.ImageInspectWithRaw(ctx, imageRef)
	return err == nil
}

// containerdSnapshotterType is the driver-type value the daemon reports in
// its DriverStatus when the containerd image store is active.
const containerdSnapshotterType = "io.containerd.snapshotter.v1"

// zstdSupportedFromInfo reports whether a daemon with this info can store
// zstd layers. Only the containerd image store accepts zstd; the legacy
// graph-driver store rejects zstd layers on load and pull.
func zstdSupportedFromInfo(info system.Info) bool {
	for _, pair := range info.DriverStatus {
		if pair[0] == "driver-type" && pair[1] == containerdSnapshotterType {
			return true
		}
	}
	return false
}

// CheckZstdSupport verifies that the local Docker daemon can store zstd
// layers. It returns an error that names the fix when the daemon uses the
// legacy image store. A daemon that does not answer the info call returns
// no error, so the later image operation reports the real problem.
func (c *Client) CheckZstdSupport(ctx context.Context) error {
	info, err := c.docker.Info(ctx)
	if err != nil {
		return nil
	}
	if zstdSupportedFromInfo(info) {
		return nil
	}
	return checkZstdError()
}

// checkZstdError returns the error for daemons that cannot store zstd layers.
func checkZstdError() error {
	return fmt.Errorf("this Docker daemon uses the legacy image store, which cannot store zstd layers: enable the containerd image store (\"features\": {\"containerd-snapshotter\": true} in daemon.json) or set registry.compression to gzip")
}

// PullImage pulls an image from a remote registry into the local Docker daemon.
func (c *Client) PullImage(ctx context.Context, imageRef string) (string, error) {
	auth, err := registryAuthFor(imageRef)
	if err != nil {
		return "", errors.Join(errors.New("failed to resolve registry credentials"), err)
	}
	rc, err := c.docker.ImagePull(ctx, imageRef, image.PullOptions{RegistryAuth: auth})
	if err != nil {
		return "", errors.Join(errors.New("failed to pull image"), err)
	}
	defer rc.Close()
	if _, err := io.Copy(io.Discard, rc); err != nil {
		return "", errors.Join(errors.New("failed to complete image pull"), err)
	}
	return imageRef, nil
}

// LoadImageFromTar loads an OCI image from a tar archive into the local Docker daemon.
func (c *Client) LoadImageFromTar(ctx context.Context, tarPath string) (string, error) {
	ociImage, err := ocistore.ImageFromTar(tarPath)
	if err != nil {
		return "", err
	}
	defer ociImage.Cleanup()

	imageName := ociImage.Annotations["io.containerd.image.name"]
	if imageName == "" {
		return "", errors.New("no image name annotation in OCI index")
	}

	tag, err := name.NewTag(imageName)
	if err != nil {
		return "", errors.Join(errors.New("invalid image name"), err)
	}

	if _, err := daemon.Write(tag, ociImage.Image, daemon.WithContext(ctx)); err != nil {
		return "", errors.Join(errors.New("failed to load image into Docker"), err)
	}

	return imageName, nil
}
