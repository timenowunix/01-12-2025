package http

import (
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
)

func NewRouter(h *Handlers) http.Handler {
	r := chi.NewRouter()

	// middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// endpoints
	r.Post("/links", h.CreateLinks)
	r.Post("/links/report", h.LinksReport)

	return r
}
