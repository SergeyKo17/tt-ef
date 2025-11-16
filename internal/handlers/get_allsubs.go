package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/sergeyko17/tt-ef/internal/models"
)

type GettingAllSubscribes interface {
	GetSubscriptionsAmount(*models.AmountSubscriptions) (*models.AmountSubscriptions, error)
}

type GetAllSubscribes struct {
	service GettingAllSubscribes
}

func NewGetAllSubscribesHandler(service GettingAllSubscribes) *GetAllSubscribes {
	return &GetAllSubscribes{service: service}
}

// @Summary Подсчет стоимости подписок
// @Description Возвращает стоимость всех подписок за указанный период с возможностью выборки по пользователю и сервису
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param service_name query string false "Название сервиса"
// @Param user_id query string false "UUID пользователя"
// @Param start_date query string true "Дата начала подписки"
// @Param end_date query string true "Дата завершения подсписки (опционально)"
// @Success 200 {object} models.AmountSubscriptions
// @Failure 400 {object} errorMessage
// @Failure 500 {object} errorMessage
// @Router /subscribes/all [get]
func (h GetAllSubscribes) GetAllSubscribesHandler(w http.ResponseWriter, r *http.Request) {
	var amountRequest models.AmountSubscriptions

	query := r.URL.Query()

	amountRequest = models.AmountSubscriptions{
		ServiceName: query.Get("service_name"),
		UserId:      query.Get("user_id"),
		StartDate:   query.Get("start_date"),
		EndDate:     query.Get("end_date"),
	}

	response, err := h.service.GetSubscriptionsAmount(&amountRequest)
	if err != nil {
		if errors.Is(err, models.ErrInvalidData) {
			writeError(w, models.ErrInvalidData.Error(), http.StatusBadRequest)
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
