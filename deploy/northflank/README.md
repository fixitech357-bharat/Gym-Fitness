# Deploy JourneyFitDaily on Northflank

This guide deploys three parts in one Northflank project:

1. PostgreSQL addon (database)
2. `journeyfit-api` (Go API, built from `api/Dockerfile`)
3. `journeyfit-web` (Next.js app, built from `web/Dockerfile`)

Everything is configured with environment variables. The API applies migrations and seeds demo data on first start when `AUTO_MIGRATE=true` and `AUTO_SEED=true`.

## What you need

- A Northflank account and a project.
- A Northflank PostgreSQL addon with TLS enabled.
- The addon connection strings:
  - `POSTGRES_URI` → `DATABASE_URL`
  - `POSTGRES_URI_ADMIN` → `ADMIN_DATABASE_URL`
  - Use the internal URIs (`POSTGRES_URI`, `POSTGRES_URI_ADMIN`) for services in the same Northflank project. Use `EXTERNAL_POSTGRES_URI*` only for connections from outside Northflank.
- Optional: Cloudinary image storage. You need the **cloud name**, **API key** and **API secret** from https://console.cloudinary.com/settings/api-keys.

## Option A: Create the services in the Northflank UI

### 1. API service (`journeyfit-api`)

- Create → Combined Service → connect the GitHub repo `fixitech357-bharat/Gym-Fitness`, branch `main`.
- Build settings:
  - Dockerfile path: `/api/Dockerfile`
  - Build context (work directory): `/api`
- Networking: add port `8080`, name `http`, protocol `HTTP`, public.
- Health check: HTTP readiness probe on path `/healthz`, port `8080`.
- Environment variables:

| Key | Value |
| --- | --- |
| `APP_ENV` | `production` |
| `HOST` | `0.0.0.0` |
| `PORT` | `8080` |
| `AUTO_MIGRATE` | `true` |
| `AUTO_SEED` | `true` |
| `COOKIE_SECURE` | `true` |
| `JWT_SECRET` | a long random string |
| `DATABASE_URL` | `POSTGRES_URI` of the addon |
| `ADMIN_DATABASE_URL` | `POSTGRES_URI_ADMIN` of the addon |
| `WEB_URL` | the public URL of `journeyfit-web` (add after step 2) |
| `ALLOWED_ORIGINS` | the public URL of `journeyfit-web` (add after step 2) |
| `CLOUDINARY_CLOUD_NAME` | optional |
| `CLOUDINARY_API_KEY` | optional |
| `CLOUDINARY_API_SECRET` | optional |
| `CLOUDINARY_FOLDER` | `journeyfitdaily` |

The API reads the restricted database role from the username in `DATABASE_URL`, so it works with Northflank's generated users. Migrations create the schema, RLS policies and grants for that user.

### 2. Web service (`journeyfit-web`)

- Create → Combined Service → same GitHub repo and branch.
- Build settings:
  - Dockerfile path: `/web/Dockerfile`
  - Build context (work directory): `/web`
- Networking: add port `3000`, name `http`, protocol `HTTP`, public.
- Environment variables:

| Key | Value |
| --- | --- |
| `API_ORIGIN` | `https://<journeyfit-api public hostname>` |
| `PORT` | `3000` |
| `HOSTNAME` | `0.0.0.0` |

`API_ORIGIN` is read at runtime by the Next.js proxy route, so you do not need to rebuild the web image when the API URL changes.

### 3. Finish

- Add `WEB_URL` and `ALLOWED_ORIGINS` to the API service with the web service public URL.
- Open the web URL. Log in with any seed account from the README.

## Option B: Import the template

`template.json` in this folder declares the database addon, both services, the secret group and a restart action.

```bash
npm install -g @northflank/cli@latest
nf login
# or: nf login --name ci --token "$NF_API_TOKEN"

northflank create template --noDefaults -o json --file deploy/northflank/template.json
northflank run template --templateId <TEMPLATE_ID> --noDefaults -o json --input '{}'
```

Before running it, set the template arguments if your project uses another name or region. Put real secrets only in `argumentOverrides` or in the Northflank UI, and never commit them.

If the PostgreSQL addon already exists, you can deploy only the services and link the existing addon's `POSTGRES_URI` and `POSTGRES_URI_ADMIN` to `DATABASE_URL` and `ADMIN_DATABASE_URL` (for example with a secret group).

## Notes

- Payments use the UPI demo checkout. No real money moves.
- Logos upload to Cloudinary when the `CLOUDINARY_*` variables are set. Without them, logos are stored on the container disk and are lost on redeploy.
- Seed data is created once. The seed skips itself if the gym `power-gym` already exists.
