terraform {
  required_version = "1.17.3"

  required_providers {
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "5.30.0"
    }
  }

  # The state holds the tunnel's token, so it lives in the private bucket ../terraform-state
  # makes, never in git. The bucket's name has the account id in it, so `terraform init` is told
  # it (README.md).
  backend "s3" {
    key          = "cloudflare/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}

# Credentials come from the environment: CLOUDFLARE_API_TOKEN, and AWS's usual variables for the state.
provider "cloudflare" {}
