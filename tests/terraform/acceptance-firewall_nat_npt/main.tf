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

resource "pfsense_firewall_nat_npt" "test" {
  descr     = var.object_name
  disabled  = true
  interface = "wan"
  source = {
    address = "2001:db8:1::/64"
    not     = false
  }
  destination = {
    type    = "prefix"
    address = "2001:db8:2::/64"
    not     = false
  }
}
