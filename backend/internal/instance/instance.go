package instance

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ilia/hermes-platform/internal/docker"
	"github.com/ilia/hermes-platform/internal/store"
)

// Manager owns the on-disk volume layout and Docker lifecycle for instances.
// All state changes go through Manager so the DB, filesystem, and Docker
// state stay consistent.
type Manager struct {
	root   string // e.g. ~/Documents/hermes-platform
	store  *store.Store
	docker *docker.Client
}

func NewManager(root string, st *store.Store, d *docker.Client) *Manager {
	return &Manager{root: root, store: st, docker: d}
}

func (m *Manager) volumeDir(id string) string {
	return filepath.Join(m.root, "instances", id)
}

func (m *Manager) containerName(id string) string {
	return "hermes-platform-" + id
}

// Stable host ports for the per-instance dashboard. Range chosen to avoid
// common dev-server defaults (3000s, 5000s, 8000s) and the Vite/back-end
// ports we use ourselves (5174, 7878).
const (
	chatPortBase = 9120
	chatPortMax  = 9499
)

// allocateChatPort returns a host port in [chatPortBase, chatPortMax] that
// isn't already used by another instance in the DB.
func (m *Manager) allocateChatPort() (int, error) {
	used, err := m.store.UsedChatPorts()
	if err != nil {
		return 0, fmt.Errorf("list used ports: %w", err)
	}
	taken := make(map[int]bool, len(used))
	for _, p := range used {
		taken[p] = true
	}
	for p := chatPortBase; p <= chatPortMax; p++ {
		if !taken[p] {
			return p, nil
		}
	}
	return 0, fmt.Errorf("no free chat port in range %d-%d", chatPortBase, chatPortMax)
}

// Detail is what the API returns when the UI asks for a single instance.
type Detail struct {
	store.Instance
	Env    EnvVars `json:"env"`
	Config Config  `json:"config"`
	Status string  `json:"status"` // running / exited / created / "" (no container)
}

type CreateInput struct {
	Name   string  `json:"name"`
	Env    EnvVars `json:"env"`
	Config Config  `json:"config"`
}

