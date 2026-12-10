# meta
Discord AI ChatBOT using groq api

## Running the ping bot

1. Create a bot at the [Discord Developer Portal](https://discord.com/developers/applications).
2. Under **Bot**, enable the **Message Content Intent** and copy the bot token.
3. Get a Groq API key from the [Groq Console](https://console.groq.com/keys).
4. Invite the bot to a server and run it:

```bash
export DISCORD_TOKEN="your-bot-token"
export GROQ_API_KEY="your-groq-api-key"
go run ./cmd/api
```

Mention the bot (`@YourBot why is the sky blue?`) in any channel it can read.
The mention is removed and the rest of the message is sent to Groq; the generated
answer is posted as a reply. Mention the bot with no text to get a greeting.

Optional environment variables:

- `GROQ_MODEL` — model to use (default `openai/gpt-oss-20b`)
- `PORT` — health-check port (default `8080`)

The bot also serves a health check at `http://localhost:8080/` (override with `PORT`).

