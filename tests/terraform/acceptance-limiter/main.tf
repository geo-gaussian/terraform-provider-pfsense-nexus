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
variable "limiter_name" { type = string }
variable "limiter_description" { type = string }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

resource "pfsense_firewall_limiter" "test" {
  name        = var.limiter_name
  enabled     = false
  description = var.limiter_description
  mask        = "none"
  aqm         = "droptail"
  sched       = "fifo"
  bandwidth = [{
    bw      = 100
    bwscale = "Mb"
  }]
}
