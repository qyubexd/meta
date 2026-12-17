package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const (
	askCommandName       = "Ask Meta"
	legacyAskCommandName = "Ask Groq"
)

// askGroqCommand describes the global message context menu command. Global
// scope is required for the command to appear in DMs, and user installation
// lets it answer messages in any DM or group DM where the user installed it.
func askGroqCommand() *discordgo.ApplicationCommand {
	contexts := []discordgo.InteractionContextType{
		discordgo.InteractionContextGuild,
		discordgo.InteractionContextBotDM,
		discordgo.InteractionContextPrivateChannel,
	}
	integrationTypes := []discordgo.ApplicationIntegrationType{
		discordgo.ApplicationIntegrationGuildInstall,
		discordgo.ApplicationIntegrationUserInstall,
	}

	return &discordgo.ApplicationCommand{
		Name:             askCommandName,
		Type:             discordgo.MessageApplicationCommand,
		Contexts:         &contexts,
		IntegrationTypes: &integrationTypes,
	}
}

// registerCommands makes sure the global context menu command exists and is
// up to date. It reuses the existing command when nothing changed so restarts
// do not burn application command create quota.
func (b *Bot) registerCommands() error {
	if b.session.State.User == nil {
		return errors.New("discord session has no user")
	}
	appID := b.session.State.User.ID
	desired := askGroqCommand()

	existing, err := b.session.ApplicationCommands(appID, "")
	if err != nil {
		return fmt.Errorf("listing global commands: %w", err)
	}

	if err := b.upsertCommand(appID, existing, desired); err != nil {
		return err
	}

	// Clean up the command registered under its previous name.
	for _, cmd := range existing {
		if cmd.Type == discordgo.MessageApplicationCommand && cmd.Name == legacyAskCommandName {
			if err := b.session.ApplicationCommandDelete(appID, "", cmd.ID); err != nil {
				log.Printf("deleting legacy command %q: %v", legacyAskCommandName, err)
			}
		}
	}
	return nil
}

func (b *Bot) upsertCommand(appID string, existing []*discordgo.ApplicationCommand, desired *discordgo.ApplicationCommand) error {
	for _, cmd := range existing {
		if cmd.Type != desired.Type || cmd.Name != desired.Name {
			continue
		}
		if commandMatches(cmd, desired) {
			return nil
		}
		if _, err := b.session.ApplicationCommandEdit(appID, "", cmd.ID, desired); err != nil {
			return fmt.Errorf("updating command %q (enable User Install in the Discord Developer Portal): %w", desired.Name, err)
		}
		return nil
	}

	if _, err := b.session.ApplicationCommandCreate(appID, "", desired); err != nil {
		return fmt.Errorf("registering command %q (enable User Install in the Discord Developer Portal): %w", desired.Name, err)
	}
	return nil
}

func commandMatches(existing, desired *discordgo.ApplicationCommand) bool {
	if existing.Name != desired.Name || existing.Type != desired.Type {
		return false
	}
	return sameSet(deref(existing.Contexts), deref(desired.Contexts)) &&
		sameSet(deref(existing.IntegrationTypes), deref(desired.IntegrationTypes))
}

func sameSet[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for _, v := range a {
		if !slices.Contains(b, v) {
			return false
		}
	}
	return true
}

func deref[T any](p *[]T) []T {
	if p == nil {
		return nil
	}
	return *p
}

func (b *Bot) onInteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := i.ApplicationCommandData()
	if data.CommandType != discordgo.MessageApplicationCommand || data.Name != askCommandName {
		return
	}

	// Acknowledge before doing any network work so the 3 second deadline is met.
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	}); err != nil {
		log.Printf("deferring interaction: %v", err)
		return
	}

	content := targetMessageContent(data)
	if content == "" {
		// The resolved message is normally included, but fetch it when the bot
		// is a member of the channel (guilds and DMs with the bot). This is not
		// possible in user-installed private DMs where the bot is not a member.
		if i.GuildID != "" || i.Context == discordgo.InteractionContextBotDM {
			msg, err := s.ChannelMessage(i.ChannelID, data.TargetID)
			if err != nil {
				log.Printf("fetching target message: %v", err)
			} else {
				content = strings.TrimSpace(msg.Content)
			}
		}
	}

	if content == "" {
		b.respondInteraction(i, "I couldn't read that message.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	answer, err := b.ai.Reply(ctx, content, nil)
	if err != nil {
		log.Printf("Groq request failed: %v", err)
		b.respondInteraction(i, "Sorry, I couldn't generate a response right now.")
		return
	}

	b.respondInteraction(i, answer)
}

// targetMessageContent returns the text of the message a message context menu
// command was invoked on. Discord includes it even without the Message Content
// intent, including in DMs.
func targetMessageContent(data discordgo.ApplicationCommandInteractionData) string {
	if data.Resolved == nil {
		return ""
	}
	msg, ok := data.Resolved.Messages[data.TargetID]
	if !ok || msg == nil {
		return ""
	}
	return strings.TrimSpace(msg.Content)
}

func (b *Bot) respondInteraction(i *discordgo.InteractionCreate, content string) {
	truncated := truncate(content, maxDiscordRunes)
	if _, err := b.session.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &truncated,
	}); err != nil {
		log.Printf("editing interaction response: %v", err)
	}
}
