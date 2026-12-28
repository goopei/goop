terraform {
  required_version = "1.17.3"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
  }

  # The state lives in the private bucket ../terraform-state/create.sh makes, never in git. The bucket's
  # name has the account id in it, so `terraform init` is told it (README.md).
  backend "s3" {
    key          = "aws/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}

# Credentials come from the environment: AWS's usual variables.
provider "aws" {
  region = var.region
}
