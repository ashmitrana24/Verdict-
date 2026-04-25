# ⚙️ Verdict Backend

High-performance Go backend for the Verdict CP platform.

## 🛠️ Core Technologies
- **Go 1.26**: Structured for high concurrency and performance.
- **Gin**: Minimalist, high-performance web framework.
- **GORM**: Type-safe ORM for PostgreSQL.
- **PostgreSQL 15**: Robust relational data storage.

## 🏗️ Architecture
The backend follows a modular monolith structure:
- `cmd/server`: Application entry point and server initialization.
- `internal/handlers`: HTTP controller logic.
- `internal/services`: Business logic and external API integrations (Codeforces).
- `internal/models`: Domain entities and database schema.
- `internal/database`: Connection pooling and migrations.

## 🚀 Quick Start

### 1. Environment Configuration
Create a `.env` file in this directory:
```env
PORT=8080
FRONTEND_URL=http://localhost:3000
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/verdict?sslmode=disable
```

### 2. Infrastructure
Start the PostgreSQL database:
```bash
docker-compose up -d
```

### 3. Run Application
```bash
go run cmd/server/main.go
```

## 📡 API Endpoints
| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/health` | Service health check |
| `POST` | `/api/handle` | Link a Codeforces handle |
| `GET` | `/api/roadmap` | Fetch the full roadmap |
| `GET` | `/api/topics/:slug` | Get problems for a topic |
| `POST` | `/api/progress/sync` | Manually trigger sync |
| `GET` | `/api/dashboard` | Get user dashboard stats |
