# Setup 

```sh
$ git clone https://github.com/tolik-tachyon/AP2_Final.git
$ cd AP2_Final/
$ go build -o nob
```

# Quick start

```bash
# 3. Fill in environment variables
$ cp .env.example .env

# 4. Run
$ ./nob -s-run -s <service-name> -dotenv

# 5. Test
$ ./nob -s-test -s <service-name> -dotenv
```

---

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

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `FANDOM_GRPC_PORT` | `50051` | gRPC listen port |
| `FANDOM_POSTGRES_DSN` | *(required)* | PostgreSQL connection string |
| `FANDOM_REDIS_ADDR` | `localhost:6379` | Redis address |
| `FANDOM_REDIS_PASSWORD` | `` | Redis password |
| `FANDOM_NATS_URL` | `nats://localhost:4222` | NATS server URL |
| `FANDOM_SMTP_HOST` | `smtp.gmail.com` | SMTP host |
| `FANDOM_SMTP_PORT` | `587` | SMTP port |
| `FANDOM_SMTP_USERNAME` | `` | SMTP login |
| `FANDOM_SMTP_PASSWORD` | `` | SMTP app password |
| `FANDOM_SMTP_FROM` | `` | Sender email address |
| `FANDOM_BASE_URL` | `http://localhost:3000` | Frontend URL for invite links |
| `FANDOM_LOG_LEVEL` | `info` | `debug` or `info` |

---

# user-service

Microservice for the **Fandom Forum** project. Handles user registration, authentication, email verification, session management, and user profiles.

---

## Architecture

```text
cmd/
  main.go            ← entrypoint, dependency wiring
internal/
  domain/            ← entities + repository/service interfaces
  usecase/           ← business logic (auth, user CRUD)
  repository/
    postgres/        ← PostgreSQL implementations
  grpc/handler/      ← gRPC request/response mapping
  nats/              ← NATS publisher
  cache/             ← Redis session / user cache
  email/             ← SMTP verification email sender
  middleware/        ← logging, recovery, request-id interceptors
  config/            ← env-based config loader (common, config)
  logger/            ← zap logger
migrations/          ← SQL migrations (init up/down)
proto/
  user.proto         ← Protobuf service definitions
  userpb/            ← Generated Go gRPC code
test/
  unit/              ← Auth and user usecase unit tests
  integration/       ← gRPC handler integration setup & tests
  mocks/             ← Mock repository / usecase generation
```

---

## gRPC Endpoints

| # | RPC | Description |
| --- | --- | --- |
| 1 | `Register` | Register a new user |
| 2 | `VerifyEmail` | Verify user email using token |
| 3 | `Login` | Authenticate user and create session |
| 4 | `Logout` | Invalidate active session token |
| 5 | `ValidateToken` | Parse and check JWT/session validity |
| 6 | `GetUser` | Get user profile by ID |
| 7 | `UpdateUser` | Update username / email |
| 8 | `DeleteUser` | Remove user profile |
| 9 | `ListUsers` | Paginated list of users |
| 10 | `GetUserByUsername` | Lookup profile by exact username |
| 11 | `GetUserByEmail` | Lookup profile by exact email |
| 12 | `ResendVerification` | Trigger a new email verification token |

---

## Prerequisites

* Go 1.22+
* PostgreSQL
* Redis
* NATS (`nats-server`)

---

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `USER_BASE_URL` | `http://localhost:3000` | Frontend URL for verification links |
| `USER_GRPC_PORT` | `50052` | gRPC listen port |
| `USER_POSTGRES_DSN` | *(required)* | PostgreSQL connection string |
| `USER_REDIS_ADDR` | `localhost:6379` | Redis address |
| `USER_REDIS_PASSWORD` | `` | Redis password |
| `USER_NATS_URL` | `nats://localhost:4222` | NATS server URL |
| `USER_JWT_SECRET` | *(required)* | Secret token signing key |
| `USER_JWT_EXPIRE_HOURS` | `72` | Token duration in hours |
| `USER_SMTP_HOST` | `smtp.gmail.com` | SMTP host |
| `USER_SMTP_PORT` | `587` | SMTP port |
| `USER_SMTP_USERNAME` | `` | SMTP login |
| `USER_SMTP_PASSWORD` | `` | SMTP app password |
| `USER_SMTP_FROM` | `` | Sender email address |
| `USER_LOG_LEVEL` | `info` | `debug` or `info` |

---

# admin-service

Microservice for the **Fandom Forum** project. Handles administrative authentication, fandom content approvals, and system moderation actions (user/message deletions).

---

## Architecture

```text
cmd/
  main.go            ← entrypoint, dependency wiring
internal/
  domain/            ← entities + repository/service interfaces
  usecase/           ← business logic (admin auth, approvals, moderation)
  repository/
    postgres/        ← PostgreSQL implementations
  grpc/handler/      ← gRPC request/response mapping
  nats/              ← NATS publisher + subscriber (moderation sync)
  cache/             ← Redis token cache
  middleware/        ← logging, recovery, request-id interceptors
  config/            ← env-based config loader
  logger/            ← zap logger
migrations/          ← SQL migrations (init up/down)
proto/
  admin.proto        ← Protobuf service definitions
  adminpb/           ← Generated Go gRPC code
test/
  unit/              ← Admin business logic unit tests
  integration/       ← Admin gRPC interface integration tests
  mocks/             ← Mock generation for unit isolation

```

---

## gRPC Endpoints

| # | RPC | Description |
| --- | --- | --- |
| 1 | `Login` | Authenticate administrator |
| 2 | `Logout` | Invalidate admin token |
| 3 | `ValidateToken` | Verify admin authentication status |
| 4 | `CreateAdmin` | Provisions a new admin account |
| 5 | `GetAdmin` | Retrieve admin profile details |
| 6 | `ListAdmins` | Paginated listing of system admins |
| 7 | `ApproveFandom` | Accept and publish a requested fandom |
| 8 | `RejectFandom` | Deny and log a fandom creation request |
| 9 | `ListApprovals` | Paginated review log of fandom approvals |
| 10 | `DeleteUser` | Administrative forced user ban/deletion |
| 11 | `DeleteMessage` | Administrative forced message removal |
| 12 | `ListActions` | Audit log of all completed moderation actions |

---

## Prerequisites

* Go 1.22+
* PostgreSQL
* Redis
* NATS (`nats-server`)

---

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `ADMIN_GRPC_PORT` | `50053` | gRPC listen port |
| `ADMIN_POSTGRES_DSN` | *(required)* | PostgreSQL connection string |
| `ADMIN_REDIS_ADDR` | `localhost:6379` | Redis address |
| `ADMIN_REDIS_PASSWORD` | `` | Redis password |
| `ADMIN_NATS_URL` | `nats://localhost:4222` | NATS server URL |
| `ADMIN_JWT_SECRET` | *(required)* | Secret administration token signing key |
| `ADMIN_JWT_EXPIRE_HOURS` | `72` | Administrative session expiration hours |
| `ADMIN_LOG_LEVEL` | `info` | `debug` or `info` |
