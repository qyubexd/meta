package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

func main() {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN environment variable is required")
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("error creating Discord session: %v", err)
	}

	// Needed to receive guild messages and read their content.
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	dg.AddHandler(messageCreate)

	// Bind the port before connecting to Discord so the platform's health
	// check passes immediately.
	startHealthServer()

	if err := dg.Open(); err != nil {
		log.Fatalf("error opening Discord connection: %v", err)
	}
	defer dg.Close()

	log.Printf("Bot is running as %s. Press Ctrl+C to exit.", dg.State.User.Username)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop
}

// messageCreate replies "Hello" whenever the bot is mentioned.
func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.ID == s.State.User.ID {
		return
	}

	if !mentionsBot(s, m.Message) {
		return
	}

	_, err := s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Hello, %s!", m.Author.Mention()))
	if err != nil {
		log.Printf("error sending message: %v", err)
	}
}

func mentionsBot(s *discordgo.Session, m *discordgo.Message) bool {
	for _, user := range m.Mentions {
		if user.ID == s.State.User.ID {
			return true
		}
	}
	return false
}

// startHealthServer keeps hosting providers (see deplexo.yaml) happy.
func startHealthServer() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	go func() {
		if err := http.ListenAndServe(":"+port, mux); err != nil {
			log.Printf("health server stopped: %v", err)
		}
	}()
}
