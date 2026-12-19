# Gym-Fitness — JourneyFitDaily

JourneyFitDaily (repo: **Gym-Fitness**) is a white-label multi-tenant gym management SaaS plus a direct-to-consumer fitness portal.

It gives gym owners a complete workspace to run their business, trainers a workspace for their clients, members a fitness portal, and platform admins a central console to manage every gym and subscription.

## Live links

- **Project page (GitHub Pages):** https://fixitech357-bharat.github.io/Gym-Fitness/
- **Source code:** https://github.com/fixitech357-bharat/Gym-Fitness
- **Full app (live on Northflank):** https://http--journeyfit-web--tq7t7k2gnp6s.code.run
- **API health check:** https://http--journeyfit-api--tq7t7k2gnp6s.code.run/healthz
- **Deployment guide:** [`deploy/northflank/README.md`](deploy/northflank/README.md)

## Features

- **White-label gym websites** — every gym gets its own public site with branding, plans, trainers, offers and an online join flow.
- **Online membership & payments** — join, invoice and checkout with UPI. UPI checkout is in demo mode for now: no real money moves until a payment gateway is added.
- **Gym owner workspace** — dashboard, members and detailed member profiles, measurements, check-ins, memberships, trainers, staff, branches, membership plans, offers, workout plans, diet plans, messages, announcements, reports, branding, custom domains and subscription billing.
- **Trainer workspace** — assigned clients, client progress, measurements, workout & diet plan library, client messaging.
- **Member & D2C fitness portal** — daily dashboard, workout plans and templates, workout logs, nutrition plan and meal logging, water tracking, weight & measurement history, goals, assessments, messaging, article library, membership and profile/privacy controls.
- **Nutrition & Food Knowledge Center** — 194-food library in 12 categories with real photos, USDA/IFCT reference values per 100 g/ml, serving-size calculator, search and filters, BMI calculator, and a workout/machine guide with safety guards. Admins manage foods, categories, serving sizes, images, verification and CSV/JSON imports. See [`docs/food-library.md`](docs/food-library.md).
- **Super Admin console** — platform overview, gym approval/suspension, user management, subscriptions, plans, analytics, audit logs, feature flags and broadcast notifications.
- **Multi-tenant security** — PostgreSQL Row-Level Security (RLS), role-based access control, tenant isolation and audit logging.
- **Privacy built in** — health-data consent, data export (JSON), account deletion and notification preferences.

## Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | Next.js 15 (App Router), React 19, TypeScript, Tailwind CSS, Recharts, Lucide icons |
| Backend | Go (REST API), chi router, pgx, JWT cookie sessions, bcrypt |
| Database | PostgreSQL 18 with RLS, migrations and seed data |
| Payments | UPI checkout (demo mode — no real money moves yet) |
| Images | Cloudinary when `CLOUDINARY_*` env vars are set, local uploads otherwise |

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

- **Payments** use the UPI demo checkout. No real money moves. Failed payments can be simulated for testing. Razorpay is not used.
- **Emails/SMS** are not sent through a live provider; notifications are stored in-app.
- **Custom domains** create DNS verification records. Live DNS/HTTPS requires the platform to be reachable on a public server.
- **Logos/images** upload to Cloudinary when `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY` and `CLOUDINARY_API_SECRET` are set. Otherwise they are stored on local disk (`UPLOAD_DIR`).
- **Background jobs** (renewal reminders, payment reminders, etc.) can be run from the admin settings page.

## Deployment

This project is **not a static website**. It has three parts: Next.js frontend, Go API and PostgreSQL. GitHub Pages can only host static files, so it cannot run this app. The repo includes `api/Dockerfile`, `web/Dockerfile`, `docker-compose.yml` and `render.yaml` to make deployment easy.

### Run with Docker (local or any Docker host)

```bash
docker compose up --build
```

This starts PostgreSQL (with the restricted app role), the Go API on port 8090 and the Next.js app on port 3000. Migrations and seed data run automatically on first start. Open `http://localhost:3000`.

Docker notes: the API image runs migrations first when `AUTO_MIGRATE=true`, then runs the demo seed when `AUTO_SEED=true` (the seed skips itself if data already exists). The Next.js app reads `API_ORIGIN` at runtime, so one image works in every environment.

### Deploy on Northflank (API + Web + Postgres addon)

This repo is ready for [Northflank](https://northflank.com):

1. Create a PostgreSQL addon (for example `journeyfitdaily-db`) with TLS on. Keep the connection details (`POSTGRES_URI`, `POSTGRES_URI_ADMIN`).
2. Create a **Combined Service** for the API from this repo:
   - Dockerfile: `/api/Dockerfile`, build context: `/api`
   - Port: `8080` (HTTP, public), health check path: `/healthz`
   - Runtime variables: `APP_ENV=production`, `HOST=0.0.0.0`, `PORT=8080`, `AUTO_MIGRATE=true`, `AUTO_SEED=true`, `COOKIE_SECURE=true`, `JWT_SECRET=<long random>`, `DATABASE_URL=<POSTGRES_URI>`, `ADMIN_DATABASE_URL=<POSTGRES_URI_ADMIN>`, optional `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET`, `CLOUDINARY_FOLDER=journeyfitdaily`.
3. Create a **Combined Service** for the web app from this repo:
   - Dockerfile: `/web/Dockerfile`, build context: `/web`
   - Port: `3000` (HTTP, public)
   - Runtime variable: `API_ORIGIN=https://<api-service-public-host>`
4. Open the web service URL and log in with any demo account below. Migrations and seed data run automatically on the first API start.

Full step-by-step guide and an importable template: [`deploy/northflank/README.md`](deploy/northflank/README.md).

### Environment variables

| Variable | Used by | Notes |
| --- | --- | --- |
| `DATABASE_URL` | API | Restricted app role (RLS enforced). Its username is used as the app role automatically. |
| `ADMIN_DATABASE_URL` | API | Admin/migration role (must be able to manage the schema). |
| `JWT_SECRET` | API | Long random string. |
| `WEB_URL`, `ALLOWED_ORIGINS` | API | Public web URL (comma-separated list allowed). |
| `AUTO_MIGRATE`, `AUTO_SEED` | API container | Apply migrations and demo seed on start. |
| `CLOUDINARY_CLOUD_NAME`, `CLOUDINARY_API_KEY`, `CLOUDINARY_API_SECRET`, `CLOUDINARY_FOLDER` | API | Optional Cloudinary logo uploads. |
| `API_ORIGIN` | Web | Public API URL, read at runtime. |

Do not commit `.env` files, database passwords or API keys. Set secrets in Northflank environment variables or secret groups.
