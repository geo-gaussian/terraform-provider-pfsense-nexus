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

resource "pfsense_firewall_nat_port_forward" "test" {
  descr                   = var.object_name
  disabled                = true
  interface               = "wan"
  ipprotocol              = "inet"
  protocol                = "tcp"
  filter_rule_association = ""
  source = {
    type = "any"
  }
  destination = {
    type    = "address"
    address = "192.0.2.20/32"
    port    = "40000"
  }
  target = {
    type    = "address"
    address = "198.51.100.20"
    port    = "40001"
  }
}
