# use the official Bun image
# see all versions at https://hub.docker.com/r/oven/bun/tags
#FROM oven/bun:1.2-slim AS base
FROM oven/bun:1.2.15 AS base

# install timezone dependency
RUN apt-get clean && apt-get update && apt-get install -y locales && apt-get install -y curl
RUN locale-gen "id_ID.UTF-8"
RUN locale-gen "en_US.UTF-8"
RUN dpkg-reconfigure locales

# Set nuxt working directory
WORKDIR /usr/src/wika-to-frontend

# Change working directory owner to bun
RUN chown -R bun:bun /usr/src/wika-to-frontend

# install dependencies into temp directory
# this will cache them and speed up future builds
FROM base AS install
RUN mkdir -p /var/tmp/
COPY ./src/package.json /var/tmp/
#RUN cd /var/tmp/ && bun add -d @types/bun && bun install --frozen-lockfile --production;
RUN cd /var/tmp/ && bun add -d @types/bun && bun install;

# copy node_modules from temp directory
# then copy all (non-ignored) project files into the image
FROM base AS prerelease
COPY --from=install /var/tmp/node_modules node_modules
COPY ./src .

#COPY ./src/env.sample ./.env

#RUN touch /usr/src/wika-to-frontend/plugins/iconify/icons.css

#ARG ENDPOINT_BACKEND

# setup locale & timezone environment
ARG SSO_URL=1 
ARG ENDPOINT_BACKEND=1
ARG SC_KEYZ=1
ENV SSO_URL $SSO_URL 
ENV ENDPOINT_BACKEND $ENDPOINT_BACKEND
ENV SC_KEYZ $SC_KEYZ
ENV LANG en_US.utf8
ENV LANGUAGE en_US.UTF-8
ENV TZ Asia/Bangkok
ENV TIMEZONE Asia/Bangkok

# bun build
RUN SC_KEYZ=$SC_KEYZ SSO_URL=$SSO_URL ENDPOINT_BACKEND=$ENDPOINT_BACKEND bun run build

# copy production dependencies and source code into final image
FROM base AS release
COPY --from=install /var/tmp/node_modules node_modules
COPY --from=prerelease /usr/src/wika-to-frontend/.output .

RUN mkdir -p /usr/src/wika-to-frontend/uploads
RUN chown -R bun:bun /usr/src/wika-to-frontend/uploads
RUN chmod -R 775 /usr/src/wika-to-frontend/uploads

RUN ls -l

# Running docker with non-root user
USER bun:bun

# Open port use by nuxt apps
EXPOSE 3000

CMD [ "bun", "run", "--cwd=/usr/src/wika-to-frontend","server/index.mjs" ]
