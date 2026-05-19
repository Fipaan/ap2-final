# fandom-service

Microservice for the **Fandom Forum** project. Handles fandoms, threads, messages, groups, group invites and membership.

---

## Architecture
cmd/
main.go            ← entrypoint, dependency wiring
internal/
domain/            ← entities + repository/service interfaces
usecase/           ← business logic
repository/
postgres/        ← PostgreSQL implementations
grpc/handler/      ← gRPC request/response mapping
nats/              ← NATS publisher + subscriber
cache/             ← Redis cache
email/             ← SMTP sender (Gmail / Microsoft)
middleware/        ← logging, recovery, request-id interceptors
config/            ← env-based config loader
logger/            ← zap logger
migrations/          ← SQL migrations
test/
unit/              ← usecase unit tests
integration/       ← gRPC handler integration tests

---

## gRPC Endpoints

| # | RPC | Description |
|---|-----|-------------|
| 1 | `CreateFandom` | Create a new fandom |
| 2 | `GetFandom` | Get fandom by ID |
| 3 | `ListFandoms` | Paginated list of fandoms |
| 4 | `UpdateFandom` | Update name / description / image |
| 5 | `DeleteFandom` | Delete fandom |
| 6 | `CreateThread` | Create thread inside a fandom |
| 7 | `GetThread` | Get thread by ID |
| 8 | `ListThreads` | Paginated threads for a fandom |
| 9 | `PinThread` | Pin / unpin thread |
| 10 | `DeleteThread` | Delete thread |
| 11 | `CreateMessage` | Post message in a thread |
| 12 | `GetMessage` | Get message by ID |
| 13 | `ListMessages` | Paginated messages in a thread |
| 14 | `DeleteMessage` | Delete message |
| 15 | `CreateGroup` | Create group inside a fandom |
| 16 | `GetGroup` | Get group by ID |
| 17 | `ListGroups` | Paginated groups for a fandom |
| 18 | `InviteToGroup` | Send email invite with token |
| 19 | `JoinGroup` | Accept invite token |
| 20 | `ListGroupMembers` | List all members of a group |
| 21 | `RemoveGroupMember` | Remove a member from a group |

---

## Prerequisites

- Go 1.22+
- PostgreSQL
- Redis
- NATS (`nats-server`)

---

## Quick start

```bash
# 1. Create database
psql -U postgres -c "CREATE DATABASE fandom_db;"

# 2. Apply migrations
psql -U postgres -d fandom_db -f migrations/000001_init.up.sql

# 3. Fill in environment variables
cp .env.example .env

# 4. Run
go run cmd/main.go

# 5. Test
go test ./test/...
```

---

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `GRPC_PORT` | `50051` | gRPC listen port |
| `POSTGRES_DSN` | *(required)* | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | `` | Redis password |
| `NATS_URL` | `nats://localhost:4222` | NATS server URL |
| `SMTP_HOST` | `smtp.gmail.com` | SMTP host |
| `SMTP_PORT` | `587` | SMTP port |
| `SMTP_USERNAME` | `` | SMTP login |
| `SMTP_PASSWORD` | `` | SMTP app password |
| `SMTP_FROM` | `` | Sender email address |
| `BASE_URL` | `http://localhost:3000` | Frontend URL for invite links |
| `LOG_LEVEL` | `info` | `debug` or `info` |
