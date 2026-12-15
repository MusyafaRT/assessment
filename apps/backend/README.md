# Assessment Backend

Go REST API for the Assessment & Learning platform, built with Gin, `pgx/v5`, `pgvector-go`, AES-256-GCM answer encryption, and Jina Embeddings (`jina-embeddings-v3`) for RAG document search.

## Directory Layout

```text
apps/backend/
├── cmd/
│   ├── migrate/          # Custom PostgreSQL migration CLI (up, down, status, create)
│   ├── seed/             # CLI seeder for creating/updating admin or instructor accounts
│   └── server/           # HTTP server entrypoint
├── docs/                 # Generated Swagger/OpenAPI files & schema docs
├── internal/
│   ├── auth/             # JWT token generation & validation
│   ├── config/           # Environment configuration loader
│   ├── crypto/           # AES-256-GCM encryption for answers & model answers
│   ├── database/         # pgxpool setup + pgvector type registration
│   ├── handler/          # Gin HTTP handlers + Swaggo annotations
│   ├── middleware/       # JWT auth & role-based access control
│   ├── model/            # Domain & response structs
│   ├── rag/              # UTF-8 text chunker & Jina Embeddings client
│   ├── repository/       # PostgreSQL queries (pgx/v5)
│   ├── router/           # Route definitions & dependency wiring
│   └── service/          # Business logic & validation
└── migrations/           # SQL up/down migration pairs
```

## Prerequisites

- **Go**: 1.26+
- **PostgreSQL**: 16+ with the `pgvector` extension installed.

> **Note on `pgvector` permissions:** If your application database user is not a superuser, enable the `vector` extension once as a Postgres superuser before running migrations:
>
> ```bash
> sudo -u postgres psql -d <db_name> -c "CREATE EXTENSION IF NOT EXISTS vector;"
> ```

## Environment Configuration

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

| Variable                   | Default                                         | Description                                                         |
| -------------------------- | ----------------------------------------------- | ------------------------------------------------------------------- |
| `PORT`                     | `8080`                                          | HTTP server port                                                    |
| `APP_ENV`                  | `development`                                   | Application environment label                                       |
| `BE_DATABASE_HOST`         | `localhost`                                     | PostgreSQL host                                                     |
| `BE_DATABASE_PORT`         | `5432`                                          | PostgreSQL port                                                     |
| `BE_DATABASE_USER`         | `user`                                          | PostgreSQL user                                                     |
| `BE_DATABASE_PASSWORD`     | `password`                                      | PostgreSQL password                                                 |
| `BE_DATABASE_NAME`         | `mydb`                                          | PostgreSQL database name                                            |
| `BE_DATABASE_SSLMODE`      | `prefer`                                        | PostgreSQL SSL mode                                                 |
| `BE_JWT_SECRET`            | `dev-secret-change-me`                          | JWT signing secret (change in production)                           |
| `BE_JWT_EXPIRY`            | `24h`                                           | JWT token lifetime                                                  |
| `BE_ENCRYPTION_KEY`        | _(dev fallback)_                                | 64-char hex (32-byte) AES-256-GCM key; **required** in `production` |
| `BE_JINA_API_KEY`          | `""`                                            | Jina AI API key for RAG embeddings                                  |
| `BE_JINA_BASE_URL`         | `https://api.jina.ai/v1/embeddings`             | Jina Embeddings API endpoint                                        |
| `BE_JINA_MODEL`            | `jina-embeddings-v3`                            | Embedding model name                                                |
| `BE_JINA_DIMENSIONS`       | `512`                                           | Vector dimensions (must match `vector(512)` column)                 |
| `BE_RAG_CHUNK_SIZE`        | `800`                                           | Max runes per document chunk                                        |
| `BE_RAG_CHUNK_OVERLAP`     | `120`                                           | Overlapping runes between consecutive chunks                        |
| `BE_OPENROUTER_API_KEY`    | `""`                                            | OpenRouter API key; **required** for AI assessment generation       |
| `BE_OPENROUTER_BASE_URL`   | `https://openrouter.ai/api/v1/chat/completions` | OpenRouter chat completions endpoint                                |
| `BE_OPENROUTER_MODEL`      | `""`                                            | Model slug (e.g. `openai/gpt-4o-mini`); **required** for AI         |
| `BE_OPENROUTER_SITE_URL`   | `""`                                            | Sent as `HTTP-Referer` header to OpenRouter                         |
| `BE_OPENROUTER_APP_NAME`   | `assessment-backend`                            | Sent as `X-Title` header to OpenRouter                              |
| `BE_OPENROUTER_TIMEOUT`    | `90s`                                           | HTTP timeout per LLM call                                           |
| `BE_OPENROUTER_MAX_TOKENS` | `4096`                                          | Default max output tokens                                           |

### `.env` Loading Precedence

`config.Load(env)` loads `.env.<env>` **first** (default `-env development`), and then `.env` for any variables not already set. If `.env.development` exists, its values take precedence over `.env`.

