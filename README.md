# meta
Discord AI ChatBOT using groq api

## Running the ping bot

1. Create a bot at the [Discord Developer Portal](https://discord.com/developers/applications).
2. Under **Bot**, enable the **Message Content Intent** and copy the bot token.
3. Get a Groq API key from the [Groq Console](https://console.groq.com/keys).
4. Put the values in `.env` at the project root:

```bash
DISCORD_TOKEN=your-bot-token
GROQ_API_KEY=your-groq-api-key
```

5. Run the bot:

```bash
go run ./cmd/api
```

`.env` is loaded automatically. Deployed environments should inject the
variables directly instead. The project requires Go 1.23.2 or newer.

Mention the bot (`@YourBot why is the sky blue?`) in any channel it can read.
The mention is removed and the rest of the message is sent to Groq; the generated
answer is posted as a reply. Mention the bot with no text to get a greeting.

If you also reply to another message while pinging the bot, that message is sent
to Groq as context. The bot is stateless: it never stores or sends previous
conversation history.

Optional environment variables:

- `GROQ_MODEL` — model to use (default `openai/gpt-oss-20b`)
- `PORT` — health-check port (default `8080`)

## Project layout

```
cmd/api/           entry point and startup wiring
internal/ai/       Groq client and prompt construction
internal/bot/      Discord connection, event handling, message helpers
internal/config/   environment configuration
internal/health/   HTTP health check
```


