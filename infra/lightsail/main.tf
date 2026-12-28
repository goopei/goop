# The one server: everything in ../deploy/compose.yml runs on it. Terraform stops at a machine
# with Docker; shipping Goop to it is ../deploy/deploy.sh.
resource "aws_lightsail_instance" "goop" {
  name              = "goop"
  availability_zone = "${var.region}a"
  blueprint_id      = "ubuntu_24_04"
  # 2 vCPU, 2 GB, 60 GB disk, with a public IPv4 address for outbound traffic. x86: the images are amd64.
  bundle_id = "small_3_0"
  user_data = file("${path.module}/host-init.sh")

  lifecycle {
    # A change to either replaces the server, and with it the database and Temporal's state on its
    # disk. Remove this only to rebuild it on purpose, after backing those up.
    ignore_changes  = [user_data, blueprint_id]
    prevent_destroy = true
  }
}

# This is the whole firewall: every rule not listed is removed, so 80 and 443, which Lightsail
# opens by default, are closed. Goop is reached only through the tunnel, which connects outward.
resource "aws_lightsail_instance_public_ports" "goop" {
  instance_name = aws_lightsail_instance.goop.name

  # SSH from the Lightsail console's "Connect using SSH" only.
  port_info {
    protocol          = "tcp"
    from_port         = 22
    to_port           = 22
    cidr_list_aliases = ["lightsail-connect"]
  }
}
