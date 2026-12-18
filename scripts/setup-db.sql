-- Run as the PostgreSQL superuser:
--   psql -h 127.0.0.1 -U postgres -f scripts/setup-db.sql
-- Creates the local development login role and database. Change the password
-- in production and put the matching URLs in api/.env.

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'journeyfit_app') THEN
    CREATE ROLE journeyfit_app LOGIN PASSWORD 'journeyfit_dev_password' NOSUPERUSER NOCREATEDB NOCREATEROLE;
  END IF;
END
$$;

SELECT 'CREATE DATABASE journeyfitdaily OWNER postgres'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'journeyfitdaily')\gexec

GRANT CONNECT ON DATABASE journeyfitdaily TO journeyfit_app;
