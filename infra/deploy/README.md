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

- `compose.yml`: every service, from the images CI pushed for the commit being deployed. `api` and `worker` run with production's copies of their config,
  `server/api-server/deploy/config.production.yml` and `server/workflows/deploy/config.production.yml`,
  mounted over `config.yml`. A test in each project checks the copy.
- `Caddyfile`, `caddy.Dockerfile`: the web image, which CI builds like the others.
- `deploy.sh`: a deploy, on the server: decrypts the secrets, then pulls the commit's images and starts everything.
- `poll.sh`: runs `deploy.sh` when `main` has moved; the timer `deploy.sh` installs runs it.
- `.env.example`: what `.env` needs. `.env` and `secrets/` (both ignored by git) are what
  `deploy.sh` decrypts from `../../secrets/encrypted/`.

## First deploy

The whole first setup, in order, is in the root README under Production setup. This folder's part
is its last step, on the server (Lightsail console → Connect using SSH):

```bash
git clone <the repo> goop && cd goop
infra/deploy/deploy.sh
```

## Later deploys

Nothing to do: merging to `main` deploys. Nothing can reach the server from outside, so it asks:
`deploy.sh` installs a systemd timer, `goop-deploy`, that runs `poll.sh` every 5 minutes, and
`poll.sh` pulls `main` and runs `deploy.sh` when `main` has moved since the last deploy that worked.

The server builds nothing. The deploy workflow's `images` job builds every image from the merged
commit and pushes it to `ghcr.io/goopei` tagged with that commit, and `deploy.sh` pulls those. A
deploy that starts before the job has finished fails at the pull, leaves what is running alone, and
is tried again 5 minutes later.

Each deploy decrypts the secrets again, so a changed secret is deployed like any other commit, and
logs in to ghcr.io with `GHCR_USERNAME` and `GHCR_TOKEN` from them. Migrations run before the API
server starts. On the server:

```bash
journalctl -u goop-deploy -f                                    # the deploys
docker compose -f infra/deploy/compose.yml logs -f api worker   # the app
infra/deploy/deploy.sh                                          # deploy now, without waiting
```
