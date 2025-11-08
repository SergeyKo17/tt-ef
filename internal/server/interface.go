package server

import "github.com/go-chi/chi/v5"

type Routing interface {
	GetRouter() *chi.Mux
}
