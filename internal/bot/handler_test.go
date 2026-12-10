package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestReplyContextFromReferencedMessage(t *testing.T) {
	b := &Bot{}
	m := &discordgo.MessageCreate{
		Message: &discordgo.Message{
			ReferencedMessage: &discordgo.Message{
				Content: "The deploy failed.",
				Author:  &discordgo.User{Username: "alice"},
			},
		},
	}

	got := b.replyContext(nil, m)

	if got == nil {
		t.Fatal("expected reply context, got nil")
	}
	if got.Author != "alice" || got.Content != "The deploy failed." {
		t.Fatalf("unexpected context: %+v", got)
	}
}

func TestReplyContextWithoutReply(t *testing.T) {
	b := &Bot{}
	m := &discordgo.MessageCreate{Message: &discordgo.Message{}}

	if got := b.replyContext(nil, m); got != nil {
		t.Fatalf("expected nil context, got %+v", got)
	}
}

func TestReplyContextIgnoresEmptyContent(t *testing.T) {
	b := &Bot{}
	m := &discordgo.MessageCreate{
		Message: &discordgo.Message{
			ReferencedMessage: &discordgo.Message{
				Content: "   ",
				Author:  &discordgo.User{Username: "alice"},
			},
		},
	}

	if got := b.replyContext(nil, m); got != nil {
		t.Fatalf("expected nil context, got %+v", got)
	}
}
