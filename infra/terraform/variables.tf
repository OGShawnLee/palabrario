variable "subscription_id" {
  type        = string
  description = "Azure subscription ID where Palabrario resources will be provisioned."
}

variable "dns_label" {
  type        = string
  description = "Azure public IP DNS name label (lowercase alphanumeric and hyphens, e.g. palabrario)."

  validation {
    condition     = can(regex("^[a-z0-9]([a-z0-9-]{1,61}[a-z0-9])?$", var.dns_label))
    error_message = "dns_label must be 3-63 characters, lowercase alphanumeric or hyphens, starting and ending with alphanumeric."
  }
}

variable "project_name" {
  type        = string
  description = "Project name prefix used for Azure resource naming."
  default     = "palabrario"
}

variable "location" {
  type        = string
  description = "Azure region for all resources."
  default     = "eastus"
}

variable "vm_size" {
  type        = string
  description = "Azure VM size (e.g. Standard_B1ms or Standard_B2s)."
  default     = "Standard_B1ms"
}

variable "admin_username" {
  type        = string
  description = "Linux admin username on the VM."
  default     = "azureuser"
}

variable "ssh_public_key_path" {
  type        = string
  description = "Path to the SSH public key installed on the VM."
  default     = "~/.ssh/palabrario_azure.pub"
}

variable "ssh_allowed_cidr" {
  type        = string
  description = "Source CIDR allowed to connect over SSH (port 22)."
  default     = "*"
}
