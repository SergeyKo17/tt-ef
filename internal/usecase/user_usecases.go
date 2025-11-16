package service

import (
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sergeyko17/tt-ef/internal/models"
	"go.uber.org/zap"
)

const layout string = "01-2006"

type SubStorage interface {
	CreateSubscriptionStor(models.SubscribeDB) (int, error)
	DeleteSubscriptionStor(models.DeleteSub) (int, error)
	UpdateSubscriptionStor(*models.SubscribeDB) (int, error)
	GetSubscriptionStor(models.UserIdDB) ([]models.SubscribeDB, error)
	GetSubsAmountStor(*models.AmountSubsStor) (int, error)
}

type Services struct {
	repo   SubStorage
	logger *zap.Logger
}

func (u Services) CreateSubscription(sub models.SubscribeRequest) (*models.StatusSub, error) {
	if sub.ServiceName == " " || len(sub.ServiceName) == 0 {
		return nil, models.ErrInvalidData
	}
	if sub.UserId == " " || len(sub.UserId) == 0 {
		return nil, models.ErrInvalidData
	}
	if sub.Price < 0 {
		return nil, models.ErrInvalidData
	}

	startDate, err := time.Parse(layout, sub.StartDate)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	var userID pgtype.UUID
	err = userID.Scan(sub.UserId)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	SubscribeDB := models.SubscribeDB{
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserId:      userID,
		StartDate:   startDate,
	}

	var endDateRaw time.Time
	if sub.EndDate == "" {
		SubscribeDB.EndDate = nil
	}
	if sub.EndDate != "" {
		endDateRaw, err = time.Parse(layout, sub.StartDate)
	}
	if err != nil {
		return nil, models.ErrInvalidData
	}
	SubscribeDB.EndDate = &endDateRaw

	id, err := u.repo.CreateSubscriptionStor(SubscribeDB)
	if err != nil {
		u.logger.Error(err.Error())
		return nil, err
	}

	return &models.StatusSub{
		SubscribeId: id,
		Status:      "created",
	}, nil
}

func (u Services) DeleteSubscription(deleteSub models.DeleteSub) (*models.StatusSub, error) {
	if deleteSub.ServiceName == " " || len(deleteSub.ServiceName) == 0 {
		return nil, models.ErrInvalidData
	}
	// проверка валидности uuid пользователя
	var userID pgtype.UUID
	err := userID.Scan(deleteSub.UserId)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	subId, err := u.repo.DeleteSubscriptionStor(deleteSub)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result") {
			return nil, models.ErrNotFound
		}
		u.logger.Error(err.Error())
		return nil, err
	}

	response := &models.StatusSub{
		SubscribeId: subId,
		Status:      "deleted succesfully",
	}
	return response, nil
}

func (u Services) GetSubscription(sub models.UserId) (*models.SubsListResponse, error) {
	var response models.SubsListResponse

	// проверка валидности uuid пользователя
	var userID pgtype.UUID
	err := userID.Scan(sub.UserId)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	subDB := models.UserIdDB{
		UserId: sub.UserId,
	}

	// вызов метода для обращения к бд
	subscribes, err := u.repo.GetSubscriptionStor(subDB)
	if err != nil {
		u.logger.Error(err.Error())
		return nil, err
	}

	response = models.SubsListResponse{
		List: make([]models.SubscribeResponse, len(subscribes)),
	}

	// заполнения слайса данных подписок
	for i, v := range subscribes {
		response.List[i] = models.SubscribeResponse{
			SubId:       v.SubId,
			ServiceName: v.ServiceName,
			Price:       v.Price,
			UserId:      v.UserId.String(),
			StartDate:   v.StartDate.Format("01-2006"),
			EndDate:     v.EndDate.Format("01-2006"),
		}
	}
	return &response, nil
}

func (u Services) GetSubscriptionsAmount(sub *models.AmountSubscriptions) (*models.AmountSubscriptions, error) {
	if sub.ServiceName == " " {
		return nil, models.ErrInvalidData
	}
	if sub.UserId == " " {
		return nil, models.ErrInvalidData
	}

	startDate, err := time.Parse(layout, sub.StartDate)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	endtDate, err := time.Parse(layout, sub.EndDate)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	// изменить на строку для поиска ------------------------------------
	// var userID pgtype.UUID
	// err = userID.Scan(sub.UserId)
	// if err != nil {
	// 	return nil, models.ErrInvalidData
	// }

	countData := &models.AmountSubsStor{
		ServiceName: sub.ServiceName,
		UserId:      sub.UserId,
		StartDate:   startDate,
		EndDate:     endtDate,
	}

	amount, err := u.repo.GetSubsAmountStor(countData)
	if err != nil {
		if strings.Contains(err.Error(), "subscribes not found") {
			return nil, models.ErrNotFound
		}
		u.logger.Error(err.Error())
		return nil, err
	}

	sub.Amount = amount
	return sub, nil
}

func (u Services) UpdateSubscription(sub *models.SubscribeRequest) (*models.StatusSub, error) {
	if sub.ServiceName == " " || len(sub.ServiceName) == 0 {
		return nil, models.ErrInvalidData
	}

	startDate, err := time.Parse(layout, sub.StartDate)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	var userID pgtype.UUID
	err = userID.Scan(sub.UserId)
	if err != nil {
		return nil, models.ErrInvalidData
	}

	SubscribeDB := &models.SubscribeDB{
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserId:      userID,
		StartDate:   startDate,
	}

	var endDate time.Time
	if sub.EndDate == "" {
		SubscribeDB.EndDate = nil
	}
	if sub.EndDate != "" {
		endDate, err = time.Parse(layout, sub.EndDate)
	}
	if err != nil {
		return nil, models.ErrInvalidData
	}

	SubscribeDB.EndDate = &endDate

	idUpdatedSub, err := u.repo.UpdateSubscriptionStor(SubscribeDB)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result") {
			return nil, models.ErrNotFound
		}
		u.logger.Error(err.Error())
		return nil, err
	}

	response := &models.StatusSub{
		SubscribeId: idUpdatedSub,
		Status:      "updated succesfully",
	}
	return response, nil
}

func NewUserUsecase(repo SubStorage, logger *zap.Logger) *Services {
	return &Services{
		repo:   repo,
		logger: logger.Named("usecase"),
	}
}
