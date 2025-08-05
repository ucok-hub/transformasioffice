#!/bin/bash

set -e

PGPASSWORD=$POSTGRES_PASSWORD /usr/bin/pg_dump -h localhost -p 7531 -U $POSTGRES_USER $POSTGRES_DB | gzip > /opt/postgresql/backup/storage/postgres-`date +"%Y%m%d-%H%M"`.$POSTGRES_DB.backup.sql.gz

