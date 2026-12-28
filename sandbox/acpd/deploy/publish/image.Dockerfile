# An image holding only the bundled acpd, for other images to copy it from:
#
#   COPY --from=ghcr.io/qualanwoodard/acpd:<version> /acpd.mjs /goop/acpd/dist/acpd.mjs   (as server/workflows/deploy/publish does)
#
# Built from acpd/ by publish.sh. One JavaScript file, so the build platform does not matter.
FROM --platform=$BUILDPLATFORM node:24 AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM scratch
COPY --from=build /src/dist/acpd.mjs /acpd.mjs
