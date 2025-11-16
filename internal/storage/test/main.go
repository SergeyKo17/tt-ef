package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	path := "postgres://Sergey:pass@localhost:5432/mydb"
	conn, err := pgx.Connect(ctx, path)
	if err != nil {
		// возвращаем ошибку для завершения приложения
		// ошибку нужно залогировать выше
		fmt.Println(err)
		return
	}
	// вынести выше
	defer conn.Close(context.Background())

	err = conn.Ping(ctx)
	if err != nil {
		conn.Close(ctx)
		fmt.Println(err)
	}

	var version string
	err = conn.QueryRow(ctx, "select version();").Scan(&version)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(version)
}
