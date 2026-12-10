package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

const defaultGroqModel = "openai/gpt-oss-20b"

type Config struct {
	DiscordToken string
	GroqAPIKey   string
	GroqModel    string
	Port         string
}

func Load() (Config, error) {
	// Load .env for local development. Deployed environments usually inject
	// variables directly, so a missing file is fine.
	_ = godotenv.Load()

	cfg := Config{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		GroqAPIKey:   os.Getenv("GROQ_API_KEY"),
		GroqModel:    os.Getenv("GROQ_MODEL"),
		Port:         os.Getenv("PORT"),
	}

	if cfg.DiscordToken == "" {
		return Config{}, errors.New("DISCORD_TOKEN environment variable is required")
	}
	if cfg.GroqAPIKey == "" {
		return Config{}, errors.New("GROQ_API_KEY environment variable is required")
	}

	if cfg.GroqModel == "" {
		cfg.GroqModel = defaultGroqModel
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	return cfg, nil
}
