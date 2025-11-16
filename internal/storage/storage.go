package storage

import (
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type Storage struct {
	conn   *pgx.Conn
	logger *zap.Logger
}

func NewStorage(logger *zap.Logger, conn *pgx.Conn) *Storage {
	return &Storage{
		conn:   conn,
		logger: logger,
	}
}
