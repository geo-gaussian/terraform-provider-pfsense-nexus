terraform {
  required_providers {
    pfsense = { source = "geo-gaussian/pfsense-nexus" }
  }
}

variable "nexus_url" { type = string }
variable "nexus_username" { type = string }
variable "nexus_password" {
  type      = string
  sensitive = true
}
variable "nexus_insecure" { type = bool }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

ephemeral "pfsense_wireguard_key_pair" "test" {}

resource "terraform_data" "verify" {
  provisioner "local-exec" {
    command = "./check-key.sh"
    environment = {
      PFSENSE_EPHEMERAL_PRIVATE_KEY = ephemeral.pfsense_wireguard_key_pair.test.private_key
      PFSENSE_EPHEMERAL_PUBLIC_KEY  = ephemeral.pfsense_wireguard_key_pair.test.public_key
    }
  }
}
