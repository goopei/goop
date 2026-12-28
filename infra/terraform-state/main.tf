# The bucket that holds the Terraform state of ../lightsail and ../cloudflare. Applied once, before
# either. Its own state stays on the machine that applied it: it describes only this bucket, which
# `terraform import aws_s3_bucket.state <bucket>` recovers if that file is lost.
terraform {
  required_version = "1.17.3"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
  }
}

provider "aws" {
  region = "us-east-2" # the backends' region in ../lightsail and ../cloudflare versions.tf
}

data "aws_caller_identity" "current" {}

resource "aws_s3_bucket" "state" {
  # Bucket names are global, so the account id makes it ours.
  bucket = "goop-terraform-state-${data.aws_caller_identity.current.account_id}"

  lifecycle {
    prevent_destroy = true
  }
}

# Cloudflare's state holds the tunnel's token: nobody outside the account reads it.
resource "aws_s3_bucket_public_access_block" "state" {
  bucket                  = aws_s3_bucket.state.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# Every earlier state stays recoverable.
resource "aws_s3_bucket_versioning" "state" {
  bucket = aws_s3_bucket.state.id

  versioning_configuration {
    status = "Enabled"
  }
}

output "bucket" {
  value = aws_s3_bucket.state.bucket
}
