#!/bin/sh
set -e

if [ "${AUTO_MIGRATE:-true}" = "true" ]; then
  echo "[journeyfit] applying database migrations..."
  /app/journeyfit-migrate
fi

if [ "${AUTO_SEED:-false}" = "true" ]; then
  echo "[journeyfit] seeding demo data (skips if data already exists)..."
  /app/journeyfit-seed
fi

exec /app/journeyfit-api
