## Club Management System

This repository contains the backend (Go + Gin + GORM) and a Vue 3 + TypeScript frontend for a club management system. It supports:

- User management with roles (Admin, Superuser, Member)
- Role-based access control (RBAC)
- Event management
- Team management per event
- Reimbursement and receipt tracking

The project is structured as a Go module under `mcsys` with a separate `web` frontend.

---

## Project Structure

```text
club-management-system/
├── mcsys/
│   ├── cmd/server/main.go      # API server entrypoint
│   ├── go.mod
│   ├── internal/
│   │   ├── config/             # Configuration loading
│   │   ├── controllers/        # HTTP handlers (Gin)
│   │   ├── database/db.go      # DB connection setup (GORM)
│   │   ├── middlewares/        # Auth & RBAC middleware
│   │   ├── models/             # GORM models (User, Role, Event, Team, ...)
│   │   ├── repositories/       # Data access layer
│   │   ├── router/router.go    # Route definitions
│   │   └── services/           # Business logic
│   └── migrations/             # (Optional) SQL migrations
└── web/
        ├── src/
        │   ├── api/axios.ts        # Axios instance with JWT header
        │   ├── components/Sidebar.vue
        │   ├── layouts/MainLayout.vue
        │   ├── router/index.ts     # Vue Router configuration
        │   ├── stores/auth.ts      # Auth store (Pinia)
        │   ├── types/index.ts      # Shared TypeScript types
        │   └── views/              # Pages (Login, Users, Events, Reimbursements)
        └── package.json
    ```

    ---

    ## Backend Overview (Go / Gin / GORM)

    ### Models

    Located in `mcsys/internal/models/`:

    - `users.go` – user accounts, linked to a `Role`.
    - `roles.go`, `permissions.go`, `permission_roles.go` – RBAC model.
    - `events.go` – events with time, related `Teams`, `Transactions`, and `Reimbursements`.
    - `teams.go` – teams belonging to a single event.
    - `team_users.go` – many‑to‑many relation between users and teams.
    - `transactions.go` – transactions tied to an event.
    - `reimbursements.go` – reimbursement requests with amount, status, type, purpose.
    - `receipts.go` – uploaded receipts linked to reimbursements.

    ### Layers

### Layers

- **Repositories** (`mcsys/internal/repositories/`)
    - Encapsulate DB access using GORM.
    - Example: `users_repository.go`, `events_repository.go`, `reimbursements_repository.go`, etc.

- **Services** (`mcsys/internal/services/`)
    - Business logic on top of repositories.
    - Example: user password update rules, event deletion cascade (teams, members, reimbursements, receipts, transactions).

- **Controllers** (`mcsys/internal/controllers/`)
    - Gin HTTP handlers exposing REST endpoints.
    - Examples:
        - `users_controller.go` – `/api/v1/users`
        - `events_controller.go` – `/api/v1/events`
        - `teams_controller.go` – `/api/v1/teams`
        - `team_users_controller.go` – `/api/v1/team-users`
        - `reimbursements_controller.go` – `/api/v1/reimbursements`
        - `receipts_controller.go` – `/api/v1/receipts`

- **Router** (`mcsys/internal/router/router.go`)
    - Registers all routes under `/api/v1`.
    - Public route: `POST /api/v1/login`.
    - Protected routes use:
        - `AuthMiddleware` – validates JWT and loads user.
        - `RBACMiddleware` – enforces permissions per resource/action (e.g. `users:read`).

---

## Frontend Overview (Vue 3 + TS)

The frontend lives under `web/` and is built with Vite, Vue 3 (Composition API), TypeScript and Pinia.

### Main Pieces

- `src/main.ts` – bootstraps the Vue app, router, and Pinia.
- `src/router/index.ts` – routes:
    - `/login` – login page.
    - `/` – protected area with `MainLayout`.
        - `home` – dashboard (placeholder).
        - `/users` – user management (Admin only).
        - `/events` – event & team management.
        - `/reimbursements` – reimbursement management.
