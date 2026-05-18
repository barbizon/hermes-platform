package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	dtypes "github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

const DashboardContainerPort = "9119"

const ImageName = "hermes-platform/hermes:latest"

type Client struct {
	cli *client.Client
}

func New() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("docker client: %w", err)
	}
	return &Client{cli: cli}, nil
}

func (c *Client) Close() error { return c.cli.Close() }

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.cli.Ping(ctx)
	return err
}

// EnsureImage builds the Hermes image from the given Dockerfile directory
// if it isn't already present locally.
func (c *Client) EnsureImage(ctx context.Context, dockerfileDir string) error {
	imgs, err := c.cli.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return fmt.Errorf("list images: %w", err)
	}
	for _, img := range imgs {
		for _, t := range img.RepoTags {
			if t == ImageName {
				return nil
			}
		}
	}
	return c.BuildImage(ctx, dockerfileDir, os.Stderr)
}

// BuildImage runs `docker build -t <ImageName> <dockerfileDir>` via the SDK.
// Output is streamed to w.
func (c *Client) BuildImage(ctx context.Context, dockerfileDir string, w io.Writer) error {
	tarStream, err := tarDir(dockerfileDir)
	if err != nil {
		return fmt.Errorf("tar context: %w", err)
	}
	resp, err := c.cli.ImageBuild(ctx, tarStream, dtypes.ImageBuildOptions{
		Tags:       []string{ImageName},
		Remove:     true,
		Dockerfile: "Dockerfile",
	})
	if err != nil {
		return fmt.Errorf("build image: %w", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("read build output: %w", err)
	}
	return nil
}

// CreateAndStart creates a container for an instance with its volume
// bind-mounted at /root/.hermes, binds the dashboard's container port 9119
// to the given explicit hostPort on 127.0.0.1, and starts it. Returns the
// container ID and the actually-bound host port (read back from Docker).
//
// An explicit host port (rather than HostPort: "0") is required so the port
// stays the same across stop/start — Docker reassigns ephemeral ports on
// every container start.
func (c *Client) CreateAndStart(ctx context.Context, name, volumePath string, hostPort int) (string, int, error) {
	if hostPort <= 0 {
		return "", 0, fmt.Errorf("hostPort must be > 0 (got %d)", hostPort)
	}
	dashPort, err := nat.NewPort("tcp", DashboardContainerPort)
	if err != nil {
		return "", 0, fmt.Errorf("nat port: %w", err)
	}

	resp, err := c.cli.ContainerCreate(ctx,
		&container.Config{
			Image: ImageName,
			Tty:   false,
			ExposedPorts: nat.PortSet{
				dashPort: struct{}{},
			},
		},
		&container.HostConfig{
			RestartPolicy: container.RestartPolicy{Name: "unless-stopped"},
			// Init=true → tini as PID 1, reaps zombies from the
			// best-effort gateway child if it exits while dashboard runs.
			Init: boolPtr(true),
			Mounts: []mount.Mount{{
				Type:   mount.TypeBind,
				Source: volumePath,
				Target: "/root/.hermes",
			}},
			PortBindings: nat.PortMap{
				dashPort: []nat.PortBinding{{
					HostIP:   "127.0.0.1",
					HostPort: strconv.Itoa(hostPort),
				}},
			},
		},
		nil, nil, name,
	)
	if err != nil {
		return "", 0, fmt.Errorf("container create: %w", err)
	}
	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return resp.ID, 0, fmt.Errorf("container start: %w", err)
	}

	actual, err := c.dashboardHostPort(ctx, resp.ID)
	if err != nil {
		return resp.ID, 0, fmt.Errorf("inspect dashboard port: %w", err)
	}
	return resp.ID, actual, nil
}

// dashboardHostPort inspects the container to find the 127.0.0.1 host port
// Docker assigned to the dashboard's container port 9119/tcp.
func (c *Client) dashboardHostPort(ctx context.Context, id string) (int, error) {
	insp, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		return 0, err
	}
	dashPort, _ := nat.NewPort("tcp", DashboardContainerPort)
	bindings := insp.NetworkSettings.Ports[dashPort]
	for _, b := range bindings {
		if b.HostPort == "" {
			continue
		}
		p, err := strconv.Atoi(b.HostPort)
		if err == nil {
			return p, nil
		}
	}
	return 0, nil
}

// DashboardPort returns the currently-bound host port for the dashboard,
// or 0 if the container is gone or has no binding.
func (c *Client) DashboardPort(ctx context.Context, id string) (int, error) {
	if id == "" {
		return 0, nil
	}
	insp, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		if client.IsErrNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	dashPort, _ := nat.NewPort("tcp", DashboardContainerPort)
	for _, b := range insp.NetworkSettings.Ports[dashPort] {
		if b.HostPort != "" {
			if p, err := strconv.Atoi(b.HostPort); err == nil {
				return p, nil
			}
		}
	}
	return 0, nil
}

func (c *Client) Start(ctx context.Context, id string) error {
	return c.cli.ContainerStart(ctx, id, container.StartOptions{})
}

func (c *Client) Stop(ctx context.Context, id string) error {
	return c.cli.ContainerStop(ctx, id, container.StopOptions{})
}

func (c *Client) Restart(ctx context.Context, id string) error {
	return c.cli.ContainerRestart(ctx, id, container.StopOptions{})
}

func (c *Client) Remove(ctx context.Context, id string) error {
	return c.cli.ContainerRemove(ctx, id, container.RemoveOptions{Force: true})
}

// Status returns "running", "exited", "created", "" (missing), or the
// underlying state string from Docker.
func (c *Client) Status(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	insp, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		if client.IsErrNotFound(err) {
			return "", nil
		}
		return "", err
	}
	return strings.ToLower(insp.State.Status), nil
}

// Logs returns a streaming reader of container stdout+stderr. Caller
// must close it.
func (c *Client) Logs(ctx context.Context, id string, follow bool, tail string) (io.ReadCloser, error) {
	return c.cli.ContainerLogs(ctx, id, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     follow,
		Tail:       tail,
		Timestamps: true,
	})
}

func boolPtr(b bool) *bool { return &b }

// tarDir creates an in-memory tar of dockerfileDir suitable for ImageBuild.
func tarDir(root string) (io.Reader, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = rel
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return &buf, nil
}
