terraform {
  required_version = ">= 1.7.0"

  required_providers {
    null = {
      source  = "hashicorp/null"
      version = "~> 3.2"
    }
  }
}

variable "environment" {
  type    = string
  default = "staging"
}

variable "retention_days" {
  type    = number
  default = 30
}

# The ledger's storage bucket. Stands in for the platform module that really
# provisions it; the provider is mocked in tests so nothing reaches a cloud.
resource "null_resource" "ledger_bucket" {
  triggers = {
    environment    = var.environment
    retention_days = var.retention_days
  }

  lifecycle {
    precondition {
      condition     = var.retention_days >= 7
      error_message = "ledger retention is ${var.retention_days} days; the ledger dataset has a one-hour recovery objective, which requires at least 7 days of point-in-time recovery."
    }
  }
}

output "bucket" {
  value = null_resource.ledger_bucket.id
}
