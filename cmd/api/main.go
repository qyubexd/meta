package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"meta/internal/ai"
	"meta/internal/bot"
	"meta/internal/config"
	"meta/internal/health"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	aiClient, err := ai.New(cfg.GroqAPIKey, cfg.GroqModel)
	if err != nil {
		log.Fatalf("creating Groq client: %v", err)
	}

	discordBot, err := bot.New(cfg.DiscordToken, aiClient)
	if err != nil {
		log.Fatalf("creating Discord bot: %v", err)
	}

	// Start this before Discord so hosting platforms see the port immediately.
	health.Start(cfg.Port)

	if err := discordBot.Start(); err != nil {
		log.Fatalf("connecting to Discord: %v", err)
	}
	defer discordBot.Close()

	log.Printf("Bot is running as %s. Press Ctrl+C to exit.", discordBot.Username())
	waitForShutdown()
}

func waitForShutdown() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop
}
