package bot

import "testing"

func TestStripMention(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"normal mention", "<@123> what is Go?", "what is Go?"},
		{"legacy mention", "<@!123> what is Go?", "what is Go?"},
		{"extra whitespace", "  <@123>   hello  ", "hello"},
		{"mention only", "<@123>", ""},
		{"different user", "<@456> hi", "<@456> hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripMention(tt.content, "123"); got != tt.want {
				t.Fatalf("stripMention(%q) = %q, want %q", tt.content, got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Fatalf("short string was changed: %q", got)
	}

	got := truncate("hello world", 8)
	if got != "hello..." {
		t.Fatalf("truncate() = %q, want %q", got, "hello...")
	}
}