To load `.env` directly without `.env.development` overriding it, pass an `-env` name that has no corresponding `.env.<env>` file (e.g., `local`):

```bash
go run ./cmd/migrate -env local up
go run ./cmd/server -env local
```

## Database Migrations

```bash
# Check migration status
go run ./cmd/migrate -env local status

# Apply all pending migrations
go run ./cmd/migrate -env local up

# Rollback the last migration
go run ./cmd/migrate -env local down 1

# Create a new migration pair
go run ./cmd/migrate create <migration_name>

# Override connection string directly
go run ./cmd/migrate -dsn "postgresql://user:pass@localhost:5432/dbname?sslmode=disable" up
```

## Seeding an Admin Account

Use `cmd/seed` to create or update an admin (or `instructor`/`student`) account. The command is idempotent: if the email already exists, it updates the password, full name, and role.

```bash
go run ./cmd/seed -env local -email admin@example.com -password 'your-strong-password' -name 'Admin'
```

You can also provide `BE_ADMIN_EMAIL`, `BE_ADMIN_PASSWORD`, and `BE_ADMIN_NAME` via environment variables instead of flags.

## Running the Server & Swagger

```bash
go run ./cmd/server -env local
```

- **Health check**: `GET /api/health`
- **Swagger UI**: `http://localhost:8080/swagger/index.html`

To regenerate Swagger docs after modifying handler annotations:

```bash
swag init -g cmd/server/main.go -o docs
```

## API Overview

| Group                            | Endpoints                                                                                                                                                                                                                                    | Access                                                                 |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| **Auth & Users**                 | `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/users/me`                                                                                                                                                                       | Public / Authenticated                                                 |
| **Courses**                      | `GET /api/courses`, `GET /api/courses/:id`, `POST/PATCH/DELETE /api/courses`                                                                                                                                                                 | Authenticated (write: `instructor`/`admin`)                            |
| **Assessments**                  | `GET/POST/PATCH/DELETE /api/assessments`, `POST /:id/publish`, `POST /:id/new-version`                                                                                                                                                       | Authenticated (write: `instructor`/`admin`)                            |
| **Sections, Questions, Choices** | CRUD under `/api/assessments/:id/sections`, `/api/sections/:id/questions`, `/api/questions/:id/choices`                                                                                                                                      | `instructor`/`admin`                                                   |
| **Attempts & Grading**           | `POST /api/assessments/:id/attempts`, `GET /api/attempts`, `PUT /api/attempts/:id/answers`, `POST /api/attempts/:id/submit`, `POST /api/attempts/:id/answers/:answerId/grade`                                                                | Participant / `instructor`/`admin`                                     |
| **RAG Documents & Search**       | `POST /api/rag/documents` (multi-file upload), `POST /api/rag/documents/text` (JSON), `GET /api/rag/documents`, `GET /api/rag/documents/:id`, `POST /api/rag/documents/:id/reindex`, `DELETE /api/rag/documents/:id`, `POST /api/rag/search` | Read/Search: Authenticated; Write/Reindex/Delete: `instructor`/`admin` |
| **AI Question Generation**       | `POST /api/assessments/generate` — membuat assessment draft + section + soal + pilihan dari topik/materi/hasil RAG                                                                                                                           | `instructor`/`admin`                                                   |

### RAG Quick Examples

**1. Upload one or more files (`.txt`, `.md`, `.markdown`, `.pdf`, max 10 MiB each):**

```bash
curl -X POST http://localhost:8080/api/rag/documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "files=@./notes.md" \
  -F "files=@./modul.pdf"
```

**2. Ingest raw text via JSON:**

```bash
curl -X POST http://localhost:8080/api/rag/documents/text \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Modul 1: Aljabar Linear",
    "source_type": "markdown",
    "content": "Matriks identitas adalah matriks persegi dengan diagonal utama bernilai satu."
  }'
```

**3. Semantic Search:**

```bash
curl -X POST http://localhost:8080/api/rag/search \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "Apa itu matriks identitas?",
    "top_k": 5,
    "min_similarity": 0.3
  }'
```

### AI Generation Quick Example

Set `BE_OPENROUTER_API_KEY` and `BE_OPENROUTER_MODEL` (e.g. `openai/gpt-4o-mini`) first. The endpoint creates a **draft** assessment, so nothing is visible to participants until published.

```bash
curl -X POST http://localhost:8080/api/assessments/generate \
  -H "Authorization: Bearer $INSTRUCTOR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Kuis Aljabar Linear",
    "topic": "Operasi matriks dan determinan",
    "rag_query": "matriks identitas dan determinan",
    "num_questions": 5,
    "question_types": ["single_choice", "multiple_choice"],
    "difficulty": "medium",
    "language": "id",
    "points": 1
  }'
```

`source_text` can be used instead of (or together with) `rag_query` to supply material directly. If neither topic nor material is found, the request fails with a validation error; if OpenRouter is not configured, it returns `503`.

## Testing & Build

```bash
go test -race ./...
go build ./...
```
