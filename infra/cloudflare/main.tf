# Everything in front of Goop: the hostname, the Access login that guards it, and the tunnel that
# carries requests to Caddy on the server. The zone itself is not managed here: it came with
# buying the domain.
data "cloudflare_zone" "goop" {
  filter = {
    name = var.zone
  }
}

locals {
  account_id = data.cloudflare_zone.goop.account.id
}

# Access: Goop has no sign-in of its own yet, so Cloudflare asks for one first. It guards this
# hostname only; sandboxes are on E2B's domain and are not behind it.
resource "cloudflare_zero_trust_access_policy" "goop" {
  account_id = local.account_id
  name       = "Goop: allowed people"
  decision   = "allow"
  include    = [for email in var.access_emails : { email = { email = email } }]
}

resource "cloudflare_zero_trust_access_application" "goop" {
  account_id       = local.account_id
  name             = "Goop"
  type             = "self_hosted"
  domain           = var.hostname
  session_duration = "24h"
  policies = [{
    id         = cloudflare_zero_trust_access_policy.goop.id
    precedence = 1
  }]
}

# The tunnel: cloudflared on the server (infra/deploy/compose.yml) connects out to Cloudflare with this
# tunnel's token, so the server needs no open web ports.
resource "cloudflare_zero_trust_tunnel_cloudflared" "goop" {
  account_id = local.account_id
  name       = "goop"
  config_src = "cloudflare"
}

resource "cloudflare_zero_trust_tunnel_cloudflared_config" "goop" {
  account_id = local.account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.goop.id
  config = {
    ingress = [
      {
        hostname = var.hostname
        service  = "http://caddy:80" # the caddy service in infra/deploy/compose.yml
      },
      {
        service = "http_status:404" # the catch-all cloudflared requires
      },
    ]
  }
}

data "cloudflare_zero_trust_tunnel_cloudflared_token" "goop" {
  account_id = local.account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.goop.id
}

resource "cloudflare_dns_record" "goop" {
  zone_id = data.cloudflare_zone.goop.id
  name    = var.hostname
  type    = "CNAME"
  content = "${cloudflare_zero_trust_tunnel_cloudflared.goop.id}.cfargotunnel.com"
  proxied = true
  ttl     = 1 # automatic, as a proxied record requires

  # The hostname must never resolve before Access guards it.
  depends_on = [cloudflare_zero_trust_access_application.goop]
}
