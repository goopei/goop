FROM node:22-trixie

RUN apt-get update \
    && apt-get install -y --no-install-recommends docker.io docker-cli docker-buildx apache2-utils jq git curl sudo \
    && rm -rf /var/lib/apt/lists/* \
    && npm install --global @devcontainers/cli@0.92.0

# Commands run as user, and the Docker socket only lets root and the docker group in.
RUN usermod -aG docker user
