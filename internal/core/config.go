package core

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// struct config runtime/data
type Config struct {
	Token    string
	GuildID  string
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
		GuildID:  os.Getenv("GUILD_ID"),
		Activity: "life simulator",
	}, nil
}
