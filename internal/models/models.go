package models

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidData = errors.New("invalid input data")
	ErrNotFound    = errors.New("subscription not found")
)

type AmountSubscriptions struct {
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	UserId      string `json:"user_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890" format:"uuid"`
	StartDate   string `json:"start_date" example:"01-2006"`
	EndDate     string `json:"end_date" example:"01-2006"`
	Amount      int    `json:"amount" example:"400"`
}

type AmountSubsStor struct {
	ServiceName string
	UserId      string
	StartDate   time.Time
	EndDate     time.Time
}

type DeleteSub struct {
	ServiceName string `json:"service_name"`
	UserId      string `json:"user_id"`
}

// type DeleteSubDB struct {
// 	ServiceName string      `json:"service_name"`
// 	UserId      pgtype.UUID `json:"user_id"`
// }

type StatusSub struct {
	SubscribeId int    `json:"sub_id" example:"100"`
	Status      string `json:"status" example:"deleted/updated"`
}

type SubscribeDB struct {
	SubId       int         `db:"id"`
	ServiceName string      `db:"service_name"`
	Price       int         `db:"price"`
	UserId      pgtype.UUID `db:"user_id"`
	StartDate   time.Time   `db:"start_date"`
	EndDate     *time.Time  `db:"end_date"`
}

type SubscribeRequest struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

type SubscribeResponse struct {
	SubId       int    `json:"sub_id" example:"1"`
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	UserId      string `json:"user_id" example:"a1b2c3d4-e5f6-7890-abcd-ef1234567890" format:"uuid"`
	StartDate   string `json:"start_date" example:"01-2006"`
	EndDate     string `json:"end_date,omitempty" example:"01-2006"`
}

type SubsListResponse struct {
	List []SubscribeResponse `json:"list"`
}

type UserId struct {
	UserId string `json:"user_id"`
}

type UserIdDB struct {
	UserId string `json:"user_id"`
}

// type UserIdDB struct {
// 	UserId pgtype.UUID `json:"user_id"`
// }
