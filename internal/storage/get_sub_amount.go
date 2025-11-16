package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sergeyko17/tt-ef/internal/models"
)

func (stor Storage) GetSubsAmountStor(sub *models.AmountSubsStor) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscribes 
	WHERE start_date >= $1 
	AND (end_date <= $2 OR end_date IS NULL)
	`

	args := []interface{}{sub.StartDate, sub.EndDate}

	paramCount := 2

	if sub.UserId != "" {
		paramCount++
		query += fmt.Sprintf(" AND user_id = $%d", paramCount)
		args = append(args, sub.UserId)
	}

	if sub.ServiceName != "" {
		paramCount++
		query += fmt.Sprintf(" AND service_name = $%d", paramCount)
		args = append(args, sub.ServiceName)
	}

	var total int
	err := stor.conn.QueryRow(context.Background(), query, args...).Scan(&total)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("subscribes not found")
		}
		return 0, fmt.Errorf("database error: %w", err)
	}

	return total, nil
}
