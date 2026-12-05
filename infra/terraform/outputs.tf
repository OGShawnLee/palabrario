output "resource_group_name" {
  description = "Name of the Azure resource group."
  value       = azurerm_resource_group.main.name
}

output "public_ip" {
  description = "Static public IP address of the VM."
  value       = azurerm_public_ip.main.ip_address
}

output "fqdn" {
  description = "Fully qualified domain name assigned to the public IP."
  value       = azurerm_public_ip.main.fqdn
}

output "app_url" {
  description = "HTTPS base URL for Palabrario."
  value       = "https://${azurerm_public_ip.main.fqdn}"
}

output "ssh_command" {
  description = "SSH command to connect to the VM."
  value       = "ssh -i ${trimsuffix(var.ssh_public_key_path, ".pub")} ${var.admin_username}@${azurerm_public_ip.main.fqdn}"
}
