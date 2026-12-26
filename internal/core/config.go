package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// struct config runtime/data
type Config struct {
	Token    string
	Activity string
}

// LoadConfig dari .env
func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN gada ngab")
	}

	return &Config{
		Token:    token,
		Activity: "life simulator",
	}, nil
}
