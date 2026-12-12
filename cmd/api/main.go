package main

import (
	"context"
	"log"
	"todo/internal/config"
	"todo/internal/storage"
)

func main() {
	ctx := context.Background()
	pool, err := storage.PostgresConnect(ctx)

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	log.Println("Success to connect to Postgres!")

	err = config.StartServer()
	if err != nil {
		log.Fatal(err)
	}
}