var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func (m *Manager) Create(ctx context.Context, in CreateInput) (store.Instance, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return store.Instance{}, fmt.Errorf("name is required")
	}
	id := slugify(in.Name) + "-" + shortRandom(4)

	volDir := m.volumeDir(id)
	if err := os.MkdirAll(filepath.Join(volDir, "skills"), 0o700); err != nil {
		return store.Instance{}, fmt.Errorf("create volume dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(volDir, "memories"), 0o700); err != nil {
		return store.Instance{}, fmt.Errorf("create memories dir: %w", err)
	}
	if err := RenderEnv(filepath.Join(volDir, ".env"), in.Env); err != nil {
		return store.Instance{}, fmt.Errorf("write .env: %w", err)
	}
	if err := RenderConfig(filepath.Join(volDir, "config.yaml"), in.Config); err != nil {
		return store.Instance{}, fmt.Errorf("write config.yaml: %w", err)
	}

	if in.Config.CopyHostAuth {
		if err := copyHostAuth(volDir); err != nil {
			// Non-fatal: instance still works for API-key-only auth.
			log.Printf("warn: could not copy host auth.json: %v", err)
		}
	}

	port, err := m.allocateChatPort()
	if err != nil {
		return store.Instance{}, err
	}

	now := time.Now().UTC()
	rec := store.Instance{
		ID:          id,
		Name:        in.Name,
		ContainerID: "",
		ChatPort:    port,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := m.store.Insert(rec); err != nil {
		return rec, fmt.Errorf("insert instance: %w", err)
	}

	cid, actualPort, err := m.docker.CreateAndStart(ctx, m.containerName(id), volDir, port)
	if err != nil {
		// Persist whatever container id / port we got so the user can inspect/retry.
		if cid != "" {
			_ = m.store.UpdateContainerID(id, cid, actualPort)
			rec.ContainerID = cid
			rec.ChatPort = actualPort
		}
		return rec, fmt.Errorf("start container: %w", err)
	}
	if err := m.store.UpdateContainerID(id, cid, actualPort); err != nil {
		return rec, err
	}
	rec.ContainerID = cid
	rec.ChatPort = actualPort
	return rec, nil
}

func (m *Manager) List() ([]store.Instance, error) {
	return m.store.List()
}

func (m *Manager) Get(ctx context.Context, id string) (Detail, error) {
	rec, err := m.store.Get(id)
	if err != nil {
		return Detail{}, err
	}
	env, err := ParseEnv(filepath.Join(m.volumeDir(id), ".env"))
	if err != nil {
		return Detail{}, fmt.Errorf("read .env: %w", err)
	}
	cfg, err := ParseConfig(filepath.Join(m.volumeDir(id), "config.yaml"))
	if err != nil {
		return Detail{}, fmt.Errorf("read config.yaml: %w", err)
	}
	status, err := m.docker.Status(ctx, rec.ContainerID)
	if err != nil {
		return Detail{}, fmt.Errorf("inspect: %w", err)
	}

	// Self-heal: containers created before the stable-port fix can have a
	// chat_port in the DB that no longer matches the Docker-assigned port
	// (Docker reallocates ephemeral HostPort=0 bindings on every start).
	// If the live binding differs from the DB, update the DB so the UI
	// link points at the right place. Only does this for running containers
	// — a stopped container has no live port to inspect.
	if rec.ContainerID != "" {
		if livePort, _ := m.docker.DashboardPort(ctx, rec.ContainerID); livePort > 0 && livePort != rec.ChatPort {
			if err := m.store.UpdateContainerID(id, rec.ContainerID, livePort); err == nil {
				rec.ChatPort = livePort
			}
		}
	}

	return Detail{Instance: rec, Env: env, Config: cfg, Status: status}, nil
}

type UpdateInput struct {
	Name   *string  `json:"name,omitempty"`
	Env    *EnvVars `json:"env,omitempty"`
	Config *Config  `json:"config,omitempty"`
}

func (m *Manager) Update(ctx context.Context, id string, in UpdateInput) error {
	if _, err := m.store.Get(id); err != nil {
		return err
	}
	if in.Name != nil {
		if err := m.store.UpdateName(id, *in.Name); err != nil {
			return err
		}
	}
	if in.Env != nil {
		if err := RenderEnv(filepath.Join(m.volumeDir(id), ".env"), *in.Env); err != nil {
			return err
		}
	}
	if in.Config != nil {
		if err := RenderConfig(filepath.Join(m.volumeDir(id), "config.yaml"), *in.Config); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) Start(ctx context.Context, id string) error {
	rec, err := m.store.Get(id)
	if err != nil {
		return err
	}
	if rec.ContainerID == "" {
		port := rec.ChatPort
		if port == 0 {
			port, err = m.allocateChatPort()
			if err != nil {
				return err
			}
		}
		cid, actual, err := m.docker.CreateAndStart(ctx, m.containerName(id), m.volumeDir(id), port)
		if err != nil {
			if cid != "" {
				_ = m.store.UpdateContainerID(id, cid, actual)
			}
			return err
		}
		return m.store.UpdateContainerID(id, cid, actual)
	}
	return m.docker.Start(ctx, rec.ContainerID)
}

func (m *Manager) Stop(ctx context.Context, id string) error {
	rec, err := m.store.Get(id)
	if err != nil {
		return err
	}
	if rec.ContainerID == "" {
		return nil
	}
	return m.docker.Stop(ctx, rec.ContainerID)
}

func (m *Manager) Restart(ctx context.Context, id string) error {
	rec, err := m.store.Get(id)
	if err != nil {
		return err
	}
	if rec.ContainerID == "" {
		return m.Start(ctx, id)
	}
	return m.docker.Restart(ctx, rec.ContainerID)
}

// Recreate removes the existing container (preserving the volume) and starts
// a fresh one. Useful after an image upgrade that changes the entrypoint,
// port mappings, or other settings that can't be applied to an existing
// container.
func (m *Manager) Recreate(ctx context.Context, id string) error {
	rec, err := m.store.Get(id)
	if err != nil {
		return err
	}
	if rec.ContainerID != "" {
		_ = m.docker.Remove(ctx, rec.ContainerID)
	}
	// Reuse the existing stable port so links/bookmarks keep working.
	port := rec.ChatPort
	if port == 0 {
		port, err = m.allocateChatPort()
		if err != nil {
			return err
		}
	}
	cid, actual, err := m.docker.CreateAndStart(ctx, m.containerName(id), m.volumeDir(id), port)
	if err != nil {
		if cid != "" {
			_ = m.store.UpdateContainerID(id, cid, actual)
		}
		return err
	}
	return m.store.UpdateContainerID(id, cid, actual)
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	rec, err := m.store.Get(id)
	if err != nil {
		return err
	}
	if rec.ContainerID != "" {
		_ = m.docker.Remove(ctx, rec.ContainerID)
	}
	if err := os.RemoveAll(m.volumeDir(id)); err != nil {
		return fmt.Errorf("remove volume: %w", err)
	}
	return m.store.Delete(id)
}

func (m *Manager) ContainerID(id string) (string, error) {
	rec, err := m.store.Get(id)
	if err != nil {
		return "", err
	}
	return rec.ContainerID, nil
}

// copyHostAuth copies ~/.hermes/auth.json from the host into the instance
// volume so OAuth-based providers (openai-codex, nous, gemini-cli, etc.)
// work inside the container without re-logging in. Safe to call when the
// host file doesn't exist — it just returns nil in that case.
func copyHostAuth(volDir string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	src := filepath.Join(home, ".hermes", "auth.json")
	srcF, err := os.Open(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer srcF.Close()

	dstPath := filepath.Join(volDir, "auth.json")
	dstF, err := os.OpenFile(dstPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer dstF.Close()
	_, err = io.Copy(dstF, srcF)
	return err
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = slugRe.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if s == "" {
		return "instance"
	}
	if len(s) > 32 {
		s = s[:32]
	}
	return s
}

func shortRandom(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
