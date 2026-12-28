# Terraform state

The private, versioned S3 bucket that holds the Terraform state of `../lightsail` and
`../cloudflare`. `create.sh` makes it with the AWS CLI if it is not there, and the deploy workflow
runs that before every apply, so there is nothing to do by hand.

Its name is `TF_STATE_BUCKET` in `../../secrets/encrypted/terraform.env` (see `../../secrets`):
`goop-terraform-state-<the AWS account id>`, since bucket names are global.

Every Terraform command in those folders runs with the credentials in that file. From the repo
root, a shell that has them, to leave with `exit`:

```bash
sops exec-env secrets/encrypted/terraform.env "$SHELL"
```

Cloudflare's state holds the tunnel's token in plain text, so states stay in the bucket: never
copy one into the repo. Nothing here deletes the bucket.
