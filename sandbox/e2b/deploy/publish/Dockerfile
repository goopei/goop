# Image the template publish job runs in: Node plus a pinned E2B CLI.
# The CLI version is pinned so CI never runs a release we have not tried.
FROM node:22-slim

RUN npm install --global @e2b/cli@2.26.1
