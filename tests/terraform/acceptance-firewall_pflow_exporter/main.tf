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
variable "object_name" { type = string }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

resource "pfsense_firewall_pflow_exporter" "test" {
  descr   = var.object_name
  enable  = false
  src     = "127.0.0.1"
  srcport = 2055
  dst     = "127.0.0.1"
  dstport = 2056
  proto   = "10"
  domain  = 1
}
