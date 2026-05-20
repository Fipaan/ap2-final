# frontend

Next.js 14 frontend for the **Fandom Forum** project.

## Stack

- **Next.js 14** — App Router
- **TypeScript**
- **CSS Variables** — custom dark theme, no external UI library
- **js-cookie** — token storage

## Pages

| Route | Description |
|---|---|
| `/` | Home with featured fandoms |
| `/fandoms` | Browse all fandoms, create new |
| `/fandoms/[id]` | Fandom detail — threads & groups tabs |
| `/fandoms/[id]/threads/[threadId]` | Thread with messages |
| `/auth/login` | User login |
| `/auth/register` | User registration |
| `/admin` | Admin panel — approvals & moderation log |

## API Routes (built-in gateway)

Next.js Route Handlers proxy requests to the gRPC services' HTTP bridges:

| Prefix | Target |
|---|---|
| `/api/fandoms` | fandom-service |
| `/api/threads` | fandom-service |
| `/api/messages` | fandom-service |
| `/api/groups` | fandom-service |
| `/api/auth` | user-service |
| `/api/admin` | admin-service |

## Quick start

```bash
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000)

## Environment variables

Create `.env.local`:

```env
FANDOM_SERVICE_URL=http://localhost:8080
USER_SERVICE_URL=http://localhost:8081
ADMIN_SERVICE_URL=http://localhost:8082
```

These point to the HTTP gateways that each service exposes.
