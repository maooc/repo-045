#!/bin/bash
set -e

export PGDATA=/var/lib/postgresql/data
export PGUSER=postgres

echo "=== Checking PostgreSQL data directory ==="
if [ ! -f "$PGDATA/PG_VERSION" ]; then
    echo "=== Initializing PostgreSQL ==="
    mkdir -p $PGDATA
    chown postgres:postgres $PGDATA
    chmod 700 $PGDATA
    su - postgres -c "/usr/lib/postgresql/15/bin/initdb -D $PGDATA"
    
    echo "=== Configuring PostgreSQL ==="
    echo "host all all 0.0.0.0/0 md5" >> $PGDATA/pg_hba.conf
    echo "host all all ::1/128 md5" >> $PGDATA/pg_hba.conf
    echo "listen_addresses='*'" >> $PGDATA/postgresql.conf
fi

echo "=== Creating log directory ==="
mkdir -p /var/log/postgresql
chown postgres:postgres /var/log/postgresql

echo "=== Starting PostgreSQL ==="
su - postgres -c "/usr/lib/postgresql/15/bin/pg_ctl -D $PGDATA -l /var/log/postgresql/postgresql.log start"

echo "=== Waiting for PostgreSQL to be ready ==="
for i in {1..30}; do
    if su - postgres -c "/usr/lib/postgresql/15/bin/pg_isready" > /dev/null 2>&1; then
        echo "PostgreSQL is ready"
        break
    fi
    echo "Waiting for PostgreSQL... ($i/30)"
    sleep 1
done

echo "=== Creating database and user ==="
su - postgres -c "psql -c \"CREATE USER admin WITH PASSWORD 'admin123';\"" || true
su - postgres -c "psql -c \"CREATE DATABASE bi_report OWNER admin;\"" || true
su - postgres -c "psql -c \"ALTER USER admin CREATEDB;\"" || true

echo "=== Setting environment variables ==="
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=admin
export DB_PASSWORD=admin123
export DB_NAME=bi_report
export JWT_SECRET=your-super-secret-jwt-key-change-in-production
export PGCLIENTENCODING=UTF8

su - postgres -c "psql -c \"SET client_encoding = 'UTF8';\"" || true

echo "=== Starting application ==="
cd /app
exec ./main
