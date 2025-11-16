package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	_ "github.com/sergeyko17/tt-ef/docs"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/go-chi/chi/v5"
	service "github.com/sergeyko17/tt-ef/internal/usecase"
)

type errorMessage struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, errString string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(errorMessage{Error: errString}); err != nil {
		log.Println("serialization error: ", err)
	}
}

type Router struct {
	service *service.Services
}

func NewRouter(service *service.Services) *Router {
	return &Router{service: service}
}

// функция которая возвращает готовый апи
func GetRouter(service *service.Services) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/subscribes", func(r chi.Router) {
		r.Get("/", NewGetSubscribesHandler(service).GetSubscribesHandler)
		r.Get("/all", NewGetAllSubscribesHandler(service).GetAllSubscribesHandler)
	})

	r.Post("/create", NewCreateSubscribeHandler(service).CreateSubscribeHandler)
	r.Delete("/delete", NewDeleteSubscriptionHandler(service).DeleteSubscribeHandler)
	r.Put("/update", NewUpdateSubscriptionHandler(service).UpdateSubscribeHandler)

	// Swagger маршрут
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"), // URL для доступа к JSON спецификации
	))

	return r
}
