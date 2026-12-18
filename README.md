# Gym-Fitness — JourneyFitDaily

JourneyFitDaily (repo: **Gym-Fitness**) is a white-label multi-tenant gym management SaaS plus a direct-to-consumer fitness portal.

It gives gym owners a complete workspace to run their business, trainers a workspace for their clients, members a fitness portal, and platform admins a central console to manage every gym and subscription.

## Features

- **White-label gym websites** — every gym gets its own public site with branding, plans, trainers, offers and an online join flow.
- **Online membership & payments** — join, invoice and checkout with Razorpay (when configured) or a built-in sandbox checkout.
- **Gym owner workspace** — dashboard, members and detailed member profiles, measurements, check-ins, memberships, trainers, staff, branches, membership plans, offers, workout plans, diet plans, messages, announcements, reports, branding, custom domains and subscription billing.
- **Trainer workspace** — assigned clients, client progress, measurements, workout & diet plan library, client messaging.
- **Member & D2C fitness portal** — daily dashboard, workout plans and templates, workout logs, nutrition plan and meal logging, water tracking, weight & measurement history, goals, assessments, messaging, article library, membership and profile/privacy controls.
- **Super Admin console** — platform overview, gym approval/suspension, user management, subscriptions, plans, analytics, audit logs, feature flags and broadcast notifications.
- **Multi-tenant security** — PostgreSQL Row-Level Security (RLS), role-based access control, tenant isolation and audit logging.
- **Privacy built in** — health-data consent, data export (JSON), account deletion and notification preferences.

## Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | Next.js 15 (App Router), React 19, TypeScript, Tailwind CSS, Recharts, Lucide icons |
| Backend | Go (REST API), chi router, pgx, JWT cookie sessions, bcrypt |
| Database | PostgreSQL 18 with RLS, migrations and seed data |
| Payments | Sandbox checkout by default; Razorpay when keys are set |

## Repository layout

```
api/                 Go API server
  cmd/api            API entry point
  cmd/migrate        Runs SQL migrations
  cmd/seed           Seeds demo gyms, users and data
  internal/          config, db and HTTP handlers
  migrations/        schema, RLS policies, grants, base seed
  integration/       isolation & API integration tests
web/                 Next.js web app
  src/app            Pages (landing, login, public gym site, join, checkout, owner, trainer, member, admin)
  src/features       Workspace UI modules
  src/components     Shared UI, charts, shell, toast
scripts/             Database setup SQL
```

## Getting started (local)

### 1. Database

Create the database and app role (see `scripts/setup-db.sql`), then:

```bash
cd api
go run ./cmd/migrate
go run ./cmd/seed
```

### 2. API

Copy `api/.env.example` to `api/.env` and set the values. Default local port is `8090`.

```bash
cd api
go run ./cmd/api
```

Health check: `http://127.0.0.1:8090/healthz`

### 3. Web app

```bash
cd web
npm install
npm run dev
```

Open `http://127.0.0.1:3000`. The Next.js app proxies `/api/backend/*` to the Go API on port `8090`.

## Demo data & logins

All seed passwords are bcrypt-hashed. Gym owners, trainers and platform admins use the same owner password pattern shown below.

### Platform admins

| Role | Email | Password |
| --- | --- | --- |
| Super Admin | `admin@journeyfitdaily.com` | `Admin@12345` |
| Support Admin | `support@journeyfitdaily.com` | `Admin@12345` |

### Gyms

| Gym | Slug | Status | Owner login | Owner password | Public site |
| --- | --- | --- | --- | --- | --- |
| Power Gym | `power-gym` | Active | `owner@powergym.in` | `Owner@12345` | `/gym/power-gym` |
| FitZone | `fitzone` | Active | `owner@fitzone.in` | `Owner@12345` | `/gym/fitzone` |
| Muscle Hub | `muscle-hub` | Active (trialing) | `owner@musclehub.in` | `Owner@12345` | `/gym/muscle-hub` |
| Zen Yoga | `zen-yoga` | Pending approval | `owner@zenyoga.in` | `Owner@12345` | `/gym/zen-yoga` (404 until approved) |

### Trainers

| Gym | Trainer login | Password |
| --- | --- | --- |
| Power Gym | `trainer@powergym.in` | `Trainer@12345` |
| Power Gym | `priya@powergym.in` | `Trainer@12345` |
| Power Gym | `vikram@powergym.in` | `Trainer@12345` |
| FitZone | `trainer@fitzone.in` | `Trainer@12345` |
| FitZone | `megha@fitzone.in` | `Trainer@12345` |
| FitZone | `nutrition@fitzone.in` (nutritionist) | `Trainer@12345` |
| Muscle Hub | `trainer@musclehub.in` | `Trainer@12345` |
| Muscle Hub | `nutrition@musclehub.in` (nutritionist) | `Trainer@12345` |
| Zen Yoga | `trainer@zenyoga.in` | `Trainer@12345` |
| Zen Yoga | `nutrition@zenyoga.in` (nutritionist) | `Trainer@12345` |

### Members (gym clients)

| Gym | Member login | Password |
| --- | --- | --- |
| Power Gym | `client@powergym.in` | `Client@12345` |
| FitZone / Muscle Hub | seeded clients use `@example.com` addresses | `Member@12345` |

### Individual (D2C) users

| Plan | Email | Password |
| --- | --- | --- |
| Premium Pro (active) | `independent@journeyfitdaily.com` | `User@12345` |
| Free plan | `dev@journeyfitdaily.com` | `User@12345` |
| Premium yearly | `nina@journeyfitdaily.com` | `User@12345` |

## What is simulated

- **Payments** use a sandbox checkout when Razorpay keys are not configured. No real money moves. Failed payments can be simulated for testing.
- **Emails/SMS** are not sent through a live provider; notifications are stored in-app.
- **Custom domains** create DNS verification records. Live DNS/HTTPS requires the platform to be reachable on a public server.
- **Background jobs** (renewal reminders, payment reminders, etc.) can be run from the admin settings page.

## Deployment

This project is **not a static website**. It has three parts: Next.js frontend, Go API and PostgreSQL. GitHub Pages can only host static files, so it cannot run this app. The repo includes `api/Dockerfile`, `web/Dockerfile`, `docker-compose.yml` and `render.yaml` to make deployment easy.

### Run with Docker (local or any Docker host)

```bash
docker compose up --build
```

This starts PostgreSQL (with the restricted app role), the Go API on port 8090 and the Next.js app on port 3000. Migrations and seed data run automatically on first start. Open `http://localhost:3000`.

### Deploy free (no credit card)

1. **Database:** Create a free Postgres on [Neon](https://neon.tech). Run `scripts/setup-db.sql` against it. Set `DATABASE_URL` and `ADMIN_DATABASE_URL` to the connection string.
2. **API:** Deploy the `api/` folder as a Docker web service on [Render](https://render.com) free tier. Set env vars: `HOST=0.0.0.0`, `PORT=8080`, `APP_ENV=production`, `COOKIE_SECURE=true`, `AUTO_MIGRATE=true`, `WEB_URL=<frontend URL>`, `ALLOWED_ORIGINS=<frontend URL>`, `JWT_SECRET=<random>`, plus the database URLs.
3. **Frontend:** Import the repo on [Vercel](https://vercel.com) (free). Set `API_ORIGIN` to your Render API URL (e.g. `https://journeyfit-api.onrender.com`).
4. Open the Vercel URL and log in with any demo account.

Set `API_ORIGIN` for the web app to the public API URL. The API binds to `HOST` (default `127.0.0.1` for local dev, set to `0.0.0.0` for containers and production). Do not commit `.env` files or real payment keys.
