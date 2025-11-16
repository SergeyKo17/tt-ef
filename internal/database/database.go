package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

func dbAppPath() string {
	dbPass := strings.Trim(os.Getenv("DATABASE_PASSWORD"), ";")
	dbUser := os.Getenv("DATABASE_USER")
	dbHost := os.Getenv("DATABASE_HOST")
	dbPort := os.Getenv("DATABASE_PORT")
	dbName := os.Getenv("DATABASE_NAME")

	path := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)

	return path
}

func dbPostgresPath() string {
	dbPass := strings.Trim(os.Getenv("DATABASE_PASSWORD"), ";")
	dbUser := os.Getenv("DATABASE_USER")
	dbHost := os.Getenv("DATABASE_HOST")
	dbPort := os.Getenv("DATABASE_PORT")

	path := fmt.Sprintf("postgres://%s:%s@%s:%s/postgres?sslmode=disable", dbUser, dbPass, dbHost, dbPort)

	return path
}

func checkConnection(ctx context.Context, conn *pgx.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := conn.Ping(ctx)
	if err != nil {
		return fmt.Errorf("database connection fault: %w", err)
	}

	return nil
}

func migrationDB() error {
	// 1. создаем подключение для миграций
	conn, err := sql.Open("pgx", dbAppPath())
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer conn.Close()

	// 2. создаем драйвер для миграции
	driver, err := postgres.WithInstance(conn, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	// 3. создаем источник миграции
	m, err := migrate.NewWithDatabaseInstance(
		//  изменять адрес файлов для докер образа и для локального запуска /app/migrations -> ../migrations
		"file:///app/migrations",
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("error to migrator db: %w", err)
	}
	defer m.Close()

	// 4. выполняется миграция
	err = m.Up()
	if err != nil {
		if err == migrate.ErrNoChange {
			log.Println("migrations already up to date")
			return nil
		}
		log.Printf("migration error: %v", err)

		// если dirty state, фиксим версию
		if strings.Contains(err.Error(), "Dirty database version") {
			log.Println("fixing dirty database version...")
			// принудительно устанавливаем текущую версию
			forceErr := m.Force(1)
			if forceErr != nil {
				return fmt.Errorf("failed to force version: %w", forceErr)
			}

			// повторяем миграцию
			log.Println("retrying migration after force...")
			err = m.Up()
			if err != nil && err != migrate.ErrNoChange {
				log.Println("migrations already up to date")
				return fmt.Errorf("failed to migrate after force: %w", err)
			}

			log.Println("migrations applied successfully after force")
		} else {
			return fmt.Errorf("failed to migrate database: %w", err)
		}
	}

	return nil
}

func InitDB(logger *zap.Logger) (*pgx.Conn, error) {
	ctx := context.Background()

	// 1. подключение к postgres
	connPostgres := dbPostgresPath()
	conn, err := pgx.Connect(ctx, connPostgres)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	log.Printf("Connecting to: %s", connPostgres)

	// 2. проверяем подключение к postgres бд
	err = checkConnection(ctx, conn)
	if err != nil {
		return nil, err
	}

	// 3. проверка существования целевой бд
	var exists bool
	err = conn.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)",
		os.Getenv("DATABASE_NAME"),
	).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("check database exists error: %w", err)
	}

	// 4. если не сущеествует - > создаем
	if !exists {
		_, err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", os.Getenv("DATABASE_NAME")))
		if err != nil {
			return nil, fmt.Errorf("database creating error: %w", err)
		}
	}

	// 5. подключение к целевой бд
	connAppDB := dbAppPath()
	appConn, err := pgx.Connect(ctx, connAppDB)
	if err != nil {
		return nil, err
	}
	// 6. проверяем подключение к целевой бд
	err = checkConnection(ctx, appConn)
	if err != nil {
		return nil, err
	}
	log.Printf("Connecting to: %s", connAppDB)

	// 7. логгируем состояние
	logger.Info("database connection openned")

	// 8. проверка существования таблицы
	var appExists bool
	err = appConn.QueryRow(ctx,
		"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'subscriptions')",
	).Scan(&appExists)
	if err != nil {
		return nil, fmt.Errorf("table not exist: %w", err)
	}

	// 9. при существании таблицы -> возвращаем подключение
	if appExists {
		return appConn, nil
	}

	// 10. при отсутствии таблицы выполняется миграция
	err = migrationDB()
	if err != nil {
		return nil, err
	}

	// 11. проверка существования таблицы после миграции
	err = appConn.QueryRow(ctx,
		"SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'subscriptions')",
	).Scan(&appExists)
	if err != nil {
		return nil, fmt.Errorf("table not exist: %w", err)
	}

	// 12. миграция таблицы успешно выполнена
	logger.Info("table migration completed successfully")

	return appConn, nil
}
