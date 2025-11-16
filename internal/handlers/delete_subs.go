package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/sergeyko17/tt-ef/internal/models"
)

type SubscriptionDeleting interface {
	DeleteSubscription(models.DeleteSub) (*models.StatusSub, error)
}

type DeleteSubscriptionHandler struct {
	service SubscriptionDeleting
}

func NewDeleteSubscriptionHandler(service SubscriptionDeleting) *DeleteSubscriptionHandler {
	return &DeleteSubscriptionHandler{service: service}
}

// @Summary Удаление подписки пользователя
// @Description Удаляет подписку пользователя по названия сервиса и UUID пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param service_name query string true "Название сервиса"
// @Param user_id query string true "UUID пользователя"
// @Success 200 {object} models.StatusSub
// @Failure 400 {object} errorMessage
// @Failure 500 {object} errorMessage
// @Router /delete [delete]
func (h DeleteSubscriptionHandler) DeleteSubscribeHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	subData := models.DeleteSub{
		ServiceName: query.Get("service_name"),
		UserId:      query.Get("user_id"),
	}

	response, err := h.service.DeleteSubscription(subData)
	if err != nil {
		if errors.Is(err, models.ErrInvalidData) {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, models.ErrNotFound) {
			writeError(w, err.Error(), http.StatusNotFound)
			return
		}

		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("JSON encode failed for enpoint %s: %v", r.URL.Path, err)
	}
}
