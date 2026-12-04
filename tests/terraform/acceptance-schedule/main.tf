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
variable "schedule_name" { type = string }
variable "schedule_description" { type = string }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

resource "pfsense_firewall_schedule" "test" {
  name  = var.schedule_name
  descr = var.schedule_description
  timerange = [{
    position   = "1"
    hour       = "09:00-17:00"
    rangedescr = "acceptance"
  }]
}
