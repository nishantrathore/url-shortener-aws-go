variable "aws_region" {
  type    = string
  default = "ap-south-1"
}

variable "project_name" {
  type    = string
  default = "url-shortener"
}

variable "environment" {
  type = string
}

variable "public_base_url" {
  type = string
}

variable "default_ttl_days" {
  type    = number
  default = 30
}

variable "waf_rate_limit" {
  type    = number
  default = 1000
}
