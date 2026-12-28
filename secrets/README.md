# Secrets

How Goop projects load secrets. One Go module, `github.com/qualanwoodard/goop/secrets`.

- `Store`: gives the value of a secret by name. Code that needs secrets takes a `Store`.
- `File`: the `Store` for local development, read from a JSON file.

Local and production secrets are kept differently:

- **Local**: plain files in `secrets/files/`, which git ignores. Add one by editing `local.json`.
- **Production, and what Terraform runs with**: encrypted files in `secrets/encrypted/`, committed.
  Changing a secret is a commit.

## Local secrets

Everything secret lives in `secrets/files/`, which git ignores as a whole. Named
secrets go in `secrets/files/local.json`; secrets that are files themselves (such
as a private key) sit beside it.

```json
{
  "E2B_API_KEY": "...",
  "POSTGRES_URL": "postgres://goop:goop@host.docker.internal:5432/goop",
  "GITHUB_APP_CLIENT_ID": "...",
  "GITHUB_APP_CLIENT_SECRET": "...",
  "CONNECT_ENCRYPTION_KEY": "<openssl rand -base64 32>",
  "GHCR_USERNAME": "<the GitHub account that owns the images>",
  "GHCR_TOKEN": "<a classic personal access token with write:packages>",
  "LLM_GATEWAY_MASTER_KEY": "sk-<openssl rand -hex 24>",
  "AWS_ACCESS_KEY_ID": "...",
  "AWS_SECRET_ACCESS_KEY": "...",
  "AWS_REGION": "us-east-1"
}
```

The three `AWS_` values let the LLM gateway call Amazon Bedrock. `ANTHROPIC_API_KEY` or
`OPENAI_API_KEY` can be added for models that go to those providers (see `server/llm-gateway/`).

## Encrypted secrets

The files in `secrets/encrypted/` are encrypted with [sops](https://getsops.dev) and
[age](https://age-encryption.org). Each value is encrypted on its own, so a diff shows which secret
changed and not what it is. `../.sops.yaml` lists the keys that can decrypt each file.

| File | Holds | Who can decrypt |
| --- | --- | --- |
| `production.json` | production's `local.json`: the names above, with `POSTGRES_URL` on the compose database | you, the server |
| `production.env` | production's `infra/deploy/.env`: see `../infra/deploy/.env.example` | you, the server |
| `github_app_private_key.pem` | the GitHub App's key | you, the server |
| `terraform.env` | what Terraform runs with: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `CLOUDFLARE_API_TOKEN` | you |

The server decrypts the first three on each deploy (`../infra/deploy/deploy.sh`). It cannot read
`terraform.env`, which can change every account.

### Set up, once

```bash
brew install sops age
mkdir -p ~/.config/sops/age && age-keygen -o ~/.config/sops/age/keys.txt
```

Put the public key it prints in `../.sops.yaml` as `qualan`, and the private key file in your
password manager: without a copy of it, the secrets cannot be read again. Do the same on the server
for `server` (sops and age are already installed there), and bring only the public key back.

### Add or change a secret

```bash
sops secrets/encrypted/production.json    # opens it decrypted in $EDITOR, encrypts on save
git commit -am "Rotate the E2B key"
```

A new file: write it in `secrets/encrypted/` in plain text, run `sops encrypt -i <file>`, then
commit. `go test` here fails while any file in that directory is not encrypted.

After changing who is in `../.sops.yaml`: `sops updatekeys <file>` for each file, and commit.

Git keeps every old version. If a private key leaks, re-encrypting is not enough: change each
secret it could read where it was issued.

## Test

```bash
go test ./...
```
