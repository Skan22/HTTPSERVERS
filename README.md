# Chirpy

A Twitter-style JSON API server written in Go. Users sign up, log in, and post short messages ("chirps") of up to 140 characters.

## Why it's interesting

A compact, dependency-light example of a real-world HTTP backend using only the standard library `net/http` router plus:

- **Auth done properly**: Argon2id password hashing, short-lived JWT access tokens, revocable refresh tokens
- **Type-safe SQL** via [sqlc](https://sqlc.dev) on PostgreSQL, with [goose](https://github.com/pressly/goose) migrations
- **Webhook handling** with API-key auth (Polka payment upgrades users to "Chirpy Red")
- Profanity filtering, request metrics, and a health check

## Requirements

- Go 1.22+ (uses method-aware `ServeMux` patterns)
- PostgreSQL
- [goose](https://github.com/pressly/goose) (migrations)
- [sqlc](https://sqlc.dev) (only if you change the SQL)

## Setup

```bash
git clone https://github.com/Skan22/HTTPSERVERS.git
cd HTTPSERVERS

# 1. Create a database
createdb chirpy

# 2. Configure environment
cat > .env <<'EOF'
DB_URL="postgres://USER:PASS@localhost:5432/chirpy?sslmode=disable"
PLATFORM="dev"
JWT_SECRET="<output of: openssl rand -base64 64>"
POLKA_KEY="<any shared secret for the webhook>"
EOF

# 3. Run migrations
goose -dir sql/schema postgres "$DB_URL" up

# 4. Run the server (listens on :8080)
go run .
```

| Variable | Purpose |
|---|---|
| `DB_URL` | PostgreSQL connection string |
| `PLATFORM` | Set to `dev` to allow `POST /admin/reset` |
| `JWT_SECRET` | Signing key for access tokens |
| `POLKA_KEY` | API key the Polka webhook must send |

## API

Authenticated endpoints expect `Authorization: Bearer <token>`. The webhook expects `Authorization: ApiKey <POLKA_KEY>`.

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/api/users` | – | Create a user (`email`, `password`) |
| `PUT` | `/api/users` | JWT | Update own email / password |
| `POST` | `/api/login` | – | Returns user, JWT and refresh token |
| `POST` | `/api/refresh` | refresh token | Get a new JWT |
| `POST` | `/api/revoke` | refresh token | Revoke a refresh token |
| `POST` | `/api/chirps` | JWT | Create a chirp (max 140 chars) |
| `GET` | `/api/chirps` | – | List chirps. Query: `author_id=<uuid>`, `sort=asc\|desc` |
| `GET` | `/api/chirps/{chirpID}` | – | Get one chirp |
| `DELETE` | `/api/chirps/{chirpID}` | JWT | Delete own chirp |
| `POST` | `/api/polka/webhooks` | API key | `user.upgraded` event marks a user as Chirpy Red |
| `GET` | `/api/healthz` | – | Readiness check |
| `GET` | `/admin/metrics` | – | Page-hit counter for `/app/` |
| `POST` | `/admin/reset` | dev only | Wipe all users (and their chirps) and reset hits |

### Example

```bash
curl -X POST localhost:8080/api/users -d '{"email":"a@b.com","password":"hunter2"}'
TOKEN=$(curl -s -X POST localhost:8080/api/login -d '{"email":"a@b.com","password":"hunter2"}' | jq -r .token)
curl -X POST localhost:8080/api/chirps -H "Authorization: Bearer $TOKEN" -d '{"body":"Hello, world!"}'
curl 'localhost:8080/api/chirps?sort=desc'
```

## Project layout

```
main.go, chirps.go, users.go, login.go, ...   HTTP handlers and routing
internal/auth/                                 password hashing, JWT, token helpers
internal/database/                             sqlc-generated code (do not edit)
sql/schema/                                    goose migrations
sql/queries/                                   sqlc queries
```

After editing `sql/queries` or `sql/schema`, regenerate with `sqlc generate`.
