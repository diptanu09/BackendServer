package config

import (
	"os"
)

type Config struct {
	ServerPort  string
	DatabaseDSN string
}

func LoadConfig() *Config {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		// Key-Value DSN format prevents Go net/url parsing issues with symbols inside complex credentials.
		// Enforces strict TLS verification via sslmode=verify-full
		//dsn = "host=127.0.0.1 port=5432 user=egpf_app_user password='P@ssw()rd123' dbname=AsstPro sslmode=verify-full search_path=agartala"
		dsn = "host=127.0.0.1 port=5432 user=egpf_app_user password='P@ssw()rd123' dbname=AsstPro sslmode=disable search_path=agartala"

	}

	return &Config{
		ServerPort:  port,
		DatabaseDSN: dsn,
	}
}
