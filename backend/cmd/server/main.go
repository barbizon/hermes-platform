package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ilia/hermes-platform/internal/api"
	"github.com/ilia/hermes-platform/internal/docker"
	"github.com/ilia/hermes-platform/internal/instance"
	"github.com/ilia/hermes-platform/internal/store"
)

func main() {
	addr := flag.String("addr", ":7878", "HTTP listen address")
	flag.Parse()

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("user home: %v", err)
	}
	root := filepath.Join(home, "Documents", "hermes-platform")
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		log.Fatalf("mkdir data: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "instances"), 0o700); err != nil {
		log.Fatalf("mkdir instances: %v", err)
	}

	st, err := store.Open(filepath.Join(dataDir, "platform.db"))
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	dcli, err := docker.New()
	if err != nil {
		log.Fatalf("docker client: %v", err)
	}
	defer dcli.Close()

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := dcli.Ping(pingCtx); err != nil {
		cancel()
		log.Fatalf("docker not reachable (is Docker Desktop running?): %v", err)
	}
	cancel()

	// Locate the Hermes image build context. cmd/server is run from the
	// repo, so the Dockerfile lives at ../../hermes-image relative to the
	// binary's source dir.
	dockerfileDir := findDockerfileDir()
	log.Printf("ensuring Hermes image (%s) — first run takes a few minutes...", docker.ImageName)
	buildCtx, cancelB := context.WithTimeout(context.Background(), 15*time.Minute)
	if err := dcli.EnsureImage(buildCtx, dockerfileDir); err != nil {
		cancelB()
		log.Fatalf("ensure image: %v", err)
	}
	cancelB()
	log.Printf("Hermes image ready")

	mgr := instance.NewManager(root, st, dcli)
	srv := api.NewServer(mgr, dcli)

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on http://localhost%s", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Printf("shutting down")
	shutCtx, cancelS := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelS()
	_ = httpSrv.Shutdown(shutCtx)
}

// findDockerfileDir walks up from the current working directory looking
// for backend/hermes-image/Dockerfile. Works whether you run from the
// repo root or from backend/.
func findDockerfileDir() string {
	candidates := []string{
		"backend/hermes-image",
		"hermes-image",
		"../hermes-image",
		"../../backend/hermes-image",
	}
	for _, c := range candidates {
		abs, _ := filepath.Abs(c)
		if _, err := os.Stat(filepath.Join(abs, "Dockerfile")); err == nil {
			return abs
		}
	}
	// Fallback: the canonical path relative to this source file.
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Documents", "hermes-platform-app", "backend", "hermes-image")
}
