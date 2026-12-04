locals {
  branch_document_arn  = "arn:${data.aws_partition.current.partition}:ssm:${var.region}:${var.account_id}:document/${local.name}-branch-*"
  branch_parameter_arn = "arn:${data.aws_partition.current.partition}:ssm:${var.region}:${var.account_id}:parameter/${local.name}/branch/*"
}

data "aws_iam_policy_document" "branch_assume" {
  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]
    principals {
      type        = "Federated"
      identifiers = ["arn:${data.aws_partition.current.partition}:iam::${var.account_id}:oidc-provider/token.actions.githubusercontent.com"]
    }
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:repository_id"
      values   = [var.github_repository_id]
    }
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:repository_owner_id"
      values   = [var.github_owner_id]
    }
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:ref"
      values   = ["refs/heads/main"]
    }
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:workflow"
      values   = ["Build and deploy", "Quality assurance CI"]
    }
    condition {
      test     = "StringLike"
      variable = "token.actions.githubusercontent.com:sub"
      values   = ["repo:${local.github_immutable_repository}:repository_id:${var.github_repository_id}:run_id:*:run_attempt:*"]
    }
    condition {
      test     = "Null"
      variable = "token.actions.githubusercontent.com:environment"
      values   = ["true"]
    }
  }
}

resource "aws_iam_role" "branch" {
  name               = "${local.name}-branch"
  assume_role_policy = data.aws_iam_policy_document.branch_assume.json
}

data "aws_iam_policy_document" "branch" {
  statement {
    actions   = ["ssm:StartSession"]
    resources = ["${local.ec2_arn}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Project"
      values   = [local.name]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/RunSubject"
      values   = ["&{token.actions.githubusercontent.com:sub}"]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Name"
      values   = ["${local.name}-relay"]
    }
  }
  statement {
    actions   = ["ssm:StartSession"]
    resources = [local.branch_document_arn]
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/RunSubject"
      values   = ["&{token.actions.githubusercontent.com:sub}"]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
  }
  statement {
    actions   = ["ssm:GetParameter"]
    resources = [local.branch_parameter_arn]
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/RunSubject"
      values   = ["&{token.actions.githubusercontent.com:sub}"]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
  }
  statement {
    actions   = ["ssmmessages:OpenDataChannel", "ssm:TerminateSession"]
    resources = ["arn:${data.aws_partition.current.partition}:ssm:${var.region}:${var.account_id}:session/*"]
    condition {
      test     = "StringEquals"
      variable = "ssm:resourceTag/aws:ssmmessages:session-id"
      values   = ["&{aws:userid}"]
    }
  }
}

resource "aws_iam_role_policy" "branch" {
  name   = local.name
  role   = aws_iam_role.branch.id
  policy = data.aws_iam_policy_document.branch.json
}

output "branch_role_arn" { value = aws_iam_role.branch.arn }
