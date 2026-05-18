package api

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/ilia/hermes-platform/internal/docker"
	"github.com/ilia/hermes-platform/internal/instance"
)

type Server struct {
	mgr    *instance.Manager
	docker *docker.Client
	router chi.Router
}

func NewServer(mgr *instance.Manager, d *docker.Client) *Server {
	s := &Server{mgr: mgr, docker: d}
	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(corsAllowLocalhost)

	r.Route("/api/instances", func(r chi.Router) {
		r.Get("/", s.listInstances)
		r.Post("/", s.createInstance)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", s.getInstance)
			r.Patch("/", s.updateInstance)
			r.Delete("/", s.deleteInstance)
			r.Post("/start", s.startInstance)
			r.Post("/stop", s.stopInstance)
			r.Post("/restart", s.restartInstance)
			r.Post("/recreate", s.recreateInstance)
			r.Get("/logs/ws", s.logsWS)
		})
	})

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	s.router = r
	return s
}

func (s *Server) Handler() http.Handler { return s.router }

// corsAllowLocalhost lets the Vite dev server (5174) talk to the API.
func corsAllowLocalhost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func logErr(action string, err error) {
	if err != nil {
		log.Printf("api: %s: %v", action, err)
	}
}
