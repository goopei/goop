# Terraform state

The private, versioned S3 bucket that holds the Terraform state of `../lightsail` and
`../cloudflare`. Terraform itself, applied once before either of them.

Every Terraform command, here and in those folders, runs with the credentials in
`../../secrets/encrypted/terraform.env` (see `../../secrets`). From the repo root, a shell that has
them, to leave with `exit`:

```bash
sops exec-env secrets/encrypted/terraform.env "$SHELL"
```

In it:

```bash
terraform -chdir=infra/terraform-state init
terraform -chdir=infra/terraform-state apply
```

The bucket's name, which the other folders' `terraform init` is told:

```bash
terraform -chdir=infra/terraform-state output -raw bucket
```

This folder's own state stays on the machine that applied it (`terraform.tfstate`, ignored by
git). It describes only the bucket: if the file is lost, `terraform import aws_s3_bucket.state
<bucket>` brings it back.

Cloudflare's state holds the tunnel's token in plain text, so states stay in the bucket: never
copy one into the repo.
