output "tunnel_token" {
  description = "TUNNEL_TOKEN for secrets/encrypted/production.env: terraform output -raw tunnel_token"
  value       = data.cloudflare_zero_trust_tunnel_cloudflared_token.goop.token
  sensitive   = true
}

output "url" {
  value = "https://${var.hostname}"
}
