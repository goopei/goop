# The web image: Caddy serving the built frontend and passing /api to the API server (Caddyfile).
# Built from the repo root (compose.yml does).

# Node 24: the build runs scripts/export-assets.ts directly.
FROM --platform=$BUILDPLATFORM node:24 AS build
# Laid out as in the repo: the frontend imports the API's types from ../../api-server/client.
WORKDIR /src/frontend/web
COPY frontend/web/package.json frontend/web/package-lock.json ./
RUN npm ci
COPY api-server/client/schema.d.ts /src/api-server/client/schema.d.ts
COPY frontend/web .
RUN npm run build

FROM caddy:2
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/frontend/web/dist /srv
