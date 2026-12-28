# Lightsail

The one server Goop runs on, as Terraform: a 2 GB Lightsail instance and its firewall, which
allows only SSH from the Lightsail console. What runs on it is `../deploy`.

- `main.tf`: the server and its firewall.
- `host-init.sh`: runs on the server's first boot: swap, Docker, sops and age.
- `variables.tf`: the region, `us-east-2` unless set.

## Apply

Needs Terraform 1.17.3, the state bucket (`../terraform-state`), and a shell with Terraform's
credentials (same place). In it, from the repo root:

```bash
terraform -chdir=infra/lightsail init -backend-config="bucket=$(terraform -chdir=infra/terraform-state output -raw bucket)"
terraform -chdir=infra/lightsail apply
```

The first plan adds 2 resources. `init` is needed once per machine.

The server is protected from replacement (`main.tf`): the database and Temporal's state are on
its disk. Connect to it from the Lightsail console, with Connect using SSH.
