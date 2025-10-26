package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var JwtSecret []byte

func InitJWT() {
	// Load env variables
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment")
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET not set in environment")
	}

	JwtSecret = []byte(secret)
}