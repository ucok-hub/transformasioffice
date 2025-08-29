# Copilot instructions for this repo

This monorepo hosts a Go (Gin) API, a Nuxt 3 frontend, and a Postgres DB wired via Docker Compose.

## Architecture at a glance

- Backend (Go) in `application/backend/src`
  - HTTP server: Gin. Entry: `main.go` → loads config (`initializers/loadEnv.go`), opens DBs (`initializers/connectDB.go`), mounts route groups in `routes/*`.
  - Data: GORM with two Postgres connections: `initializers.DB` (env-driven) and `initializers.DB2` (secondary data source). Controllers receive DB(s) via constructors.
  - Auth:
    - JWT (RS256) for cookie-based auth (see `utils/token.go`, `middleware/deserialize-user.go`). Cookies: `access_token`, `refresh_token`, `logged_in` on `localhost`.
    - Paseto v2.local for Authorization header (see `utils/paseto.go`, `middleware/checkPaseto.go`). Returned tokens omit the `v2.local.` prefix; middleware re-adds it.
  - API base path: `/api` with health `GET /api/healthchecker`. Examples:
    - Auth: `/api/auth/register`, `/api/auth/login`, `/api/auth/refresh`, `/api/auth/logout`, Paseto: `GET /api/auth/pasetologin`, `POST /api/auth/pasetologinv2` (requires header `token-x-app`).
    - Protected (Paseto): `/api/optmaster/*`, `/api/MenuItem/*`, `/api/Pengajuan/*`, `/api/version/*` use `CheckPaseto()`.
  - Response helper: use `utils.ResponseJson`/`ResponseJsonAbort` to return `{status,message,count,data,exception{code,message}}`.
- Frontend (Nuxt 3) in `application/frontend`
  - SSR disabled; runtime config in `src/nuxt.config.ts` uses env: `ENDPOINT_BACKEND`, `SSO_URL`, `SC_KEYZ`.
  - Build and runtime via Bun in the Dockerfile; environment is captured at build time.
- Compose (`docker-compose.yml`): services `db` (Postgres), `backend` (port 5011), `frontend` (port 3000) with healthchecks and internal networks.

## Config & environment

- Backend config (`initializers.Config`) expects keys from an `app.env` file in backend working dir:
  - DB: `POSTGRES_HOST, POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_DBSchema, POSTGRES_PORT`
  - Server/CORS: `PORT, CLIENT_ORIGIN`
  - JWT: `ACCESS_TOKEN_PRIVATE_KEY, ACCESS_TOKEN_PUBLIC_KEY, REFRESH_TOKEN_PRIVATE_KEY, REFRESH_TOKEN_PUBLIC_KEY, ACCESS_TOKEN_EXPIRED_IN, REFRESH_TOKEN_EXPIRED_IN, ACCESS_TOKEN_MAXAGE, REFRESH_TOKEN_MAXAGE`
  - Paseto: `SECRET_KEY, SECRET_KEY_REFRESH`
- Dockerfile copies `application/backend/src/app.env.sample` → `app.env` during image build. Adjust that file or supply envs when running locally.
- Frontend uses env at build time (see Dockerfile ARG/ENV); `runtimeConfig.urlBe` must point to the backend (`http://wika-to-app-backend:5011/api` in Compose, or your host URL in local dev).

## Developer workflows

- Run with Docker:
  - `docker compose up --build` at repo root brings up DB → backend → frontend. Ports: DB 5432, API 5011, Web 3000.
- Local backend dev (without Docker):
  - Ensure Postgres is running and `application/backend/src/app.env` is set. From `application/backend/src`, run `go run main.go` (Go ≥1.18). Base URL: `http://localhost:<PORT>/api`.
- Local frontend dev:
  - From `application/frontend`, `npm install` then `npm run dev`. Set `ENDPOINT_BACKEND` (and `SC_KEYZ`, `SSO_URL` if used) in your shell so Nuxt sees them.

## Auth usage patterns

- JWT flow (cookies): POST `/api/auth/login` with `{email,password}` → cookies set; use `DeserializeUser()`-protected routes (example: `/api/users/me`).
- Paseto flow (header):
  - Get token: `GET /api/auth/pasetologin` → read header `token-x-access` (value is token WITHOUT `v2.local.`).
  - Call protected routes with `Authorization: Bearer <token-without-prefix>`; middleware rebuilds `v2.local.<token>` and validates against `SECRET_KEY`.
  - `POST /api/auth/pasetologinv2` also issues token; requires header `token-x-app` matching `models.AppSecret`.

## Conventions & patterns

- Add routes via a RouteController in `routes/*.rut.go` that wires a `*gin.RouterGroup` to methods on a corresponding `controllers.*`. Prefer constructor injection with `initializers.DB`/`DB2`.
- Use `utils.ResponseJson` for consistent API responses; don’t return raw structs directly from controllers.
- Many protected groups use Paseto. If you add new protected endpoints, wrap the group with `middleware.CheckPaseto()`; if you need cookie-based auth, use `middleware.DeserializeUser()`.
- Secondary DB access: when querying cross-system data, prefer passing both `DB` and `DB2` into the controller as done in `NewPengajuanController`.

## Where to look for examples

- Route wiring: `application/backend/src/main.go` and `routes/*`
- Auth handlers: `controllers/auth.ctl.go`
- Token utils: `utils/token.go` (JWT), `utils/paseto.go` (Paseto)
- Response shape: `utils/response.go`
- Frontend backend URL: `application/frontend/src/nuxt.config.ts` (`runtimeConfig.urlBe`)
