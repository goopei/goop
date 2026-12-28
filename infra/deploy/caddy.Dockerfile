# The web image: Caddy serving the built frontend and passing /api to the API server (Caddyfile).
# Built from the repo root (compose.yml does).

# Node 24: the build runs scripts/export-assets.ts directly.
FROM --platform=$BUILDPLATFORM node:24 AS build
# Laid out as in the repo: the frontend imports the API's types from ../server/api-server/client.
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY server/api-server/client/schema.d.ts /src/server/api-server/client/schema.d.ts
COPY web .
RUN npm run build

FROM caddy:2
COPY infra/deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/web/dist /srv
