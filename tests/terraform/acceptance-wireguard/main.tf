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
variable "wireguard_private_key" {
  type      = string
  sensitive = true
}
variable "wireguard_public_key" { type = string }
variable "wireguard_peer_public_key" { type = string }
variable "wireguard_description" { type = string }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

resource "pfsense_wireguard_settings" "test" {
  enable = true
}

resource "pfsense_wireguard_tunnel" "test" {
  name       = "tun_wg0"
  privatekey = var.wireguard_private_key
  publickey  = var.wireguard_public_key
  descr      = var.wireguard_description
  enabled    = true
  listenport = 51820
  addresses  = [{ address = "198.18.0.1/24" }]
  depends_on = [pfsense_wireguard_settings.test]
}

resource "pfsense_wireguard_peer" "test" {
  publickey  = var.wireguard_peer_public_key
  tun        = pfsense_wireguard_tunnel.test.name
  descr      = var.wireguard_description
  enabled    = true
  allowedips = [{ address = "198.18.1.0/24" }]
}

data "pfsense_wireguard_tunnel_conf" "test" {
  name = pfsense_wireguard_tunnel.test.name
}
