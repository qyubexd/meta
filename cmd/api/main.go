package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	groq "github.com/conneroisu/groq-go"
)

const (
	systemPrompt           = "You are a friendly Discord bot named meta. Answer clearly and keep replies concise."
	maxDiscordMessageRunes = 2000
	groqTimeout            = 30 * time.Second
)

type bot struct {
	discord *discordgo.Session
	groq    *groq.Client
	model   groq.ChatModel
}

func main() {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN environment variable is required")
	}

	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		log.Fatal("GROQ_API_KEY environment variable is required")
	}

	groqClient, err := groq.NewClient(groqKey)
	if err != nil {
		log.Fatalf("error creating Groq client: %v", err)
	}

	model := groq.ChatModel(os.Getenv("GROQ_MODEL"))
	if model == "" {
		model = "openai/gpt-oss-20b"
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("error creating Discord session: %v", err)
	}

	// Needed to receive guild messages and read their content.
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	b := &bot{
		discord: dg,
		groq:    groqClient,
		model:   model,
	}
	dg.AddHandler(b.onMessage)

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

// onMessage answers mentions by sending the remaining message text to Groq.
func (b *bot) onMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot || m.Author.ID == s.State.User.ID {
		return
	}

	if !mentionsBot(s, m.Message) {
		return
	}

	prompt := stripMention(m.Content, s.State.User.ID)
	if prompt == "" {
		b.reply(m, fmt.Sprintf("Hello, %s! Ask me anything.", m.Author.Mention()))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), groqTimeout)
	defer cancel()

	resp, err := b.groq.ChatCompletion(ctx, groq.ChatCompletionRequest{
		Model: b.model,
		Messages: []groq.ChatCompletionMessage{
			{Role: groq.RoleSystem, Content: systemPrompt},
			{Role: groq.RoleUser, Content: prompt},
		},
		Temperature: 0.7,
		MaxTokens:   1024,
	})
	if err != nil {
		log.Printf("Groq request failed: %v", err)
		b.reply(m, "Sorry, I couldn't generate a response right now.")
		return
	}

	if len(resp.Choices) == 0 {
		log.Printf("Groq returned no choices")
		b.reply(m, "Sorry, I couldn't generate a response right now.")
		return
	}

	answer := strings.TrimSpace(resp.Choices[0].Message.Content)
	if answer == "" {
		answer = "Sorry, I couldn't generate a response right now."
	}

	b.reply(m, answer)
}

func (b *bot) reply(m *discordgo.MessageCreate, content string) {
	_, err := b.discord.ChannelMessageSendReply(
		m.ChannelID,
		truncate(content, maxDiscordMessageRunes),
		m.Reference(),
	)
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

// stripMention removes both the <@id> and legacy <@!id> mention forms.
func stripMention(content, botID string) string {
	content = strings.ReplaceAll(content, "<@"+botID+">", "")
	content = strings.ReplaceAll(content, "<@!"+botID+">", "")
	return strings.TrimSpace(content)
}

// truncate keeps a response within Discord's 2000-character limit.
func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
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
