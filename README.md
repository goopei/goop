# Goop

- `web/`: Standalone React + TypeScript UI prototype. See [the frontend guide](web/README.md).
- `server/api-server/`: the Goop API server. See [its README](server/api-server/README.md).
- `sandbox/acpd/`: the ACP server in each sandbox (TypeScript). See [its README](sandbox/acpd/README.md).
- `sandbox/acp-adapters/`: the image of Node and the ACP adapters acpd runs, baked into every sandbox. See [acpd's README](sandbox/acpd/README.md#adapters).
- `server/llm-gateway/`: the LiteLLM proxy LLM calls go through. See [its README](server/llm-gateway/README.md).
- `api/`: Reserved for contracts once the API is designed.
- `ml/`: Python work.
- `infra/deploy/`: what runs in production, as one docker compose file. See [its README](infra/deploy/README.md).
- `infra/lightsail/`: the server Goop runs on, as Terraform. See [its README](infra/lightsail/README.md).
- `infra/cloudflare/`: the tunnel, DNS record and Access login in front of Goop, as Terraform. See [its README](infra/cloudflare/README.md).
- `infra/terraform-state/`: the bucket that holds their Terraform state. See [its README](infra/terraform-state/README.md).
- `secrets/`: how secrets are loaded and kept. See [its README](secrets/README.md).
- `docs/`: Design notes.

The devcontainer has Go only. Start the frontend (Node.js 24) from your machine:

```bash
cd web
npm run dev
```

Open http://localhost:5173. All interactions use browser-local placeholders;
no backend process or API is required. Returning home or reloading discards the
preview. Attachments display metadata without uploading files.

Backend services and API contracts are intentionally unimplemented. The UI's
experiences and mediums describe presentation concepts, not a required API model.

## Production setup

Everything to do once, in order, to put Goop on its domain. Each step links to the README with
its commands.

1. **Tools.** `brew install sops age tfenv && tfenv install 1.17.3`.
2. **Your key.** Make your age key, put its public half in `.sops.yaml` as `qualan`, and save the
   key file in your password manager ([secrets](secrets/README.md#set-up-once)).
3. **Terraform's credentials.** In the Cloudflare dashboard, open Zero Trust once and make an API
   token ([cloudflare](infra/cloudflare/README.md#before-the-first-apply)). In AWS, make an access key
   for a user that can manage Lightsail and S3. Write them to `secrets/encrypted/terraform.env`
   with the other values [secrets](secrets/README.md#encrypted-secrets) lists for it, make the
   deploy workflow's key ([secrets](secrets/README.md#set-up-once)), run
   `sops encrypt -i secrets/encrypted/terraform.env`, and commit.
4. **Hostname.** It is `TF_VAR_hostname` in `terraform.env`; keep the two lines of
   `server/api-server/deploy/config.production.yml` that name it (`goop.studio`) on it.
5. **Push to main.** The deploy workflow makes the state bucket
   ([terraform-state](infra/terraform-state/README.md)), the server
   ([lightsail](infra/lightsail/README.md)), and the tunnel, DNS and Access
   ([cloudflare](infra/cloudflare/README.md)). Nothing here is applied from a laptop.
6. **The server's key.** On the server, `mkdir -p ~/.config/sops/age && age-keygen -o
   ~/.config/sops/age/keys.txt`. Put the public key it prints in `.sops.yaml` as `server`.
7. **Production's secrets.** Write `production.env`, `production.json` and
   `github_app_private_key.pem` in `secrets/encrypted/`, encrypt each with `sops encrypt -i`, and
   commit ([secrets](secrets/README.md#encrypted-secrets) lists what each holds). `TUNNEL_TOKEN`
   is `terraform -chdir=infra/cloudflare output -raw tunnel_token`.
8. **GitHub App.** Add the callback URL `https://<hostname>/api/connect/github/callback`.
9. **Push**, wait for the deploy workflow's `images` job, then on the server clone the repo and
    run `infra/deploy/deploy.sh` once ([deploy](infra/deploy/README.md)). After that, merging to
    `main` deploys. `GHCR_TOKEN` in `production.json` must be able to read the `goopei` packages.
10. **Check.** The server's address (`terraform -chdir=infra/lightsail output server_ip`) answers
    nothing on 80 or 443. The hostname shows Cloudflare's login, and after it the app loads and
    `https://<hostname>/api/openapi.json` returns the spec.

## CI and deploys

- **Pull requests** run [ci.yml](.github/workflows/ci.yml): each project's `deploy/ci/ci.sh` in
  the image beside it, the web app's tests and build, and `terraform fmt` and `validate`. It uses
  no secrets. The ruleset on `main` requires its one `ci` check.
- **Merging** goes through GitHub's merge queue, which runs the same checks on the pull request
  as it will land.
- **After a merge**, [deploy.yml](.github/workflows/deploy.yml) builds every image from the merged commit and pushes it to
  `ghcr.io/goopei` tagged with that commit, using only the workflow's own token. It also deploys the projects changed since the last successful deploy.
  [.github/projects](.github/projects) lists each project with the paths that deploy it; running the
  workflow by hand deploys them all. Today the projects are `infra/lightsail/` and `infra/cloudflare/`,
  planned and applied in that order. Everything it runs with is in `secrets/encrypted/terraform.env`; GitHub
  holds only the key that decrypts it, the secret `SOPS_AGE_KEY` on the `production` environment,
  which only `main` can use.

The server deploys itself: a timer on it checks `main` every 5 minutes and runs
`infra/deploy/deploy.sh` when it has moved ([deploy](infra/deploy/README.md)), which pulls that
commit's images; the server builds nothing. Still by hand: publishing E2B templates.
