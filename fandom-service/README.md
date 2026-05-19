# fandom-service

Microservice for the **Fandom Forum** project. Handles fandoms, threads, messages, groups, group invites and membership.

---

## Architecture (Clean Architecture)

```
cmd/server/          ← entrypoint, dependency wiring
internal/
  domain/            ← entities + repository/service interfaces (no deps)
  usecase/           ← business logic (depends only on domain interfaces)
  repository/
    postgres/        ← PostgreSQL implementations of domain interfaces
  grpc/handler/      ← gRPC request/response mapping → calls usecases
  nats/              ← NATS publisher + subscriber
  cache/             ← Redis cache implementation
  email/             ← SMTP sender (Gmail / Microsoft)
  middleware/        ← logging, recovery, request-id interceptors
pkg/
  config/            ← env-based config loader
  logger/            ← zap logger factory
proto/fandom/        ← protobuf definitions
migrations/          ← SQL migrations (golang-migrate)
test/
  unit/              ← usecase unit tests (mocks, no I/O)
  integration/       ← gRPC handler integration tests (bufconn, in-memory)
```

---

## gRPC Endpoints (21 total — well above the 12 minimum)

| # | RPC | Description |
|---|-----|-------------|
| 1 | `CreateFandom` | Create a new fandom (pending approval) |
| 2 | `GetFandom` | Get fandom by ID (Redis-cached) |
| 3 | `ListFandoms` | Paginated list of fandoms |
| 4 | `UpdateFandom` | Update name / description / image |
| 5 | `DeleteFandom` | Delete fandom (cascades) |
| 6 | `CreateThread` | Create thread inside a fandom |
| 7 | `GetThread` | Get thread by ID |
| 8 | `ListThreads` | Paginated threads for a fandom |
| 9 | `PinThread` | Pin / unpin thread (transactional) |
| 10 | `DeleteThread` | Delete thread |
| 11 | `CreateMessage` | Post message in a thread |
| 12 | `GetMessage` | Get message by ID |
| 13 | `ListMessages` | Paginated messages in a thread |
| 14 | `DeleteMessage` | Delete message (admin / author) |
| 15 | `CreateGroup` | Create group inside a fandom |
| 16 | `GetGroup` | Get group by ID |
| 17 | `ListGroups` | Paginated groups for a fandom |
| 18 | `InviteToGroup` | Send email invite with token |
| 19 | `JoinGroup` | Accept invite token → become member |
| 20 | `ListGroupMembers` | List all members of a group |
| 21 | `RemoveGroupMember` | Remove a member from a group |

---

## Requirements coverage

| Requirement | How |
|---|---|
| Clean architecture 20% | `domain → usecase → repository/handler` layering with interface boundaries |
| ≥12 gRPC endpoints 20% | 21 endpoints across Fandom / Thread / Message / Group |
| Message queue (NATS) 20% | `internal/nats` publishes events on create/delete; subscribes to admin events |
| DB + cache + migrations + transactions 20% | PostgreSQL via sqlx, Redis cache, `golang-migrate`, `BeginTxx` in `SetPinned` |
| Sending emails (SMTP) 10% | `internal/email` HTML template sent via Gmail/Microsoft SMTP on group invite |
| Unit + integration tests 10% | `test/unit` (mocked), `test/integration` (bufconn gRPC) |
| Bonus: frontend | separate service |
| Bonus: Grafana tracing/metrics | add OpenTelemetry + Prometheus exporters |

---

## Quick start

```bash
# 1. Start infrastructure (Postgres, Redis, NATS)
make docker-up

# 2. Copy env and fill SMTP credentials
cp .env.example .env

# 3. Run
make run

# 4. Test
make test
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
| `SMTP_PASSWORD` | `` | SMTP password / app password |
| `SMTP_FROM` | `` | Sender email address |
| `BASE_URL` | `http://localhost:3000` | Frontend URL for invite links |
| `LOG_LEVEL` | `info` | `debug` or `info` |
