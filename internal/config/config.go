package config

import (
	"fmt"
	"log"
	"net/http"
	"os"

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

func StartServer() error {
	port := GetEnv("APP_PORT")
	successMessage := fmt.Sprintf("Starting server on %s port", port)
	log.Println(successMessage)

	err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil)
	if err != nil {
		return fmt.Errorf("Error to listen server: %w", err)
	}

	return nil
}
