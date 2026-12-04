terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.0"
    }
  }
}

variable "region" { type = string }
variable "account_id" { type = string }
variable "vpc_cidr" {
  type = string
  validation {
    condition = can(cidrnetmask(var.vpc_cidr)) && try(
      tonumber(split("/", var.vpc_cidr)[1]) >= 16 && tonumber(split("/", var.vpc_cidr)[1]) <= 20, false
    )
    error_message = "Use an IPv4 VPC CIDR with a prefix between /16 and /20."
  }
}
variable "pfsense_ami" { type = string }
variable "relay_ami" { type = string }
variable "alarm_email" { type = string }
variable "github_repository" {
  type    = string
  default = "geo-gaussian/terraform-provider-pfsense-nexus"
}
variable "github_role_name" {
  type    = string
  default = "acceptance-tests"
}
variable "github_repository_id" { type = string }
variable "github_owner_id" { type = string }

provider "aws" {
  region              = var.region
  allowed_account_ids = [var.account_id]
}

data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}
data "aws_availability_zones" "available" {
  state = "available"
}

locals {
  name    = "pfsense-nexus-acceptance"
  ec2_arn = "arn:${data.aws_partition.current.partition}:ec2:${var.region}:${data.aws_caller_identity.current.account_id}"
}

resource "aws_vpc" "acceptance" {
  cidr_block           = var.vpc_cidr
  enable_dns_support   = true
  enable_dns_hostnames = true
  tags                 = { Name = local.name }
}

resource "aws_internet_gateway" "acceptance" {
  vpc_id = aws_vpc.acceptance.id
  tags   = { Name = local.name }
}

resource "aws_subnet" "acceptance" {
  vpc_id            = aws_vpc.acceptance.id
  cidr_block        = cidrsubnet(var.vpc_cidr, 8, 1)
  availability_zone = data.aws_availability_zones.available.names[0]
  tags              = { Name = local.name }
}

resource "aws_route_table" "acceptance" {
  vpc_id = aws_vpc.acceptance.id
  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.acceptance.id
  }
  tags = { Name = local.name }
}

resource "aws_route_table_association" "acceptance" {
  subnet_id      = aws_subnet.acceptance.id
  route_table_id = aws_route_table.acceptance.id
}

resource "aws_security_group" "relay" {
  name   = "${local.name}-relay"
  vpc_id = aws_vpc.acceptance.id
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_security_group" "firewall" {
  name   = "${local.name}-firewall"
  vpc_id = aws_vpc.acceptance.id
  ingress {
    from_port       = 443
    to_port         = 443
    protocol        = "tcp"
    security_groups = [aws_security_group.relay.id]
  }
  ingress {
    from_port       = 8443
    to_port         = 8443
    protocol        = "tcp"
    security_groups = [aws_security_group.relay.id]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

data "aws_iam_policy_document" "relay_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ec2.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "relay" {
  name               = "${local.name}-relay"
  assume_role_policy = data.aws_iam_policy_document.relay_assume.json
}

resource "aws_iam_role_policy_attachment" "relay" {
  role       = aws_iam_role.relay.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

resource "aws_iam_instance_profile" "relay" {
  name = "${local.name}-relay"
  role = aws_iam_role.relay.name
}

output "subnet_id" { value = aws_subnet.acceptance.id }
output "firewall_security_group_id" { value = aws_security_group.firewall.id }
output "relay_security_group_id" { value = aws_security_group.relay.id }
output "relay_instance_profile" { value = aws_iam_instance_profile.relay.name }
output "vpc_id" { value = aws_vpc.acceptance.id }
