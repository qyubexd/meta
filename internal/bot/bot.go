package bot

import (
	"github.com/bwmarrin/discordgo"

	"meta/internal/ai"
)

type Bot struct {
	session *discordgo.Session
	ai      *ai.Client
}

func New(token string, aiClient *ai.Client) (*Bot, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	// Guild messages and message content are needed to detect mentions.
	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	b := &Bot{
		session: session,
		ai:      aiClient,
	}
	session.AddHandler(b.onMessageCreate)
	session.AddHandler(b.onInteractionCreate)

	return b, nil
}

func (b *Bot) Start() error {
	if err := b.session.Open(); err != nil {
		return err
	}
	if err := b.registerCommands(); err != nil {
		_ = b.session.Close()
		return err
	}
	return nil
}

func (b *Bot) Close() error {
	return b.session.Close()
}

func (b *Bot) Username() string {
	if b.session.State.User == nil {
		return "unknown"
	}
	return b.session.State.User.Username
}
