terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

variable "region" { type = string }
variable "account_id" { type = string }
variable "subnet_id" { type = string }
variable "vpc_id" { type = string }
variable "firewall_security_group_id" { type = string }
variable "relay_security_group_id" { type = string }
variable "relay_instance_profile" { type = string }
variable "pfsense_ami" { type = string }
variable "relay_ami" { type = string }
variable "run_id" { type = string }
variable "run_subject" {
  type    = string
  default = ""
}
variable "expires_at" { type = string }
variable "password" {
  type      = string
  sensitive = true
}

provider "aws" {
  region              = var.region
  allowed_account_ids = [var.account_id]
}

locals {
  tags = merge({
    Project       = "pfsense-nexus-acceptance"
    RunId         = var.run_id
    ExpiresAt     = var.expires_at
    AcceptanceVpc = var.vpc_id
  }, var.run_subject == "" ? {} : { RunSubject = var.run_subject })
}

resource "aws_instance" "relay" {
  ami                         = var.relay_ami
  instance_type               = "t3.micro"
  subnet_id                   = var.subnet_id
  vpc_security_group_ids      = [var.relay_security_group_id]
  associate_public_ip_address = true
  iam_instance_profile        = var.relay_instance_profile
  tags                        = merge(local.tags, { Name = "pfsense-nexus-acceptance-relay" })
  root_block_device {
    encrypted             = true
    delete_on_termination = true
  }
  metadata_options {
    http_tokens = "required"
  }
}

resource "aws_instance" "firewall" {
  ami                         = var.pfsense_ami
  instance_type               = "t3.micro"
  subnet_id                   = var.subnet_id
  vpc_security_group_ids      = [var.firewall_security_group_id]
  associate_public_ip_address = true
  user_data                   = "password=${var.password}"
  user_data_replace_on_change = true
  tags                        = merge(local.tags, { Name = "pfsense-nexus-acceptance-firewall" })
  root_block_device {
    encrypted             = true
    delete_on_termination = true
  }
}

output "relay_id" { value = aws_instance.relay.id }
output "firewall_id" { value = aws_instance.firewall.id }
output "relay_private_ip" { value = aws_instance.relay.private_ip }
output "firewall_private_ip" { value = aws_instance.firewall.private_ip }
