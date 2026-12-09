# StockPilot

**StockPilot** is a full-stack Inventory & Business Management SaaS built with a **Go (Golang) Modular Monolith** backend, **React + TypeScript + Tailwind CSS** frontend, **PostgreSQL** primary database, and **Redis** for caching and distributed rate limiting.

---

## Key Features

- **Role-Based Access Control (RBAC)**: `ADMIN`, `MANAGER`, and `STAFF` roles enforced via JWT authentication and middleware.
- **Authentication & Security**: `bcrypt` password hashing, short-lived JWT access tokens, rotating refresh tokens (HttpOnly cookies), CORS allowlist, security headers, and Redis-backed rate limiting.
- **Product, Category & Supplier Management**: Paginated, searchable, filterable, and sortable product catalogue with Redis cache-aside caching and automatic generation-based invalidation.
- **Transactional Inventory Tracking**: Immutable `stock_movements` audit log (`STOCK_IN`, `STOCK_OUT`, `SALE`, `ADJUSTMENT`, `RETURN`) with row-level locking (`SELECT ... FOR UPDATE`) and automatic `LOW_STOCK` notifications.
- **Atomic Sales Checkout & Cancellation**: Server-side price/total calculation, deterministic row locking to prevent concurrent overselling, and transactional sale cancellation with stock restoration.
- **Analytics & Notifications**: Business KPIs, daily sales trends, category inventory valuation, top-selling products, stock alerts, and per-user notification management.
- **Operations & Recovery**: Multi-stage Docker builds, GitHub Actions CI pipeline, and automated `pg_dump` / `pg_restore` backup & RTO validation scripts.

---

## System Architecture

```mermaid
flowchart TD
    U[Users / Browser] -->|HTTPS / JSON| FE[React + TypeScript + Tailwind UI]
    FE -->|/api/v1/*| API[Go REST API - Chi Router]
    API --> MW[Middleware: CORS, Security, Rate Limit, JWT Auth, RBAC]
    MW --> SVC[Modular Monolith Services]
    SVC -->|pgx/v5 + Goose| PG[(PostgreSQL 16)]
    SVC -->|Cache-Aside & Rate Limit| RD[(Redis 7)]
```

---

## Database Schema (ER Diagram)

```mermaid
erDiagram
    users ||--o{ refresh_tokens : has
    users ||--o{ sales : records
    users ||--o{ stock_movements : performs
    users ||--o{ notifications : receives
    categories ||--o{ products : categorizes
    suppliers ||--o{ products : supplies
    products ||--o{ stock_movements : tracks
    products ||--o{ sale_items : included_in
    sales ||--o{ sale_items : contains
```

---

## Project Structure

```text
StockPilot/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go          # API server entrypoint
│   │   └── seed/main.go         # Initial ADMIN & sample data seeder
│   ├── internal/
│   │   ├── analytics/           # Dashboard KPIs, sales, inventory, alerts
│   │   ├── auth/                # Register, login, refresh rotation, logout
│   │   ├── cache/               # Redis client, generation cache, rate limiter
│   │   ├── category/            # Category CRUD + delete guard
│   │   ├── config/              # Environment configuration loader
│   │   ├── database/            # pgxpool connection + Goose migration runner
│   │   ├── health/              # /health, /live, /ready, /deep
│   │   ├── inventory/           # Transactional stock-in/out/adjust/return
│   │   ├── middleware/          # CORS, logging, security, rate limit, auth, RBAC
│   │   ├── notification/        # User notifications & unread counts
│   │   ├── product/             # Product CRUD + Redis cache-aside
│   │   ├── response/            # Standard JSON response envelope
│   │   ├── router/              # Chi /api/v1 route registration
│   │   ├── sale/                # Atomic checkout & cancellation
│   │   ├── supplier/            # Supplier CRUD & deactivation
│   │   └── user/                # Employee management & soft-deactivation
│   ├── migrations/              # Embedded Goose SQL migrations
│   ├── tests/                   # End-to-end integration & concurrency tests
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── components/          # Reusable UI components
│   │   ├── context/             # AuthContext
│   │   ├── layouts/             # Responsive sidebar DashboardLayout
│   │   ├── pages/               # Dashboard, Products, Categories, Suppliers, Inventory, Sales, Reports, Notifications, Users, Settings, Login
│   │   ├── services/            # Axios client with 401 refresh interceptor
│   │   └── types/               # TypeScript domain types
│   ├── nginx.conf
│   └── Dockerfile
├── scripts/
│   ├── backup.sh                # Automated pg_dump -Fc backup with retention
│   └── restore-test.sh          # Automated pg_restore verification & RTO check
├── docs/
│   └── openapi.yaml             # OpenAPI 3.0 specification
├── .github/workflows/ci.yml     # GitHub Actions CI pipeline
└── docker-compose.yaml          # Full-stack local orchestration
```

---

## Getting Started

### 1. Environment Configuration

Copy `.env.example` to `.env` and update secrets as needed:

```bash
cp .env.example .env
```

### 2. Run with Docker Compose

```bash
docker compose up --build -d
```

- Frontend: `http://localhost:3000`
- Backend API: `http://localhost:8080/api/v1/health`

### 3. Run Locally (Development)

Start PostgreSQL and Redis, then run the backend and frontend:

```bash
# Seed initial admin user (default: admin@stockpilot.local / Admin1234!)
cd backend
go run ./cmd/seed

# Start Go API server
go run ./cmd/api
```

In a separate terminal:

```bash
cd frontend
npm install
npm run dev
```

Frontend dev server runs at `http://localhost:5173` and proxies `/api` to `http://localhost:8080`.

---

## Testing

### Backend Unit & Integration Tests

```bash
cd backend
go test -race ./...
```

To run the integration and concurrent oversell tests against PostgreSQL and Redis:

```bash
TEST_DATABASE_URL="postgres://stockpilot:change-me@localhost:5432/stockpilot?sslmode=disable" \
TEST_REDIS_URL="redis://localhost:6379" \
go test -race -v ./tests/...
```

### Frontend Tests & Build

```bash
cd frontend
npm run lint
npx vitest run
npm run build
```

---

## Backup & Recovery

Create a compressed PostgreSQL backup (`pg_dump -Fc`) with 14-day retention:

```bash
./scripts/backup.sh
```

Validate recovery into a disposable database and measure restore duration (RTO):

```bash
./scripts/restore-test.sh
```

---

## API Documentation

See [docs/openapi.yaml](docs/openapi.yaml) for the OpenAPI 3.0 specification covering all `/api/v1` modules (`auth`, `users`, `products`, `categories`, `suppliers`, `inventory`, `sales`, `analytics`, `notifications`, and `health`).

