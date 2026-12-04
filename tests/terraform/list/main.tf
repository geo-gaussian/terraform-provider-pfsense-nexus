terraform {
  required_providers {
    pfsense-nexus = {
      source  = "geo-gaussian/pfsense-nexus"
      version = "0.0.1"
    }
  }
}

variable "nexus_url" { type = string }
variable "nexus_username" { type = string }
variable "nexus_password" {
  type      = string
  sensitive = true
}
variable "nexus_insecure" {
  type    = bool
  default = true
}

provider "pfsense-nexus" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}
