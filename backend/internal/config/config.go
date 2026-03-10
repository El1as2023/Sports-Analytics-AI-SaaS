package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	Port           string
	JWTSecret      string
	FootballAPIKey string
	GroqAPIKey     string
}

func Load() (*Config, error) {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Println("Error loading .env file")
	}
	var config *Config = &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		Port:           os.Getenv("PORT"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		FootballAPIKey: os.Getenv("FOOTBALL_API_KEY"),
		GroqAPIKey:     os.Getenv("GROQ_API_KEY"),
	}
	return config, nil
}
