package config

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"todo/internal/router"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func GetEnv(key string) string {
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		slog.Error("APP_ENV variable does not exist.")
		os.Exit(1)
	}

	if appEnv == "development" {
		envFileName := fmt.Sprintf(".env.%s", appEnv)
		err := godotenv.Load(envFileName)
		if err != nil {
			slog.Error(fmt.Sprintf("Error loading '%s' file: %v", envFileName, err))
			os.Exit(1)
		}
	}

	value := os.Getenv(key)
	if value == "" {
		slog.Error(fmt.Sprintf("Variable '%s' does not exist.", key))
		os.Exit(1)
	}

	return value
}

func StartServer(pool *pgxpool.Pool) *http.Server {
	router := router.New(pool)

	return &http.Server{
		Addr:    fmt.Sprintf(":%s", GetEnv("APP_PORT")),
		Handler: router,
	}
}

func IsDevelopment() bool {
	return GetEnv("APP_ENV") == "development"
}
