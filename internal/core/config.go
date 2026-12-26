package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// struct config runtime/data
type Config struct {
	Token    string
	Prefix   string
	OwnerID  string
	Activity string
}

// LoadConfig dari .env
func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN gada ngab")
	}

	prefix := os.Getenv("BOT_PREFIX")
	if prefix == "" {
		prefix = "h."
	}

	return &Config{
		Token:    token,
		Prefix:   prefix,
		OwnerID:  os.Getenv("OWNER_ID"),
		Activity: "life simulator",
	}, nil
}
