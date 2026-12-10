# meta
Discord AI ChatBOT using groq api

## Running the ping bot

1. Create a bot at the [Discord Developer Portal](https://discord.com/developers/applications).
2. Under **Bot**, enable the **Message Content Intent** and copy the bot token.
3. Invite the bot to a server and run it:

```bash
export DISCORD_TOKEN="your-bot-token"
go run ./cmd/api
```

Mention the bot (`@YourBot`) in any channel it can read and it will reply `Hello, @you!`.

The bot also serves a health check at `http://localhost:8080/` (override with `PORT`).

