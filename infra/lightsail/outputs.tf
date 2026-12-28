output "server_ip" {
  description = "Only for checking that nothing answers on it."
  value       = aws_lightsail_instance.goop.public_ip_address
}
