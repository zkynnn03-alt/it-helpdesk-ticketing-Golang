# Go backend

This directory is the Go backend. Laravel serves web routes, Inertia/React pages,
and acts as a thin presentation adapter, while Go owns 100% of runtime backend
operations: authentication/sessions, password-reset mailing, RBAC management,
guest ticket flows, public rate limiting, admin dashboard/reports/CSV export,
master data CRUD & uniqueness validation, appearance color maps, ticket
handling/locks/resolution/proof storage, activity logs, notifications, and
broadcast events, without changing the database schema or user-facing flows.

The Go server provides active categories, guest ticket creation and its success
receipt, public ticket-status lookup/search, admin dashboard and reports/CSV
export, CRUD for categories, priorities, statuses, and departments, admin
ticket listing and its filter options/detail, admin-created tickets, and
transactional admin ticket updates (status, priority, department, PIC, notes,
history, PIC locks, resolution, reopening resolved tickets, and ticket deletion). Guest ticket
creation writes notification, history, and activity-log records in the same
database transaction; admin ticket creation and updates/takeovers/resolutions/
reopens also record history and activity logs transactionally. Ticket deletion
removes the ticket, its histories, attachment rows, and related notifications,
and records the deletion activity atomically; Go then removes private proof
files and logs any filesystem cleanup failures. Resolution uploads, metadata
persistence, and private proof delivery are handled by Go. Laravel retains the
existing web routes and acts as a thin Inertia/proxy layer. It calls internal
admin endpoints server-to-server. Browser login and logout now use Go's
login/session/logout endpoints backed by revocable file sessions. Laravel
middleware validates the Go cookie and supplies the Go-derived identity,
roles, and permissions to existing Inertia pages; a Laravel-only session does
not grant access to admin pages. Password reset and user/role/permission
management remain Laravel-owned, and many admin APIs still accept the
transitional internal API key, so the backend migration is not complete.
Configure `AUTH_SESSION_DIR` on persistent storage; multi-instance deployments
need that directory shared between Go instances.

## Run

Install Go 1.24 or newer, then from this directory configure `.env` and run:

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
# Set DB_HOST, DB_PORT, DB_DATABASE, DB_USERNAME, and DB_PASSWORD for your MySQL.
go test ./...
go run ./cmd/server
```

The server listens on `127.0.0.1:6060` by default and loads `.env` from the
current directory; variables already set in the process environment take
precedence. Keeping it on loopback allows Laravel to call the API without
exposing the unauthenticated guest endpoints to the network. At startup it
verifies the MySQL connection using the existing database and does not create
or modify tables. Public ticket lookup only returns the ticket number, title,
category, public status/color, and created/resolved timestamps; it does not
return reporter identity, ticket description, or internal notes.
Ticket numbers use the existing `TKT-YYYYMMDD-NNNN` format.

Endpoints:

- `GET /api/v1/health`
- `POST /api/v1/auth/login` (JSON or form; sets an HttpOnly session cookie)
- `GET /api/v1/auth/session` (returns current user, roles, permissions, and CSRF token)
- `POST /api/v1/auth/logout` (requires the `X-CSRF-Token` header)
- `GET /api/v1/categories` (public rate-limited)
- `GET /api/v1/appearance/colors` (public rate-limited; status/priority badge hex map)
- `POST /api/v1/auth/password-reset/request` and `POST /api/v1/auth/password-reset/reset` (requires internal bearer API key; Go generates token, sends SMTP email, and resets password)
- `GET /api/v1/admin/dashboard` (requires the internal bearer API key)
- `GET /api/v1/admin/activity-logs?keyword={text}&user_id={id}&action={action}&date_from={date}&date_to={date}&page={page}` (requires the internal bearer API key)
- `GET /api/v1/admin/permissions?page={page}` (requires the internal bearer API key)
- `GET /api/v1/admin/notifications?user_id={id}&page={page}` and `GET /api/v1/admin/notifications/unread-count?user_id={id}` (requires the internal bearer API key)
- `PATCH /api/v1/admin/notifications/{notification_id}/read` and `PATCH /api/v1/admin/notifications/read-all` (JSON `user_id`, requires the internal bearer API key)
- `GET /api/v1/admin/reports?date_from={date}&date_to={date}` (requires the internal bearer API key)
- `GET /api/v1/admin/reports/export?date_from={date}&date_to={date}&printed_at={datetime}` (requires the internal bearer API key)
- `GET /api/v1/admin/master/{categories|priorities|statuses|departments}` (requires the internal bearer API key)
- `POST /api/v1/admin/master/{categories|priorities|statuses|departments}` (requires the internal bearer API key)
- `PUT /api/v1/admin/master/{categories|priorities|statuses|departments}/{id}` (requires the internal bearer API key)
- `DELETE /api/v1/admin/master/{categories|priorities|statuses|departments}/{id}` (requires the internal bearer API key)
- `GET /api/v1/admin/tickets` (requires an authenticated Go session or internal bearer API key)
- `GET /api/v1/admin/tickets/{id}` (requires an authenticated Go session or internal bearer API key)
- `GET /api/v1/admin/tickets/{id}/attachments/{attachment_id}` (requires an authenticated Go session with ticket-view permission; serves private resolution proofs only)
- `POST /api/v1/admin/tickets` (Go sessions require Superadmin or IT Staff and CSRF; the internal bearer key remains a migration bridge)
- `PUT /api/v1/admin/tickets/{id}` (requires an authenticated Go session or internal bearer API key)
- `POST /api/v1/admin/tickets/{id}/take-over` (requires the internal bearer API key)
- `POST /api/v1/admin/tickets/{id}/resolve` (multipart form with optional `proof_photo`; requires an authenticated Go session with ticket-edit permission)
- `POST /api/v1/admin/tickets/{id}/reopen` (requires the internal bearer API key)
- `DELETE /api/v1/admin/tickets/{id}` (requires the internal bearer API key)
- `POST /api/v1/tickets`
- `GET /api/v1/tickets?reporter_name={name}&page={page}`
- `GET /api/v1/tickets/{ticket_number}/receipt`
- `GET /api/v1/tickets/{ticket_number}`

Example:

```powershell
Invoke-RestMethod http://localhost:6060/api/v1/tickets/TKT-20261112-0001
```

Set the same non-empty `GO_BACKEND_API_KEY` in the root Laravel `.env` and
`backend/.env`. All admin APIs require both the internal bearer API key (when
configured) and a valid Go browser session with the required role/permission and
CSRF token. Configure `APP_URL` and `MAIL_*` in `backend/.env` for SMTP password
reset emails.

`TICKET_PROOF_DIRECTORY` must point to the same private storage root configured
for Laravel's `local` disk (by default `../storage/app/private` relative to
`backend/`). `TICKET_PROOF_MAX_KB` sets the upload limit (default `5120`, maximum
`51200`). Keep this directory private and persistent; for multiple Go instances
it must be shared. Existing files must remain available at their recorded paths.

Go session cookies use `AUTH_SESSION_LIFETIME` (default `2h`) and
`AUTH_REMEMBER_SESSION_LIFETIME` (default `720h`). Set `AUTH_COOKIE_SECURE=true`
when served over HTTPS. Session files are stored under
`AUTH_SESSION_DIR` (default `./storage/sessions` relative to this directory);
this path is ignored by Git and must be persistent in production. PIC assignment
locks use `TICKET_LOCK_MINUTES` (default `30`, allowed range `1`-`240`).
