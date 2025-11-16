// @title Subscription Service API
// @version 1.0
// @description REST API для управления подписками пользователей
// @host localhost:8080
// @BasePath /api

package main

import (
	"context"

	"github.com/joho/godotenv"
	"github.com/sergeyko17/tt-ef/internal/database"
	"github.com/sergeyko17/tt-ef/internal/handlers"
	"github.com/sergeyko17/tt-ef/internal/server"
	"github.com/sergeyko17/tt-ef/internal/storage"
	service "github.com/sergeyko17/tt-ef/internal/usecase"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewDevelopment()

	// загрузка переменных окружения из env файла
	// для docker образа изменить путь
	err := godotenv.Load(".env")
	if err != nil {
		logger.Fatal(err.Error())
	}

	// получение базы данных
	conn, err := database.InitDB(logger)
	if err != nil {
		logger.Fatal(err.Error())
	}
	defer conn.Close(context.Background())

	// получение storage
	stor := storage.NewStorage(logger, conn)

	// получение service
	service := service.NewUserUsecase(stor, logger)

	// получение роутера
	router := handlers.GetRouter(service)

	srv := server.NewApp(router, logger)

	if err := srv.Run().ListenAndServe(); err != nil {
		logger.Fatal("failed to start server")
	}
}
