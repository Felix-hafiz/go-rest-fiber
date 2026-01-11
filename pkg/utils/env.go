package utils

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DB_HOST")
	if dbURL == "" {
		log.Fatal("DB_URL is not set")
	}

}
