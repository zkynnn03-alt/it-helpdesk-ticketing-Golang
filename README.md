# IT Helpdesk Ticketing System

An internal IT helpdesk ticketing web application for reporting, triaging, tracking, and resolving workplace IT issues. It pairs a **Go HTTP API** (owning authentication, RBAC, business rules, database transactions, notifications, activity logs, and private proof storage) with a **Laravel 13 + Inertia.js v3 + React 19** web host for routing and UI rendering.

> **Live Demo:** Not deployed yet *(designed for internal/local deployment — add your URL here once hosted).*
>
> **Screenshots:** *(Add screenshots under `docs/screenshots/` and embed them here, e.g. `![Guest Home](docs/screenshots/guest-home.png)`.)*

---

## Table of Contents

- [What the App Does](#what-the-app-does)
- [Tech Stack](#tech-stack)
- [Architecture & Design Notes](#architecture--design-notes)
- [Folder Structure](#folder-structure)
- [Prerequisites](#prerequisites)
- [Local Setup](#local-setup)
- [Environment Configuration](#environment-configuration)
- [Running the App](#running-the-app)
- [API Overview](#api-overview)
- [Testing & Code Quality](#testing--code-quality)
- [Documentation](#documentation)
- [Security Notes](#security-notes)
- [License](#license)

---

## What the App Does

The system separates the experience for employees reporting issues (**Guest**) and the IT team managing them (**Superadmin / IT Staff / Pemantau**):

| Role | Capabilities |
| --- | --- |
| **Guest (Employee)** | Submit IT tickets without logging in, pick a category, receive a unique ticket number (`TKT-YYYYMMDD-NNNN`), and look up public ticket status safely without exposing internal notes or other users' private details. |
| **IT Staff** | View and handle tickets, set priority/status/PIC with temporary ticket locks, add handling notes, resolve tickets with optional private proof-photo uploads, and create tickets on behalf of employees who report via chat/phone/walk-in. |
| **Superadmin** | All IT Staff actions plus ticket take-over, reopening resolved tickets, ticket deletion (with atomic cleanup of history/attachments/notifications), dashboard metrics, reports & CSV export, master data CRUD (categories, priorities, statuses, departments), user/role/permission management (RBAC), notifications, and activity logs. |

---

## Tech Stack

| Layer | Technology |
| --- | --- |
| **Backend API** | Go 1.24+ (`net/http`, `database/sql`, `go-sql-driver/mysql`, `godotenv`, `golang.org/x/crypto`) |
| **Web Host / Adapter** | PHP 8.3+, Laravel 13, Inertia.js v3, Laravel Fortify, Spatie Laravel Permission |
| **Frontend** | React 19, TypeScript, Tailwind CSS v4, Radix UI, Lucide Icons, Vite 8 |
| **Database** | MySQL 8.0+ (shared schema managed by Laravel migrations; Go reads/writes without altering schema) |
| **Realtime Broadcast** | Go event publisher supporting `reverb`, `pusher`, `ably`, `redis`, `log`, and `null` (Laravel Echo / Pusher JS client) |
| **Testing & Tooling** | Go `testing` + `go-sqlmock`, Pest 4, PHPStan (Larastan), Laravel Pint, Vite+ (`vp check`), TypeScript (`tsc`) |

---

## Architecture & Design Notes

```mermaid
flowchart LR
    Browser["Browser (React 19 / Inertia v3)"]
    Laravel["Laravel 13 (web routes, Inertia host, thin adapter)"]
    Go["Go API (127.0.0.1:6060 — auth, RBAC, domain, DB, files, mail)"]
    MySQL[("MySQL 8")]
    Files["Private Proof Storage"]
    Mail["SMTP Mail Server"]

    Browser -->|"Web routes & Inertia pages"| Laravel
    Laravel -->|"HTTP proxy (session cookie + API key)"| Go
    Go --> MySQL
    Go --> Files
    Go --> Mail
```

Why it is structured this way:

1. **Incremental hybrid migration without breaking the UI.** Keeping Laravel as the Inertia/React web host preserves all existing Indonesian URL routes (`/buat-tiket`, `/cek-status`, `/admin/tiket`, etc.), frontend components, and UX flows while moving runtime backend ownership into a dedicated Go service.
2. **Single source of truth for schema.** Laravel migrations and seeders define and evolve the MySQL schema. The Go backend adopts that existing schema directly and never runs DDL/migrations at startup, eliminating schema drift during migration.
3. **Loopback Go service + dual authentication bridge.** The Go API binds to `127.0.0.1:6060` by default so it is not directly exposed to the public network. User identity comes from revocable, HttpOnly Go file-backed sessions (`AUTH_SESSION_DIR`) with CSRF token protection on mutations. Laravel calls internal admin endpoints server-to-server using a shared `GO_BACKEND_API_KEY` bearer token plus the validated Go session context.
4. **Transactional domain consistency.** Critical ticket actions (guest creation, admin updates, take-overs, resolutions, reopens, deletions) write ticket changes, `ticket_histories`, notifications, and `activity_logs` inside a single MySQL transaction so audit records never silently drift from ticket state.
5. **Safe Guest boundaries.** Guest users cannot upload files, and public ticket lookups only return non-sensitive fields (ticket number, title, category, public status/color, created/resolved timestamps)—never reporter identity, raw description, or internal notes.
6. **Private proof storage shared safely.** Resolution proof photos are stored outside the public web root (`TICKET_PROOF_DIRECTORY`, defaulting to `../storage/app/private` relative to `backend/`) and served only through authenticated Go endpoints after permission checks.
7. **Feature-flagged rollback safety.** Environment toggles in root `.env` (`GO_BACKEND_ADMIN_TICKET_UPDATES`, `GO_BACKEND_ADMIN_DASHBOARD`, `GO_BACKEND_ADMIN_REPORTS`, `GO_BACKEND_ADMIN_MASTER_DATA`) let teams switch individual areas back to Laravel fallback paths during rollout verification. See [`PLAN.md`](PLAN.md) for the migration status and roadmap.

---

## Folder Structure

```text
.
├── app/
│   ├── Http/
│   │   ├── Controllers/
│   │   │   ├── Admin/               # Dashboard, tickets, master data, reports, RBAC, logs, notifications
│   │   │   ├── Auth/                # GoSessionController & GoPasswordResetController bridges
│   │   │   ├── GuestController.php  # Guest landing page
│   │   │   └── TicketController.php # Guest create, receipt, status lookup
│   │   └── Middleware/              # GoSessionContext, RequireGoSession, CheckRole, CheckPermission, Inertia
│   ├── Models/                      # Eloquent models (schema reference & legacy fallbacks)
│   ├── Services/
│   │   └── GoHelpdeskApi.php        # HTTP client adapter calling the Go backend
│   └── Support/                     # Appearance colors, status workflow & normalizer
├── backend/                         # Go HTTP API module (separate go.mod)
│   ├── cmd/server/main.go           # Server wiring, graceful shutdown, DB/session/storage init
│   ├── internal/
│   │   ├── auth/                    # File-backed revocable session store
│   │   ├── broadcast/               # Realtime publisher (reverb/pusher/ably/redis/log/null)
│   │   ├── delivery/http/           # Router, auth, RBAC, proof upload/serving, password reset mailer
│   │   ├── repository/              # MySQL queries, transactions, domain validation
│   │   └── usecase/                 # Placeholder (kept minimal; logic lives in repo/handlers)
│   ├── pkg/config/config.go         # Typed environment configuration loader
│   ├── .env.example                 # Go backend env template
│   ├── go.mod
│   └── README.md                    # Detailed Go endpoint & configuration reference
├── database/
│   ├── factories/
│   ├── migrations/                  # Authoritative MySQL schema migrations
│   └── seeders/                     # Categories, priorities, statuses, departments, roles, permissions, admin user
├── resources/js/
│   ├── components/                  # Reusable UI components (Radix, badges, notifications)
│   ├── layouts/                     # guest-layout, admin-layout, auth-layout
│   └── pages/
│       ├── guest/                   # home, create-ticket, ticket-success, check-status, ticket-status
│       ├── admin/                   # dashboard, tickets, master, report, notifications, users, roles, permissions, activity-logs
│       └── auth/                    # login, forgot-password, reset-password
├── routes/web.php                   # Web & Inertia route definitions
├── tests/                           # Pest feature & unit tests
├── .github/workflows/tests.yml      # CI pipeline (PHP 8.3, Node 22, composer ci:check)
├── PRD.md                           # Product Requirements Document
├── PLAN.md                          # Go migration plan & architecture notes
└── design-brief-helpdesk.md         # UI/UX design tokens & principles
```

---

## Prerequisites

- **Go** `1.24+`
- **PHP** `8.3+` (with `pdo_mysql`, `mbstring`, `openssl`, `curl`, `zip` extensions)
- **Composer** `2.x`
- **Node.js** `22+` (or `18+`) and **npm**
- **MySQL** `8.0+` (required for running the Go backend and Laravel together)

---

## Local Setup

### 1. Clone the repository

```bash
git clone https://github.com/zkynnn03-alt/it-helpdesk-ticketing-Golang.git
cd it-helpdesk-ticketing-Golang
```

### 2. Install PHP & Frontend dependencies

```bash
composer install
npm install
```

### 3. Configure environment files

Copy both example environment files (never commit your actual `.env` files):

```bash
# Root (Laravel)
cp .env.example .env
php artisan key:generate

# Go backend
cp backend/.env.example backend/.env
```

On Windows PowerShell:

```powershell
Copy-Item .env.example .env
php artisan key:generate
Copy-Item backend\.env.example backend\.env
```

### 4. Create the MySQL database

```sql
CREATE DATABASE db_it_helpdesk_golang CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 5. Update `.env` and `backend/.env`

Make sure both files point to the **same MySQL database** and share the **same non-empty `GO_BACKEND_API_KEY`**.

Generate a random secret key, for example:

```bash
# Cross-platform (with Node)
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
```

See [Environment Configuration](#environment-configuration) below for the required variables.

### 6. Run migrations & seeders

```bash
php artisan migrate --seed
```

Seeders create:
- Default categories, priorities, statuses, and departments
- Roles (`Superadmin`, `IT Staff`, `Pemantau`) and permissions
- A **local-development** Superadmin account (`UserSeeder`):
  - Email: `admin@helpdesk.local`
  - Password: `password123`

> **Warning:** Change or remove the default seeded password immediately in any non-local environment.

---

## Environment Configuration

### Root `.env` (key settings)

```env
APP_ENV=local
APP_DEBUG=true
APP_URL=http://127.0.0.1:8000

DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=db_it_helpdesk_golang
DB_USERNAME=root
DB_PASSWORD=

GO_BACKEND_URL=http://127.0.0.1:6060
GO_BACKEND_API_KEY=replace-with-your-shared-secret
GO_BACKEND_ADMIN_TICKET_UPDATES=true
GO_BACKEND_ADMIN_DASHBOARD=true
GO_BACKEND_ADMIN_REPORTS=true
GO_BACKEND_ADMIN_MASTER_DATA=true

BROADCAST_CONNECTION=log
MAIL_MAILER=log
```

### `backend/.env` (key settings)

```env
HTTP_ADDR=127.0.0.1:6060
GO_BACKEND_API_KEY=replace-with-your-shared-secret
APP_ENV=local

AUTH_SESSION_DIR=./storage/sessions
AUTH_COOKIE_SECURE=false
TICKET_LOCK_MINUTES=30
TICKET_PROOF_DIRECTORY=../storage/app/private
TICKET_PROOF_MAX_KB=5120

DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=db_it_helpdesk_golang
DB_USERNAME=root
DB_PASSWORD=

APP_URL=http://127.0.0.1:8000
MAIL_HOST=127.0.0.1
MAIL_PORT=2525
MAIL_ENCRYPTION=starttls
```

> Use `AUTH_COOKIE_SECURE=true` in production over HTTPS, and set `BROADCAST_CONNECTION` (plus matching `REVERB_*` / `PUSHER_*` / `ABLY_KEY` / `REDIS_*` vars) if you enable realtime WebSocket broadcasts.

---

## Running the App

Open three terminals and start each process:

```bash
# Terminal 1 — Go backend API (http://127.0.0.1:6060)
cd backend
go run ./cmd/server

# Terminal 2 — Laravel web server (http://127.0.0.1:8000)
php artisan serve

# Terminal 3 — Vite dev server (frontend HMR)
npm run dev
```

To build frontend assets for production instead of running Vite in dev mode:

```bash
npm run build
```

Key local URLs:

| URL | Description |
| --- | --- |
| `http://127.0.0.1:8000` | Guest home (submit ticket / check status) |
| `http://127.0.0.1:8000/login` | Admin login |
| `http://127.0.0.1:8000/admin/dashboard` | Admin dashboard |
| `http://127.0.0.1:6060/api/v1/health` | Go API health check |

---

## API Overview

All Go backend routes are prefixed with `/api/v1`. Selected endpoints:

- **Health & Public:** `GET /health`, `GET /categories`, `GET /appearance/colors`
- **Guest Tickets:** `POST /tickets`, `GET /tickets?reporter_name=...`, `GET /tickets/{ticket_number}`, `GET /tickets/{ticket_number}/receipt`
- **Auth & Sessions:** `POST /auth/login`, `GET /auth/session`, `POST /auth/logout`, `POST /auth/password-reset/request`, `POST /auth/password-reset/reset`
- **Admin Tickets:** `GET/POST /admin/tickets`, `GET/PUT/DELETE /admin/tickets/{id}`, `POST /admin/tickets/{id}/{take-over|resolve|reopen}`, `GET /admin/tickets/{id}/attachments/{attachment_id}`
- **Admin Operations:** `GET /admin/dashboard`, `GET /admin/reports`, `GET /admin/reports/export`, `GET /admin/activity-logs`, `GET /admin/permissions`, CRUD `/admin/master/{categories|priorities|statuses|departments}`, notifications & RBAC endpoints

For full endpoint contracts, auth requirements, and flags, see [`backend/README.md`](backend/README.md).

---

## Testing & Code Quality

```bash
# Go backend tests
cd backend && go test ./...

# Laravel & PHP checks (Pint lint + PHPStan + Pest tests)
composer test

# Frontend lint/format & TypeScript checks
npm run check
npm run types:check

# Full CI check (matches .github/workflows/tests.yml)
composer ci:check
```

---

## Documentation

- [`PRD.md`](PRD.md) — Product requirements, roles, and business rules
- [`PLAN.md`](PLAN.md) — Hybrid Go migration plan and ownership matrix
- [`design-brief-helpdesk.md`](design-brief-helpdesk.md) — Visual tokens and UX guidelines
- [`backend/README.md`](backend/README.md) — Go API details and configuration reference

---

## Security Notes

- Keep `.env`, `.env.*` (except `.env.example`), `backend/storage/`, uploaded private proofs, local SQL/SQLite dumps, and API keys out of Git (already configured in `.gitignore` and `backend/.gitignore`).
- Always generate unique values for `APP_KEY` and `GO_BACKEND_API_KEY` per environment.
- Change the default seeded admin password before deploying anywhere shared or reachable on a network.
- Keep the Go backend behind localhost or a private internal network and enforce HTTPS (`AUTH_COOKIE_SECURE=true`) in production.

---

## License

This project is open-sourced under the [MIT License](LICENSE).
