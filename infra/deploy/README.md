# Deploy

Goop in production: one Lightsail server (`../lightsail` creates it) running `compose.yml`, reached only through a Cloudflare
Tunnel, with Cloudflare Access in front because Goop has no sign-in of its own yet.

```
browser → Cloudflare Access → tunnel → cloudflared → caddy ─┬─ the built frontend
                                                            └─ /api/* → api → postgres, temporal ← worker
```

No service publishes a port and the server's firewall allows only SSH from the Lightsail console, so Access cannot be
bypassed by its address. Sandboxes are on E2B and are **not** behind Access.

## Files

- `compose.yml`: every service. `api` and `worker` run with production's copies of their config,
  `server/api-server/deploy/config.production.yml` and `server/workflows/deploy/config.production.yml`,
  mounted over `config.yml`. A test in each project checks the copy.
- `Caddyfile`, `caddy.Dockerfile`: the web image.
- `deploy.sh`: a deploy, on the server: decrypts the secrets, then builds and starts everything.
- `.env.example`: what `.env` needs. `.env` and `secrets/` (both ignored by git) are what
  `deploy.sh` decrypts from `../../secrets/encrypted/`.

## First deploy

The whole first setup, in order, is in the root README under Production setup. This folder's part
is its last step, on the server (Lightsail console → Connect using SSH):

```bash
git clone <the repo> goop && cd goop
docker login ghcr.io
infra/deploy/deploy.sh
```

## Later deploys

```bash
git pull && infra/deploy/deploy.sh
```

It decrypts the secrets again, so a changed secret is deployed like any other commit. Migrations
run before the API server starts. `docker compose -f infra/deploy/compose.yml logs -f api worker` follows the logs.
