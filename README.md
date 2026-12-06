# Assessment & Learning Platform

A full-stack learning and assessment platform featuring versioned quizzes/exams, encrypted answer storage, manual & automated grading, and **RAG (Retrieval-Augmented Generation) document search** powered by PostgreSQL `pgvector` and Jina Embeddings.

## Tech Stack

- **Backend (`apps/backend`)**: Go 1.26, Gin, `pgx/v5`, `pgvector-go`, JWT authentication, AES-256-GCM column encryption, Jina Embeddings (`jina-embeddings-v3`), Swaggo/Swagger.
- **Frontend (`apps/frontend`)**: Svelte 5, Vite, TypeScript, Tailwind CSS v4, TanStack Query & Table, `bits-ui`, Axios (`swagger-typescript-api`).
- **Database**: PostgreSQL 16+ with the `pgvector` extension.

## Repository Structure

```text
.
├── apps/
│   ├── backend/          # Go REST API, database migrations, Swagger docs
│   └── frontend/         # Svelte 5 web application
├── docs/
│   └── ui/               # Design system tokens & UI mockups
└── docker-compose.yml    # Containerized backend (8081) & frontend (3001)
```

## Quick Start

### 1. Local Development

1. **Database**: Ensure PostgreSQL 16+ is running with `pgvector` enabled on your target database:
   ```bash
   sudo -u postgres psql -d <your_db_name> -c "CREATE EXTENSION IF NOT EXISTS vector;"
   ```
2. **Backend**:
   ```bash
   cd apps/backend
   cp .env.example .env
   go run ./cmd/migrate -env local up
   go run ./cmd/server -env local
   ```
   See [apps/backend/README.md](apps/backend/README.md) for full backend configuration, `.env` precedence, and API details.

3. **Frontend**:
   ```bash
   cd apps/frontend
   npm install
   npm run dev
   ```
   See [apps/frontend/README.md](apps/frontend/README.md) for frontend scripts and setup.

### 2. Regenerating Frontend API Client

Whenever backend Swagger docs are updated (`swag init`), regenerate the typed TypeScript API client:

```bash
cd apps/frontend
npm run api:generate
```

### 3. Docker Compose

```bash
docker compose up --build
```

- **Backend API**: `http://localhost:8081` (mapped from container port `8080`)
- **Frontend**: `http://localhost:3001` (mapped from container port `80`)

## Documentation

- Backend setup, migrations, & RAG API: [apps/backend/README.md](apps/backend/README.md)
- Frontend setup: [apps/frontend/README.md](apps/frontend/README.md)
- Assessment database schema & business rules: [apps/backend/docs/assessment-schema.md](apps/backend/docs/assessment-schema.md)
