package bot

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestAskGroqCommand(t *testing.T) {
	cmd := askGroqCommand()

	if cmd.Name != askCommandName {
		t.Fatalf("name = %q, want %q", cmd.Name, askCommandName)
	}
	if cmd.Type != discordgo.MessageApplicationCommand {
		t.Fatalf("type = %v, want MessageApplicationCommand", cmd.Type)
	}
	if cmd.Description != "" {
		t.Fatalf("description = %q, want empty", cmd.Description)
	}

	contexts := deref(cmd.Contexts)
	for _, want := range []discordgo.InteractionContextType{
		discordgo.InteractionContextGuild,
		discordgo.InteractionContextBotDM,
		discordgo.InteractionContextPrivateChannel,
	} {
		if !sameSetContains(contexts, want) {
			t.Fatalf("contexts %v missing %v", contexts, want)
		}
	}

	integrationTypes := deref(cmd.IntegrationTypes)
	for _, want := range []discordgo.ApplicationIntegrationType{
		discordgo.ApplicationIntegrationGuildInstall,
		discordgo.ApplicationIntegrationUserInstall,
	} {
		if !sameSetContains(integrationTypes, want) {
			t.Fatalf("integration types %v missing %v", integrationTypes, want)
		}
	}
}

func sameSetContains[T comparable](items []T, want T) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func TestTargetMessageContent(t *testing.T) {
	tests := []struct {
		name string
		data discordgo.ApplicationCommandInteractionData
		want string
	}{
		{
			name: "resolved message",
			data: discordgo.ApplicationCommandInteractionData{
				TargetID: "m1",
				Resolved: &discordgo.ApplicationCommandInteractionDataResolved{
					Messages: map[string]*discordgo.Message{
						"m1": {Content: "  why is the sky blue?  "},
					},
				},
			},
			want: "why is the sky blue?",
		},
		{
			name: "nil resolved",
			data: discordgo.ApplicationCommandInteractionData{TargetID: "m1"},
			want: "",
		},
		{
			name: "target missing from resolved",
			data: discordgo.ApplicationCommandInteractionData{
				TargetID: "m1",
				Resolved: &discordgo.ApplicationCommandInteractionDataResolved{
					Messages: map[string]*discordgo.Message{},
				},
			},
			want: "",
		},
		{
			name: "empty content",
			data: discordgo.ApplicationCommandInteractionData{
				TargetID: "m1",
				Resolved: &discordgo.ApplicationCommandInteractionDataResolved{
					Messages: map[string]*discordgo.Message{
						"m1": {Content: "   "},
					},
				},
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := targetMessageContent(tt.data); got != tt.want {
				t.Fatalf("targetMessageContent() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCommandMatches(t *testing.T) {
	desired := askGroqCommand()

	contexts := []discordgo.InteractionContextType{
		discordgo.InteractionContextPrivateChannel,
		discordgo.InteractionContextGuild,
		discordgo.InteractionContextBotDM,
	}
	integrationTypes := []discordgo.ApplicationIntegrationType{
		discordgo.ApplicationIntegrationUserInstall,
		discordgo.ApplicationIntegrationGuildInstall,
	}
	same := &discordgo.ApplicationCommand{
		Name:             desired.Name,
		Type:             desired.Type,
		Contexts:         &contexts,
		IntegrationTypes: &integrationTypes,
	}
	if !commandMatches(same, desired) {
		t.Fatal("expected commands with the same fields in another order to match")
	}

	guildOnly := []discordgo.InteractionContextType{discordgo.InteractionContextGuild}
	missingDM := &discordgo.ApplicationCommand{
		Name:             desired.Name,
		Type:             desired.Type,
		Contexts:         &guildOnly,
		IntegrationTypes: &integrationTypes,
	}
	if commandMatches(missingDM, desired) {
		t.Fatal("expected command missing DM contexts not to match")
	}

	guildInstallOnly := []discordgo.ApplicationIntegrationType{discordgo.ApplicationIntegrationGuildInstall}
	missingUserInstall := &discordgo.ApplicationCommand{
		Name:             desired.Name,
		Type:             desired.Type,
		Contexts:         &contexts,
		IntegrationTypes: &guildInstallOnly,
	}
	if commandMatches(missingUserInstall, desired) {
		t.Fatal("expected command missing user install not to match")
	}
}
