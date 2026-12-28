# The acp-adapters layer: everything acpd runs, under /opt/goop/acp, for every sandbox image. The
# worker builds each sandbox template from its base image plus this layer:
#
#   FROM <base>
#   COPY --from=ghcr.io/qualanwoodard/acp-adapters:<version> / /
#
# Bases may be glibc (Debian, Ubuntu) or musl (Alpine), so it holds both of each native piece:
#   /opt/goop/acp/glibc/bin/node   Node for glibc images
#   /opt/goop/acp/musl/bin/node    Node for musl images, with the C++ runtime it needs in musl/lib
#   /opt/goop/acp/node_modules     the adapters (package.json), with both of Claude's native builds;
#                                  the SDK picks the one matching the Node it runs on
# Built from acp-adapters/ by publish.sh. Not 26 yet: its glibc build needs libatomic.so.1, which slim
# images lack.
FROM node:24.24.0-bookworm-slim@sha256:115c0283a4266dd3efe6c0cd3841738842d8fd66fb8b4fd2eebbaee2ff7d27b8 AS glibc
WORKDIR /opt/goop/acp
COPY package.json package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund

FROM node:24.24.0-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS musl
WORKDIR /opt/goop/acp
COPY package.json package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund
# Plain alpine lacks the C++ runtime this node links, so it ships its own, found through its rpath
# rather than LD_LIBRARY_PATH, which the agents' own commands would inherit.
RUN apk add --no-cache patchelf=0.18.0-r3 \
    && mkdir -p /out/bin /out/lib \
    && cp /usr/local/bin/node /out/bin/node \
    && cp -L /usr/lib/libstdc++.so.6 /usr/lib/libgcc_s.so.1 /out/lib/ \
    && patchelf --set-rpath '$ORIGIN/../lib' /out/bin/node

FROM scratch
COPY --from=glibc /usr/local/bin/node /opt/goop/acp/glibc/bin/node
COPY --from=musl /out /opt/goop/acp/musl
COPY --from=glibc /opt/goop/acp/node_modules /opt/goop/acp/node_modules
COPY --from=musl /opt/goop/acp/node_modules/@anthropic-ai/claude-agent-sdk-linux-x64-musl /opt/goop/acp/node_modules/@anthropic-ai/claude-agent-sdk-linux-x64-musl
