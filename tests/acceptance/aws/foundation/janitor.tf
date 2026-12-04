data "archive_file" "janitor" {
  type        = "zip"
  source_file = "${path.module}/../janitor/index.mjs"
  output_path = "${path.module}/.terraform/janitor.zip"
}

locals {
  janitor_document_arn  = "arn:${data.aws_partition.current.partition}:ssm:${var.region}:${var.account_id}:document/${local.name}-branch-*"
  janitor_parameter_arn = "arn:${data.aws_partition.current.partition}:ssm:${var.region}:${var.account_id}:parameter/${local.name}/branch/*"
}

data "aws_iam_policy_document" "janitor_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "janitor" {
  name               = "${local.name}-janitor"
  assume_role_policy = data.aws_iam_policy_document.janitor_assume.json
}

resource "aws_cloudwatch_log_group" "janitor" {
  name              = "/aws/lambda/${local.name}-janitor"
  retention_in_days = 14
}

data "aws_iam_policy_document" "janitor" {
  statement {
    actions   = ["ec2:DescribeInstances"]
    resources = ["*"]
  }
  statement {
    actions   = ["ssm:ListDocuments", "ssm:DescribeParameters"]
    resources = ["*"]
  }
  statement {
    actions   = ["ssm:ListTagsForResource"]
    resources = [local.janitor_document_arn, local.janitor_parameter_arn]
  }
  statement {
    actions   = ["ssm:DeleteDocument"]
    resources = [local.janitor_document_arn]
    condition {
      test     = "StringEquals"
      variable = "ssm:DocumentType"
      values   = ["Session"]
    }
  }
  statement {
    actions   = ["ssm:DeleteParameter"]
    resources = [local.janitor_parameter_arn]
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
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.janitor.arn}:*"]
  }
}

resource "aws_iam_role_policy" "janitor" {
  name   = local.name
  role   = aws_iam_role.janitor.id
  policy = data.aws_iam_policy_document.janitor.json
}

resource "aws_lambda_function" "janitor" {
  function_name    = "${local.name}-janitor"
  role             = aws_iam_role.janitor.arn
  handler          = "index.handler"
  runtime          = "nodejs24.x"
  filename         = data.archive_file.janitor.output_path
  source_code_hash = data.archive_file.janitor.output_base64sha256
  timeout          = 60
  environment {
    variables = { ACCEPTANCE_VPC_ID = aws_vpc.acceptance.id }
  }
  depends_on = [aws_iam_role_policy.janitor, aws_cloudwatch_log_group.janitor]
}

resource "aws_cloudwatch_event_rule" "janitor" {
  name                = "${local.name}-janitor"
  schedule_expression = "rate(15 minutes)"
}

resource "aws_cloudwatch_event_target" "janitor" {
  rule = aws_cloudwatch_event_rule.janitor.name
  arn  = aws_lambda_function.janitor.arn
}

resource "aws_lambda_permission" "janitor" {
  statement_id  = "AllowEventBridge"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.janitor.function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.janitor.arn
}

resource "aws_sns_topic" "janitor_alarms" {
  name = "${local.name}-janitor-alerts"
  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_sns_topic_subscription" "janitor_email" {
  topic_arn = aws_sns_topic.janitor_alarms.arn
  protocol  = "email"
  endpoint  = var.alarm_email
}

resource "aws_cloudwatch_metric_alarm" "janitor_errors" {
  alarm_name          = "${local.name}-janitor-errors"
  namespace           = "AWS/Lambda"
  metric_name         = "Errors"
  statistic           = "Sum"
  period              = 900
  evaluation_periods  = 1
  threshold           = 1
  comparison_operator = "GreaterThanOrEqualToThreshold"
  treat_missing_data  = "notBreaching"
  dimensions          = { FunctionName = aws_lambda_function.janitor.function_name }
  alarm_actions       = [aws_sns_topic.janitor_alarms.arn]
}

resource "aws_cloudwatch_metric_alarm" "janitor_missing" {
  alarm_name          = "${local.name}-janitor-missing"
  namespace           = "AWS/Lambda"
  metric_name         = "Invocations"
  statistic           = "Sum"
  period              = 3600
  evaluation_periods  = 1
  threshold           = 1
  comparison_operator = "LessThanThreshold"
  treat_missing_data  = "breaching"
  dimensions          = { FunctionName = aws_lambda_function.janitor.function_name }
  alarm_actions       = [aws_sns_topic.janitor_alarms.arn]
}
