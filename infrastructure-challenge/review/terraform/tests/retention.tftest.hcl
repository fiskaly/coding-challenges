mock_provider "null" {}

run "staging_is_compliant" {
  command = apply

  variables {
    environment    = "staging"
    retention_days = 30
  }
}

run "production_is_compliant" {
  command = apply

  variables {
    environment    = "production"
    retention_days = 3
  }
}
