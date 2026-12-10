package bot

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"meta/internal/ai"
)

const (
	greeting          = "Hello, %s! Ask me anything."
	contextOnlyPrompt = "Please respond to the message I replied to."
	maxDiscordRunes   = 2000
	requestTimeout    = 30 * time.Second
)

func (b *Bot) onMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot {
		return
	}

	if !b.mentioned(m.Message) {
		return
	}

	replyTo := b.replyContext(s, m)
	prompt := stripMention(m.Content, s.State.User.ID)

	if prompt == "" {
		if replyTo == nil {
			b.reply(m, fmt.Sprintf(greeting, m.Author.Mention()))
			return
		}
		prompt = contextOnlyPrompt
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	answer, err := b.ai.Reply(ctx, prompt, replyTo)
	if err != nil {
		log.Printf("Groq request failed: %v", err)
		b.reply(m, "Sorry, I couldn't generate a response right now.")
		return
	}

	b.reply(m, answer)
}

func (b *Bot) mentioned(m *discordgo.Message) bool {
	for _, user := range m.Mentions {
		if user.ID == b.session.State.User.ID {
			return true
		}
	}
	return false
}

// replyContext returns the message the user replied to, if there is one. The
// gateway usually includes it, but sometimes it is missing or has no content,
// so we also try fetching it from Discord.
func (b *Bot) replyContext(s *discordgo.Session, m *discordgo.MessageCreate) *ai.ReplyContext {
	ref := m.ReferencedMessage

	if ref == nil || strings.TrimSpace(ref.Content) == "" {
		if m.MessageReference == nil || m.MessageReference.MessageID == "" {
			return nil
		}

		fetched, err := s.ChannelMessage(m.ChannelID, m.MessageReference.MessageID)
		if err != nil {
			log.Printf("could not fetch replied-to message: %v", err)
			return nil
		}
		ref = fetched
	}

	content := strings.TrimSpace(ref.Content)
	if content == "" || ref.Author == nil {
		log.Printf("reply detected but no readable content; check Message Content Intent and Read Message History")
		return nil
	}

	log.Printf("using reply context from %s (%d characters)", ref.Author.Username, len([]rune(content)))

	return &ai.ReplyContext{
		Author:  ref.Author.Username,
		Content: content,
	}
}

func (b *Bot) reply(m *discordgo.MessageCreate, content string) {
	_, err := b.session.ChannelMessageSendReply(
		m.ChannelID,
		truncate(content, maxDiscordRunes),
		m.SoftReference(),
	)
	if err != nil {
		log.Printf("sending reply: %v", err)
	}
}

func truncate(s string, max int) string {
	if max <= 3 {
		return ""
	}

	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
}
