package config

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"todo/internal/router"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func GetEnv(key string) string {
	appEnv := os.Getenv("APP_ENV")

	if appEnv == "" {
		log.Fatal("APP_ENV variable does not exist.")
	}

	envFileName := fmt.Sprintf(".env.%s", appEnv)
	err := godotenv.Load(envFileName)

	if err != nil {
		loadErrorString := fmt.Sprintf("Error loading '%s' file: %v", envFileName, err)
		log.Fatal(loadErrorString)
	}

	value := os.Getenv(key)

	if value == "" {
		getEnvErrorString := fmt.Sprintf("Variable '%s' does not exist.", key)
		log.Fatal(getEnvErrorString)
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
