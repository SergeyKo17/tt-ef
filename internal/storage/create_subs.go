package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sergeyko17/tt-ef/internal/models"
)

func (stor *Storage) CreateSubscriptionStor(sub models.SubscribeDB) (int, error) {
	query := `INSERT INTO subscribes (service_name, price, user_id, start_date, end_date)
	VALUES (@service, @price, @user, @start, @end)
	RETURNING id
	`
	args := pgx.NamedArgs{
		"service": sub.ServiceName,
		"price":   sub.Price,
		"user":    sub.UserId,
		"start":   sub.StartDate,
		"end":     sub.EndDate,
	}

	var id int
	err := stor.conn.QueryRow(context.Background(), query, args).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("database error: %w", err)
	}

	return id, nil
}
