package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/sergeyko17/tt-ef/internal/models"
)

func (stor *Storage) DeleteSubscriptionStor(deleteSub models.DeleteSub) (int, error) {
	query := `DELETE FROM subscribes
	WHERE service_name=@service_name AND user_id=@user_id
	RETURNING id
	`

	args := pgx.NamedArgs{
		"service_name": deleteSub.ServiceName,
		"user_id":      deleteSub.UserId,
	}

	var subId int
	err := stor.conn.QueryRow(context.Background(), query, args).Scan(&subId)
	if err != nil {
		return 0, fmt.Errorf("deleting subscribe error: %w", err)
	}

	return subId, nil

}
