#!/bin/bash
# Runs inside the PostgreSQL container on first start.
# Enables required extensions on the fueliq database.
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
    CREATE EXTENSION IF NOT EXISTS "postgis";
    CREATE EXTENSION IF NOT EXISTS "postgis_topology";
EOSQL

echo "Extensions enabled: uuid-ossp, postgis, postgis_topology"
