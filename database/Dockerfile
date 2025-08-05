# pull the Redis Docker image
FROM postgres:17.2

# install timezone dependency
RUN localedef -i id_ID -c -f UTF-8 -A /usr/share/locale/locale.alias id_ID.UTF-8
RUN localedef -i en_US -c -f UTF-8 -A /usr/share/locale/locale.alias en_US.UTF-8

# install crontab dependency
RUN apt-get clean && apt-get update && apt-get install -y cron && apt-get install -y postgresql-contrib

# copy for backup job
COPY ./scripts/backup-postgres.sh /opt/postgresql/backup/backup-postgres.sh
RUN chown postgres:postgres /opt/postgresql/backup/backup-postgres.sh
RUN chmod +x /opt/postgresql/backup/backup-postgres.sh

# setup locale & timezone environment
ENV LANG en_US.utf8
ENV LANGUAGE en_US.UTF-8
ENV LC_ALL en_US.UTF-8
ENV TZ Asia/Bangkok
ENV PGTZ Asia/Bangkok
ENV TIMEZONE Asia/Bangkok

# Create data directory if not exsist and change owner to postgres (before bound volume)
RUN mkdir -p /var/lib/postgresql/data
RUN chown -R postgres:postgres /var/lib/postgresql/data

# Running docker with non-root user
# USER postgres:postgres

# Create log directory if not exsist and change owner to postgres (before bound volume)
RUN mkdir -p /var/log/postgresql
RUN chown -R postgres:postgres /var/log/postgresql

# Copy initial db/scheme/user
COPY ./scripts/init-db.sh /docker-entrypoint-initdb.d/init-db.sh
RUN chown postgres:postgres /docker-entrypoint-initdb.d/init-db.sh
RUN chmod +x /docker-entrypoint-initdb.d/init-db.sh

# Create backup storage directory if not exsist and change owner to postgres (before bound volume)
RUN mkdir -p /opt/postgresql/backup/storage
RUN chown -R postgres:postgres /opt/postgresql/backup/storage
RUN chmod -R 775 /opt/postgresql/backup/storage

# Setup backup job via crontab
RUN touch /tmp/crontab-db
RUN echo "0 2 * * * postgres /opt/postgresql/backup/backup-postgres.sh" > /tmp/crontab-db
RUN echo "30 3 * * * postgres find /opt/postgresql/backup/storage/ -type f -mindepth 1 -mtime +7 -delete  > /dev/null 2>&1"  >> /tmp/crontab-db
RUN crontab /tmp/crontab-db
RUN rm -rf /tmp/crontab-db

# expose postgres port
EXPOSE 7531

CMD [ "postgres", \
	  "-c", "config_file=/etc/postgresql/postgresql.conf", \
	  "-c", "hba_file=/etc/postgresql/pg_hba.conf" ]