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

resource "pfsense_firewall_nat_one_to_one" "test" {
  descr      = var.object_name
  disabled   = true
  interface  = "wan"
  ipprotocol = "inet"
  external = {
    type    = "address"
    address = "192.0.2.10"
  }
  source = {
    type    = "address"
    address = "198.51.100.10/32"
  }
  destination = {
    type = "any"
  }
}
