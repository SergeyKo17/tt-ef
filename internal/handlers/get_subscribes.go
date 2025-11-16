package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/sergeyko17/tt-ef/internal/models"
)

type GettingSubscribes interface {
	GetSubscription(models.UserId) (*models.SubsListResponse, error)
}

type GetSubscribes struct {
	repo GettingSubscribes
}

func NewGetSubscribesHandler(repo GettingSubscribes) GetSubscribes {
	return GetSubscribes{repo: repo}
}

// @Summary Получение списка подписок пользователя
// @Description Получиние списка всех подписок пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string true "UUID пользователя"
// @Success 200 {array} models.SubscribeResponse
// @Failure 400 {object} errorMessage
// @Failure 404 {object} errorMessage
// @Failure 500 {object} errorMessage
// @Router /subscribes [get]
func (h GetSubscribes) GetSubscribesHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	userId := models.UserId{
		UserId: query.Get("user_id"),
	}

	response, err := h.repo.GetSubscription(userId)
	if err != nil {
		if errors.Is(err, models.ErrInvalidData) {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(response.List) == 0 {
		writeError(w, models.ErrNotFound.Error(), http.StatusNotFound)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("JSON encode failed for enpoint %s: %v", r.URL.Path, err)
	}
}
