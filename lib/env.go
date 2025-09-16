package lib

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func EnvLoader() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Cannot process .env")
	}
}

func GetEnvPort() string {
	EnvLoader()
	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "5000"
	}
	return PORT
}

func GetEnvDatabaseURL() string {
	EnvLoader()
	DatabaseURL := os.Getenv("DATABASE_URL")
	if DatabaseURL == "" {
		log.Fatal("Cannot Read DATABASE_URL in .env")
	}
	return DatabaseURL
}

func GetEnvJwtSecret() string {
	EnvLoader()
	JWTSecret := os.Getenv("JWT_SECRET")
	if JWTSecret == "" {
		log.Fatal("Please provide JWT_SECRET in your .env")
	}
	return JWTSecret
}
