# pull the golang Docker image
FROM golang:1.23

# install timezone dependency
RUN apt-get clean && apt-get update && apt-get install -y locales
RUN locale-gen "id_ID.UTF-8"
RUN locale-gen "en_US.UTF-8"
RUN dpkg-reconfigure locales

# Set golang working directory
WORKDIR /usr/src/wika-to-backend

# Create golang user and group if doesn't exist
RUN getent group golang 2>&1 > /dev/null || groupadd golang
RUN id -u golang >/dev/null 2>&1 || useradd golang -g golang

# Change working directory owner to golang
RUN chown -R golang:golang /usr/src/wika-to-backend

# Running docker with non-root user
USER golang:golang

# setup locale & timezone environment
ENV LANG en_US.utf8
ENV LANGUAGE en_US.UTF-8
ENV LC_ALL en_US.UTF-8
ENV TZ Asia/Bangkok
ENV TIMEZONE Asia/Bangkok

# setup golang home environment
ENV HOME /usr/src/wika-to-backend

# copy packages into container, separate from src for caching
COPY ./src/go.mod ./
COPY ./src/go.sum ./
RUN go mod download && go mod verify

# copy src into container
COPY ./src .

COPY ./src/app.env.sample ./app.env

# migrasi database
# RUN go run /usr/src/wika-to-backend/migrate/migrate.go


# build golang binary for executable
RUN go build -o /usr/src/wika-to-backend/bin/wika-to-svc

# Open port use by golang apps
EXPOSE 5011

CMD ["./bin/wika-to-svc"]
