data "aws_iam_role" "github" {
  name = var.github_role_name
}

locals {
  github_trust = jsondecode(data.aws_iam_role.github.assume_role_policy).Statement
}

data "aws_iam_policy_document" "github" {
  statement {
    actions = ["ec2:DescribeInstances", "ec2:DescribeInstanceAttribute", "ec2:DescribeInstanceCreditSpecifications",
      "ec2:DescribeInstanceTypes",
      "ec2:DescribeImages", "ec2:DescribeSubnets", "ec2:DescribeSecurityGroups", "ec2:DescribeVolumes",
    "ec2:DescribeTags", "ssm:DescribeInstanceInformation"]
    resources = ["*"]
  }
  statement {
    actions = ["ec2:RunInstances"]
    resources = [
      "arn:${data.aws_partition.current.partition}:ec2:${var.region}::image/${var.pfsense_ami}",
      "arn:${data.aws_partition.current.partition}:ec2:${var.region}::image/${var.relay_ami}",
      "${local.ec2_arn}:subnet/${aws_subnet.acceptance.id}",
      "${local.ec2_arn}:security-group/${aws_security_group.firewall.id}",
      "${local.ec2_arn}:security-group/${aws_security_group.relay.id}",
      "${local.ec2_arn}:network-interface/*",
      "${local.ec2_arn}:volume/*",
    ]
  }
  statement {
    actions   = ["ec2:RunInstances"]
    resources = ["${local.ec2_arn}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Project"
      values   = [local.name]
    }
    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
    condition {
      test     = "Null"
      variable = "aws:RequestTag/ExpiresAt"
      values   = ["false"]
    }
    condition {
      test     = "Null"
      variable = "aws:RequestTag/RunId"
      values   = ["false"]
    }
    condition {
      test     = "StringEquals"
      variable = "ec2:InstanceType"
      values   = ["t3.micro"]
    }
  }
  statement {
    actions   = ["ec2:CreateTags"]
    resources = ["${local.ec2_arn}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Project"
      values   = [local.name]
    }
    condition {
      test     = "StringEquals"
      variable = "ec2:CreateAction"
      values   = ["RunInstances"]
    }
  }
  statement {
    actions   = ["ec2:TerminateInstances"]
    resources = ["${local.ec2_arn}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "ec2:ResourceTag/Project"
      values   = [local.name]
    }
    condition {
      test     = "StringEquals"
      variable = "ec2:ResourceTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
  }
  statement {
    actions   = ["iam:GetInstanceProfile"]
    resources = [aws_iam_instance_profile.relay.arn]
  }
  statement {
    actions   = ["iam:PassRole"]
    resources = [aws_iam_role.relay.arn]
    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["ec2.amazonaws.com"]
    }
  }
  statement {
    actions   = ["ssm:StartSession"]
    resources = ["${local.ec2_arn}:instance/*"]
    condition {
      test     = "StringEquals"
      variable = "ssm:resourceTag/Project"
      values   = [local.name]
    }
    condition {
      test     = "StringEquals"
      variable = "ssm:resourceTag/AcceptanceVpc"
      values   = [aws_vpc.acceptance.id]
    }
    condition {
      test     = "StringEquals"
      variable = "ssm:resourceTag/Name"
      values   = ["${local.name}-relay"]
    }
  }
  statement {
    actions = ["ssm:StartSession"]
    resources = [
      "arn:${data.aws_partition.current.partition}:ssm:${var.region}::document/AWS-StartPortForwardingSessionToRemoteHost"
    ]
  }
  statement {
    actions = [
      "ssm:CreateDocument", "ssm:DeleteDocument", "ssm:DescribeDocument", "ssm:AddTagsToResource",
      "ssm:ListTagsForResource",
    ]
    resources = [local.branch_document_arn]
  }
  statement {
    actions = [
      "ssm:PutParameter", "ssm:DeleteParameter", "ssm:AddTagsToResource", "ssm:ListTagsForResource",
    ]
    resources = [local.branch_parameter_arn]
  }
  statement {
    actions   = ["ssmmessages:OpenDataChannel", "ssm:TerminateSession"]
    resources = ["arn:${data.aws_partition.current.partition}:ssm:${var.region}:${data.aws_caller_identity.current.account_id}:session/*"]
    condition {
      test     = "StringEquals"
      variable = "ssm:resourceTag/aws:ssmmessages:session-id"
      values   = ["&{aws:userid}"]
    }
  }
}

resource "aws_iam_role_policy" "github" {
  name   = local.name
  role   = var.github_role_name
  policy = data.aws_iam_policy_document.github.json
  lifecycle {
    precondition {
      condition = anytrue([for statement in local.github_trust : try(statement.Effect == "Allow", false)]) && alltrue([
        for statement in local.github_trust : try(
          statement.Effect == "Deny" || (
            statement.Effect == "Allow" &&
            statement.Action == "sts:AssumeRoleWithWebIdentity" &&
            statement.Principal.Federated == "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:oidc-provider/token.actions.githubusercontent.com" &&
            statement.Condition.StringEquals["token.actions.githubusercontent.com:aud"] == "sts.amazonaws.com" &&
            (
              try(statement.Condition.StringEquals["token.actions.githubusercontent.com:sub"] ==
              "repo:${local.github_immutable_repository}:ref:refs/heads/main", false) ||
              try(
                statement.Condition.StringEquals["token.actions.githubusercontent.com:repository_id"] == var.github_repository_id &&
                statement.Condition.StringEquals["token.actions.githubusercontent.com:repository_owner_id"] == var.github_owner_id &&
                (try(statement.Condition.StringEquals["token.actions.githubusercontent.com:ref"] == "refs/heads/main", false) ||
                try(statement.Condition.StringLike["token.actions.githubusercontent.com:ref"] == "refs/heads/*", false)) &&
                length(flatten([statement.Condition.StringEquals["token.actions.githubusercontent.com:workflow"]])) > 0 &&
                alltrue([for workflow in flatten([statement.Condition.StringEquals["token.actions.githubusercontent.com:workflow"]]) :
                  contains(["Build and deploy", "Quality assurance CI"], workflow)
                ]) &&
                statement.Condition.StringEquals["token.actions.githubusercontent.com:environment"] == "acceptance-provision" &&
                toset(statement.Condition.StringLike["token.actions.githubusercontent.com:sub"]) == toset([
                  "repo:${local.github_immutable_repository}:environment:acceptance-provision",
                  "repo:${local.github_immutable_repository}:repository_id:${var.github_repository_id}:run_id:*:run_attempt:*",
                ]), false
              )
            )
          ), false
        )
      ])
      error_message = "The existing role must use the documented GitHub provisioning-environment trust."
    }
  }
}
