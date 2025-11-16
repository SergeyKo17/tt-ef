package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sergeyko17/tt-ef/internal/models"
)

func (stor Storage) UpdateSubscriptionStor(sub *models.SubscribeDB) (int, error) {
	ctx := context.Background()
	query := `UPDATE subscribes 
	SET price = @price, start_date = @start_date, end_date = @end_date
	WHERE user_id = @user_id
	RETURNING id
`

	args := pgx.NamedArgs{
		"price":      sub.Price,
		"start_date": sub.StartDate,
		"end_date":   sub.EndDate,
		"user_id":    sub.UserId,
	}

	var changedSub int
	err := stor.conn.QueryRow(ctx, query, args).Scan(
		&changedSub)
	if err != nil {
		return 0, fmt.Errorf("database error: %w", err)
	}

	return changedSub, nil
}
