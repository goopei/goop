# Cloudflare

Everything in front of Goop, as Terraform: the tunnel that carries requests to Caddy on the
server, the hostname's DNS record, and the Access login that guards it. The domain itself was
bought in Cloudflare's dashboard and is not managed here.

- `main.tf`: Access, the tunnel, the DNS record.
- `variables.tf`, `terraform.tfvars.example`: the domain, the hostname and who may sign in.
- `outputs.tf`: the tunnel's token.

## Before the first apply

- Zero Trust opened once in the Cloudflare dashboard, to pick its team name and the free plan.
  Access then signs people in with a one-time code by email.
- `CLOUDFLARE_API_TOKEN` in `../../secrets/encrypted/terraform.env`: a token made at My Profile →
  API Tokens with, for the account, *Cloudflare Tunnel: Edit* and *Access: Apps and Policies:
  Edit*, and for the zone, *Zone: Read* and *DNS: Edit*.
- `terraform.tfvars`, copied from `terraform.tfvars.example`. Git ignores it: it names who may
  sign in.

## Apply

Needs Terraform 1.17.3, the state bucket (`../terraform-state`), and a shell with Terraform's
credentials (same place). In it, from the repo root:

```bash
terraform -chdir=infra/cloudflare init -backend-config="bucket=$(terraform -chdir=infra/terraform-state output -raw bucket)"
terraform -chdir=infra/cloudflare apply
```

The first plan adds 5 resources. `init` is needed once per machine.

The tunnel's token, for `TUNNEL_TOKEN` in `../../secrets/encrypted/production.env`:

```bash
terraform -chdir=infra/cloudflare output -raw tunnel_token
```
