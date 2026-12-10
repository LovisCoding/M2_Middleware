# Notifier

Sends the enriched articles to whoever subscribed to them.

- an HTTP API to manage **subscriptions**: which articles (tags, categories), and where to send them (channel + target)
- a **consumer** of `ARTICLES.enriched` (NATS JetStream), sending each article to the matching subscriptions
- its own SQLite database: `subscriptions`, and `deliveries` (what was already sent to whom)

## Run

You need **Go 1.26 or newer**, **gcc** (the SQLite driver `mattn/go-sqlite3` uses cgo).
From the repository root, start NATS and Mailpit:
```
docker compose --profile prepare up -d
```

Then, in this directory:
```
go mod tidy
go run ./cmd
```

Tests:
```
go test ./...
```

## In Docker

```
docker build -f build/Dockerfile -t edu_veille_notifier_go .
docker run --rm -p 8084:8083 -v notifier_data:/data \
  --network m2_middleware_edu_veille_network \
  -e NATS_URL=nats://edu-veille-nats:4222 -e SMTP_HOST=edu-veille-mailpit \
  edu_veille_notifier_go
```
The SQLite file lives in `/data`, which has to be mounted to survive a restart.

## Configuration

Environment variables, all optional:

| Variable | Default | What it is |
|---|---|---|
| `NOTIFIER_PORT` | `8083` | HTTP port of the API |
| `NOTIFIER_DB_PATH` | `notifier.db` | SQLite file, created if missing |
| `NATS_URL` | `nats://localhost:4222` | NATS server |
| `SMTP_HOST` / `SMTP_PORT` | `localhost` / `1025` | SMTP server (Mailpit in development) |
| `NOTIFIER_MAIL_FROM` | `veille@example.org` | Sender of the mails |
| `TELEGRAM_BOT_TOKEN` or `TELEGRAM_BOT_TOKEN_FILE` | | Bot token. Without it, the telegram channel is disabled |

Secrets common to every subscription (bot token, SMTP server) come from the environment: never from the database, never in Git.

## API

Documentation in the **api** directory ([here](api/swagger.json)). To regenerate it after changing an annotation:
```
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g ./internal/swagger_expose.go -o ./api
```

| Method | Path | |
|---|---|---|
| `GET` | `/subscriptions?channel=&enabled=` | List, optional filters |
| `POST` | `/subscriptions` | Create (201 + `Location`) |
| `GET` | `/subscriptions/{id}` | Read |
| `PUT` | `/subscriptions/{id}` | Replace the writable fields |
| `DELETE` | `/subscriptions/{id}` | Delete (204), with its deliveries |
| `POST` | `/subscriptions/{id}/test` | Send a fake article now (204, 502 if the channel refuses, 503 if unavailable) |
| `GET` | `/health` | 200 when the database and NATS are reachable |

Errors follow RFC 9457 (`application/problem+json`). A subscription is refused (422) when its channel does not exist,
its target does not fit the channel, or a tag / category is not in the taxonomy published by the Analyzer
(NATS KV store, bucket `TAXONOMY`, key `taxonomy`, watched for changes). While no taxonomy is known, a subscription
with tags or categories is refused with a 503.

## Channels

| Channel | Target | How |
|---|---|---|
| `discord` | webhook URL `https://discord.com/api/webhooks/{id}/{token}` | POST JSON embed |
| `mail` | email address | SMTP |
| `telegram` | chat id (`123456789`, `-100...`) or `@channel` | Bot API `sendMessage` |

A new channel is a type implementing `channels.Channel` (`internal/repositories/channels/channel.go`),
registered in `registerChannels` (`cmd/main.go`).

## Consumer

Durable consumer `notifier` on `ARTICLES.enriched` (`AckWait` 60s, `MaxDeliver` 5). For each message:

1. read it: invalid (not JSON, no id...) → `Term()`
2. find the enabled subscriptions it matches:
   `(include_degraded OR not degraded) AND (no categories OR its category in categories) AND (no tags OR a tag in common)`
3. send it to the ones that did not receive it yet (`deliveries` table), recording each sending
4. answer NATS, last:

| Situation | Answer |
|---|---|
| sent to every matching subscription | `Ack()` |
| a channel is overloaded / unavailable (429, 5xx, SMTP 4xx, network) | `last_error` written, `NakWithDelay(delay asked by the channel, 120s max)` |
| a channel refused for good (deleted webhook, invalid address) | `last_error` written, the others still get it, `Ack()` |
| last attempt (`MaxDeliver`) failed | error logged, `Term()` |

## Test it

```
nats kv put TAXONOMY taxonomy '{"tags": ["ai", "security"], "categories": ["news"]}'

curl -X POST localhost:8083/subscriptions \
  -d '{"label": "AI watch", "channel": "mail", "target": "me@example.org", "tags": ["ai"]}'

nats publish ARTICLES.enriched '{
  "article": '"$(cat ../../examples/articles/en-01-devto.json)"',
  "summary": "A test summary.",
  "tags": ["ai"],
  "category": "news",
  "analyzer": {"backend": "mock", "model": "none", "duration_ms": 0, "prompt_version": "v1", "degraded": false}
}'

nats consumer info ARTICLES notifier   # acknowledged, pending, redelivered
```
The mails arrive in Mailpit: http://localhost:8025.

## Structure

```
cmd/main.go                    startup: database, channels, HTTP server, NATS (taxonomy watcher + consumer)
internal/
  consumer/                    entry point: NATS messages -> service, then Ack / Nak / Term
  controllers/                 entry point: HTTP (one function per file, Swagger annotations)
    health/  subscriptions/
  services/                    logic
    subscriptions/             validation, CRUD
    notifications/             matching, processing of an article, test sending
    taxonomy/                  known tags and categories (in memory, RWMutex)
  repositories/                everything that talks to the outside
    subscriptions/ deliveries/ SQLite
    channels/                  Discord, mail, Telegram
    taxonomy/                  NATS KV store
  helpers/                     database, NATS, config, JSON and RFC 9457 responses
  models/                      DTO, errors
```
