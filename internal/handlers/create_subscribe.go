package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/sergeyko17/tt-ef/internal/models"
)

type SubscriptionCreator interface {
	CreateSubscription(models.SubscribeRequest) (*models.StatusSub, error)
}

type CreateSubscribtionHandler struct {
	service SubscriptionCreator
}

func NewCreateSubscribeHandler(service SubscriptionCreator) *CreateSubscribtionHandler {
	return &CreateSubscribtionHandler{service: service}
}

// @Summary Создание подписки пользователя
// @Description Создает новой подписки пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param service_name query string true "Название сервиса"
// @Param price query int true "Стоимость подписки"
// @Param user_id query string true "UUID пользователя"
// @Param start_date query string true "Дата начала подписки"
// @Param end_date query string false "Дата завершения подсписки (опционально)"
// @Success 201 {object} models.StatusSub
// @Failure 400 {object} errorMessage
// @Failure 500 {object} errorMessage
// @Router /create [post]
func (h *CreateSubscribtionHandler) CreateSubscribeHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var subscribe models.SubscribeRequest
	if err := json.NewDecoder(r.Body).Decode(&subscribe); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, err := h.service.CreateSubscription(subscribe)
	if err != nil {
		if errors.Is(err, models.ErrInvalidData) {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}

		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("JSON encode failed for enpoint %s: %v", r.URL.Path, err)
	}
}
