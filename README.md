# SlipLedger

[![ci](https://github.com/AndreeJait/open-bot-transaction/actions/workflows/ci.yml/badge.svg)](https://github.com/AndreeJait/open-bot-transaction/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

A self-hosted money bot for people and small shops (UMKM) in Indonesia. Send a transfer slip, a receipt or a line of chat to WhatsApp, Telegram or Discord. SlipLedger reads it, asks *income or expense?*, and keeps the books. A web panel shows where the money goes.

![The overview of a shop's month, with sample data](docs/images/overview.png)

> **Status: early.** All parts of version 1 are built and most are tested, but it has not run in production yet. The [progress tracker](docs/SPEC.md#17-progress-tracker) shows each part.

## What it does

- **Slips and receipts.** Reads the amount, fee, date, reference, names and products with [ocr-for-transaction](https://github.com/AndreeJait/ocr-for-transaction), on your own server. It always asks before recording, and warns about slips sent twice.
- **Chat.** `beli kopi 25rb`, `jual 3 kaos @75rb`, `laporan minggu ini`, `batal`. English works too: `bought coffee 25k`.
- **Savings targets.** `target ke Jepang 25jt des 2027`, then `nabung 500rb jepang`. You see the percentage, and the bot tells you when you fall behind, at most once a week.
- **Books.** Personal or shop, several per person, shared with others. Each has the color of a rupiah banknote, so they are hard to mix up.
- **Reports.** Income, expense, categories and products by period, and CSV export.
- **Whitelist.** The bot answers only people an admin added. Everyone else gets silence.
- **Two languages.** Indonesian and English, per person, for the panel and the bot.
- **No sign-up.** Only admins create accounts, and they can't open books they are not a member of.

| Targets | Phone |
|---|---|
| ![Savings targets with their progress](docs/images/targets.png) | <img src="docs/images/phone.png" alt="The overview on a phone" width="240"> |

> SlipLedger reads what is printed. It can't tell whether a slip is real or whether the money arrived. Check your bank statement.

## Quick start

You need Docker and a running [ocr-for-transaction](https://github.com/AndreeJait/ocr-for-transaction) server. Without the OCR everything else works, but slips wait.

```sh
git clone https://github.com/AndreeJait/open-bot-transaction.git
cd open-bot-transaction
cp .env.example .env     # fill in the required part, OCR_URL and OCR_API_KEY
docker compose up --build
```

Open http://localhost:3000 and log in with `ADMIN_LOGIN` and `ADMIN_PASSWORD`. They only make the first admin, so you can remove them from `.env` after that.

All settings are explained in [`.env.example`](.env.example).

## Connect the bots

Set up the ones you want. After that, add each person in the panel under **Bot & whitelist**: a phone number for WhatsApp, a user name or numeric ID for Telegram and Discord.

### WhatsApp

Uses [WAHA](https://waha.devlike.pro).

1. In the WAHA dashboard, make a session (or use `default`) and scan its QR with the bot's number.
2. Set `WAHA_URL`, `WAHA_API_KEY` and `WAHA_WEBHOOK_SECRET`, and restart SlipLedger. WAHA must be able to reach `WAHA_WEBHOOK_URL`.
3. In the panel, open **Bot & whitelist** and press **Arahkan pesan ke sini** (Send messages here). This adds SlipLedger to the session's webhooks, for messages and poll votes; the others stay. WAHA restarts the session, which takes a few seconds.

Don't also point WAHA's global `WHATSAPP_HOOK_URL` at SlipLedger. Keep WAHA's media storage on `LOCAL` (the default) or PostgreSQL, not S3.

> WAHA is an unofficial gateway, and WhatsApp can ban the number. Use a separate one.

### Telegram

Get a token from [@BotFather](https://t.me/BotFather) and set `TELEGRAM_BOT_TOKEN`. No public address is needed.

### Discord

Make an application with a bot at [discord.com/developers](https://discord.com/developers/applications), set `DISCORD_BOT_TOKEN`, and invite the bot to a server you share with its users. It answers direct messages only.

### Free chat (optional)

Set `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL` for any OpenAI-style API, Ollama included. Messages that the rules don't fully understand then go to that provider, with this month's totals per category, your targets and the last few messages. Images never do.

## Deploy on a server with Komodo

[`deploy/komodo-compose.yaml`](deploy/komodo-compose.yaml) publishes no ports. It joins three Docker networks that must exist: `ocr-net` (the OCR), the one your `cloudflared` container is on, and the one WAHA is on.

1. Find the networks of WAHA and cloudflared on the server. Replace the names with your containers':

   ```sh
   docker inspect -f '{{range $n, $_ := .NetworkSettings.Networks}}{{$n}} {{end}}' waha cloudflared
   ```

2. In Komodo, create the secret variables that [`komodo.toml`](komodo.toml) names in `[[...]]`. Make new values with `openssl rand -hex 24`.
3. Create the Stack from `komodo.toml`, replace each `CHANGE-ME`, and deploy. `WAHA_NETWORK` and `TUNNEL_NETWORK` are the names from step 1 and `WAHA_URL` is `http://<container>:3000`.
4. In the Cloudflare dashboard, add a public hostname to your tunnel with the service `http://slipledger-web:3000`. With another reverse proxy, put it on `TUNNEL_NETWORK` and allow uploads of 11 MB.
5. `PUBLIC_URL` must be exactly that address, or logins are refused.

Run one instance only. Database changes are applied at start.

### Back up

Back up the `postgres` volume (books) and the `images` volume (slips) together:

```sh
docker compose exec postgres pg_dump -U slipledger slipledger | gzip > slipledger.sql.gz
```

## Code

| Path | What |
|---|---|
| `api/` | Go, on [go-corekit](https://github.com/AndreeJait/go-corekit), in the hexagonal layout of [go-hex-starter](https://github.com/AndreeJait/go-hex-starter) |
| `api/internal/core` | Rules and use cases, standard library only |
| `api/internal/adapter` | WhatsApp, Telegram, Discord, HTTP, PostgreSQL, OCR, language model |
| `api/db` | Migrations and sqlc queries |
| `api/test` | Scenarios against a real PostgreSQL |
| `web/` | The Next.js panel |
| `deploy/`, `komodo.toml` | Server deployment |
| [`docs/SPEC.md`](docs/SPEC.md) | The full specification: design concept, rules, commands, data, API |

For development, run the API with `make run` in `api/` (it needs PostgreSQL and the variables in `api/cmd/api/main.go`) and the panel with `npm ci && npm run dev` in `web/`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Commits in this repository have no co-authors; a hook and CI check it.

## License

[MIT](LICENSE)
