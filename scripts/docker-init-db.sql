-- Runs automatically on first Postgres container start via /docker-entrypoint-initdb.d
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'journeyfit_app') THEN
    CREATE ROLE journeyfit_app LOGIN PASSWORD 'journeyfit_dev_password' NOSUPERUSER NOCREATEDB NOCREATEROLE;
  END IF;
END
$$;
GRANT CONNECT ON DATABASE journeyfitdaily TO journeyfit_app;
