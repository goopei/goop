#!/bin/sh
# Makes the bucket that holds the Terraform state of ../lightsail and ../cloudflare, if it is not
# there, and sets it private and versioned either way. The AWS CLI and not Terraform, which would
# need somewhere to keep this bucket's own state. The deploy workflow runs it before every apply.
#
#   sops exec-env secrets/encrypted/terraform.env infra/terraform-state/create.sh
set -eu
region=us-east-2 # the backends' region in ../lightsail and ../cloudflare versions.tf

aws s3api head-bucket --bucket "$TF_STATE_BUCKET" 2>/dev/null ||
	aws s3api create-bucket --bucket "$TF_STATE_BUCKET" --region $region \
		--create-bucket-configuration LocationConstraint=$region >/dev/null
# Cloudflare's state holds the tunnel's token: nobody outside the account reads it.
aws s3api put-public-access-block --bucket "$TF_STATE_BUCKET" --region $region --public-access-block-configuration \
	BlockPublicAcls=true,BlockPublicPolicy=true,IgnorePublicAcls=true,RestrictPublicBuckets=true
# Every earlier state stays recoverable.
aws s3api put-bucket-versioning --bucket "$TF_STATE_BUCKET" --region $region --versioning-configuration Status=Enabled
