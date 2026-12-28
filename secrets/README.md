# Secrets

How Goop projects load secrets. One Go module, `github.com/qualanwoodard/goop/secrets`.

- `contract.json`: every secret Goop has and which part of Goop reads it. The one place to add,
  rename or remove a secret.
- `contract.gen.go`: the contract as Go, written by `go generate`: a constant for each secret
  (`secrets.PostgresURL`) and each reader (`secrets.APIServer`).
- `Open(path, reader)`: the secrets file at path, for one reader. It fails at startup if the file
  lacks a secret the reader needs, and refuses to give a reader a secret that is not its own.
- `Store`: gives the value of a secret by name. Code that needs secrets takes a `Store`.

Local and production secrets are kept differently:

- **Local**: plain files in `secrets/files/`, which git ignores. Add one by editing `local.json`.
- **Production, and what Terraform runs with**: encrypted files in `secrets/encrypted/`, committed.
  Changing a secret is a commit.

## The contract

To add a secret, or let another part of Goop read one: edit `contract.json`, run `go generate`
here, and put the value in `secrets/files/local.json` and `secrets/encrypted/production.json`.
CI (`go test` here and in each project) fails when any of these disagree:

| What | Checked against the contract |
| --- | --- |
| `contract.gen.go` | is what `contract.json` generates |
| `encrypted/production.json`, `production.env`, `terraform.env` | hold exactly its names (sops leaves names readable, so no key is needed) |
| `deploy/config.yml` and `config.production.yml` of the API server and the worker | refer only to their reader's secrets |
| `infra/deploy/compose.yml`, `.env.example` | use exactly `deploy_env` |
| `infra/deploy/deploy.sh` | extracts exactly the `deploy` reader's secrets |
| `server/llm-gateway/deploy/Makefile` | passes exactly the gateway's secrets |

A secret marked `optional` need not be stored everywhere. Not checked: a secret a reader is given
and no longer uses.

## Local secrets

Everything secret lives in `secrets/files/`, which git ignores as a whole. Named
secrets go in `secrets/files/local.json`; secrets that are files themselves (such
as a private key) sit beside it.

`contract.json` lists the names and what each is. The three `AWS_` values let the LLM gateway call
Amazon Bedrock; `ANTHROPIC_API_KEY` or `OPENAI_API_KEY` can be added for models that go to those
providers (see `server/llm-gateway/`).

## Encrypted secrets

The files in `secrets/encrypted/` are encrypted with [sops](https://getsops.dev) and
[age](https://age-encryption.org). Each value is encrypted on its own, so a diff shows which secret
changed and not what it is. `../.sops.yaml` lists the keys that can decrypt each file.

| File | Holds | Who can decrypt |
| --- | --- | --- |
| `production.json` | production's `local.json`: the contract's `secrets`, with `POSTGRES_URL` on the compose database | you, the server |
| `production.env` | production's `infra/deploy/.env`: the contract's `deploy_env`, see `../infra/deploy/.env.example` | you, the server |
| `github_app_private_key.pem` | the GitHub App's key | you, the server |
| `terraform.env` | what Terraform runs with: the contract's `terraform_env` (`TF_VAR_access_emails` is a JSON list) | you, the deploy workflow |

The server decrypts the first three on each deploy (`../infra/deploy/deploy.sh`). It cannot read
`terraform.env`, which can change every account.

### Set up, once

```bash
brew install sops age
mkdir -p ~/Library/Application\ Support/sops/age && age-keygen -o ~/Library/Application\ Support/sops/age/keys.txt
```

That is where sops looks on a Mac; on Linux, the server included, it is `~/.config/sops/age/keys.txt`.

Put the public key it prints in `../.sops.yaml` as `qualan`, and the private key file in your
password manager: without a copy of it, the secrets cannot be read again. Do the same on the server
for `server` (sops and age are already installed there), and bring only the public key back.

The deploy workflow has a key of its own, `ci`, and it is the only secret GitHub holds:

```bash
age-keygen | grep AGE-SECRET-KEY | gh secret set SOPS_AGE_KEY --env production
```

Put the public key it prints in `../.sops.yaml` as `ci`. The private key is kept nowhere else: to
replace it, run this again, change `ci`, and `sops updatekeys secrets/encrypted/terraform.env`.

### Add or change a secret

```bash
sops secrets/encrypted/production.json    # opens it decrypted in $EDITOR, encrypts on save
git commit -am "Rotate the E2B key"
```

A new file: write it in `secrets/encrypted/` in plain text, run `sops encrypt -i <file>`, then
commit. `go test` here fails while any file in that directory is not encrypted, or does not hold
what the contract says.

After changing who is in `../.sops.yaml`: `sops updatekeys <file>` for each file, and commit.

Git keeps every old version. If a private key leaks, re-encrypting is not enough: change each
secret it could read where it was issued.

## Test

```bash
go test ./...
```