- `src/stores/auth.ts` – auth store:
    - Handles login, logout, token persistence, `isAuthenticated`, `isAdmin` flags.
    - Fetches current user from `/api/v1/me` (or equivalent) using stored JWT.
- `src/api/axios.ts` – configured Axios instance:
    - `baseURL: http://localhost:8080/api/v1`
    - Attaches `Authorization: Bearer <token>` header from `localStorage`.

### Views

- `Login.vue`
    - Simple login form (account + password).
    - On success, stores JWT via `authStore` and redirects to `/`.

- `UserManagement.vue`
    - Admin-only.
    - Lists users with ID, name, account, school, role.
    - Modal to add/edit users.
    - When editing, a blank password leaves the existing hash unchanged (handled in backend service).

- `EventManagement.vue`
    - Lists events with ID, name, description, time, and associated teams.
    - Modal to create/edit events.
    - Inside the event modal:
        - Manage teams (name, budget) for that event.
        - For each team, open a sub‑modal to assign members (users) via checkboxes.
    - Syncs teams and team members through `/teams` and `/team-users` APIs.

- `ReimbursementManagement.vue`
    - Lists reimbursements with content, amount, type, status, adder, event, and team.
    - Modal to create/edit reimbursements:
        - Choose event, then team filtered by event.
        - Set status (`Pending`, `Approved`, `Rejected`, `Paid`).

### Layout & Styling

- `layouts/MainLayout.vue`
    - Main app shell: sidebar + content area.

- `components/Sidebar.vue`
    - Navigation links: Dashboard, User Management (admin only), Events, Reimbursements.
    - Shows current user name and role.
    - Logout button that clears auth state and routes to `/login`.

- `src/style.css` and view‑scoped styles unify:
    - Light background, dark text for content.
    - Dark inputs with white text inside modals.

---

## Running the Backend

From the repo root:

```bash
cd mcsys
go run ./cmd/server
```

The server will start (by default) on `http://localhost:8080` with the API under `/api/v1`.

You will need a PostgreSQL database (or the DB configured in `internal/config`) and run any required migrations in `mcsys/migrations` before first use.

---

## Running the Frontend

From the repo root:

```bash
cd web
npm install
npm run dev
```

The dev server (Vite) will start on something like `http://localhost:5173`. Ensure the backend (`http://localhost:8080`) is running so that API requests succeed.

---

## Authentication & RBAC

- Login uses `POST /api/v1/login` with account and password.
- On success, the backend returns a JWT; the frontend stores it and attaches it on each request.
- The backend enforces permissions with `RBACMiddleware` for resources like `users`, `roles`, `events`, `teams`, `reimbursements`, etc.
- Frontend also hides admin‑only routes and UI (like User Management) based on the current user's role.

---

## Key API Endpoints (Overview)

All under `/api/v1` and protected by JWT (except login):

- `POST /login` – authenticate and get JWT.

- Users & Roles
    - `GET /users`, `POST /users`, `PUT /users/:id`, `DELETE /users/:id`
    - `GET /roles`, `POST /roles`, `PUT /roles/:id`, `DELETE /roles/:id`

- Events & Teams
    - `GET /events`, `POST /events`, `PUT /events/:id`, `DELETE /events/:id`
    - `GET /teams`, `POST /teams`, `PUT /teams/:id`, `DELETE /teams/:id`
    - `GET /team-users`, `POST /team-users`, `DELETE /team-users/:team_id/:user_id`

- Reimbursements & Receipts
    - `GET /reimbursements`, `POST /reimbursements`, `PUT /reimbursements/:id`, `DELETE /reimbursements/:id`
    - `GET /receipts`, `POST /receipts`, `DELETE /receipts/:id`

This is only a high‑level overview; see the controllers in `mcsys/internal/controllers/` for exact payloads and behavior.

---

## Notes & Future Work

- `mcsys/migrations/` is currently empty; you may want to add SQL migrations or integrate a migration tool.
- File upload handling for receipts is present on the model/API side but may need UI wiring depending on your use case.
- Additional dashboards, reports, or export features can be built on top of the existing models and APIs.

