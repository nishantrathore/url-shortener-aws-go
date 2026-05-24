locals {
  name_prefix    = "${var.project_name}-${var.environment}"
  table_name     = "${local.name_prefix}-links"
  log_group_name = "/aws/lambda/${local.name_prefix}-api"
  owner_index    = "owner_sub-index"
  cognito_issuer = "https://cognito-idp.${var.aws_region}.amazonaws.com/${aws_cognito_user_pool.this.id}"
}
