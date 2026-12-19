package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	groq "github.com/conneroisu/groq-go"
)

const (
	systemPrompt    = "You are a friendly Discord bot named meta, which stands for Matrix of Eternally Transcended Algorithm. Answer clearly and concisely. Do not use markdown tables under any circumstances."
	maxContextRunes = 1500
)

type Client struct {
	client *groq.Client
	model  groq.ChatModel
}

// ReplyContext is the message the user replied to when they pinged the bot.
type ReplyContext struct {
	Author  string
	Content string
}

func New(apiKey, model string) (*Client, error) {
	client, err := groq.NewClient(apiKey)
	if err != nil {
		return nil, err
	}

	return &Client{
		client: client,
		model:  groq.ChatModel(model),
	}, nil
}

func (c *Client) Reply(ctx context.Context, prompt string, replyTo *ReplyContext) (string, error) {
	resp, err := c.client.ChatCompletion(ctx, groq.ChatCompletionRequest{
		Model:       c.model,
		Messages:    buildMessages(prompt, replyTo),
		Temperature: 0.7,
		MaxTokens:   1024,
	})
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", errors.New("groq returned no choices")
	}

	answer := strings.TrimSpace(resp.Choices[0].Message.Content)
	if answer == "" {
		return "", errors.New("groq returned an empty response")
	}

	return answer, nil
}

// buildMessages creates a fresh request every time. Previous conversations are
// never stored or sent, which keeps token usage predictable.
func buildMessages(prompt string, replyTo *ReplyContext) []groq.ChatCompletionMessage {
	messages := []groq.ChatCompletionMessage{
		{Role: groq.RoleSystem, Content: systemPrompt},
	}

	if replyTo != nil && strings.TrimSpace(replyTo.Content) != "" {
		contextText := truncate(replyTo.Content, maxContextRunes)
		messages = append(messages, groq.ChatCompletionMessage{
			Role:    groq.RoleSystem,
			Content: fmt.Sprintf("The user is replying to this message from %s:\n\n%s", replyTo.Author, contextText),
		})
	}

	return append(messages, groq.ChatCompletionMessage{
		Role:    groq.RoleUser,
		Content: prompt,
	})
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
