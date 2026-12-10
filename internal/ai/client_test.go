package ai

import (
	"strings"
	"testing"

	groq "github.com/conneroisu/groq-go"
)

func TestBuildMessagesWithReplyContext(t *testing.T) {
	messages := buildMessages("what does that mean?", &ReplyContext{
		Author:  "alice",
		Content: "The deployment failed.",
	})

	if len(messages) != 3 {
		t.Fatalf("got %d messages, want 3", len(messages))
	}
	if messages[0].Role != groq.RoleSystem {
		t.Fatalf("first message role = %q, want system", messages[0].Role)
	}
	if messages[1].Role != groq.RoleSystem {
		t.Fatalf("context message role = %q, want system", messages[1].Role)
	}
	if !strings.Contains(messages[1].Content, "alice") || !strings.Contains(messages[1].Content, "The deployment failed.") {
		t.Fatalf("context message is missing expected content: %q", messages[1].Content)
	}
	if messages[2].Role != groq.RoleUser || messages[2].Content != "what does that mean?" {
		t.Fatalf("unexpected user message: %+v", messages[2])
	}
}

func TestBuildMessagesWithoutReplyContext(t *testing.T) {
	messages := buildMessages("hello", nil)

	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if messages[1].Role != groq.RoleUser || messages[1].Content != "hello" {
		t.Fatalf("unexpected user message: %+v", messages[1])
	}
}
