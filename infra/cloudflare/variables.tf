variable "zone" {
  description = "The domain as Cloudflare holds it, e.g. example.com."
  type        = string
}

variable "hostname" {
  description = "Where Goop is reached: the zone itself or a name under it, e.g. app.example.com. Keep api.public_url and github.callback_url in server/api-server/deploy/config.production.yml on it."
  type        = string

  validation {
    condition     = var.hostname == var.zone || endswith(var.hostname, ".${var.zone}")
    error_message = "hostname must be the zone or a name under it."
  }
}

variable "access_emails" {
  # Sensitive because the repo and its deploy logs are public: a plan must not print who they are.
  description = "The only people Cloudflare Access lets through to Goop."
  type        = set(string)
  sensitive   = true

  validation {
    condition     = length(var.access_emails) > 0
    error_message = "Without an email nobody can reach Goop."
  }
}
