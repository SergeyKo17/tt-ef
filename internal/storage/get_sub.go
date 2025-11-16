package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sergeyko17/tt-ef/internal/models"
)

func (stor *Storage) GetSubscriptionStor(sub models.UserIdDB) ([]models.SubscribeDB, error) {
	query := `SELECT * FROM subscribes WHERE user_id= $1`

	rows, err := stor.conn.Query(context.Background(), query, sub.UserId)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	subscribes, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.SubscribeDB])
	if err != nil {
		return nil, fmt.Errorf("database scan error: %w", err)
	}

	return subscribes, nil
}
