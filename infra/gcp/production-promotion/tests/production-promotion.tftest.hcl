mock_provider "google" {}
run "closed" {
  command = plan
  assert {
    condition     = google_iam_workload_identity_pool.pool.disabled && length(google_service_account_iam_member.federated) == 0 && toset(keys(google_cloud_run_v2_service_iam_member.runtime)) == toset(["api", "web"]) && google_cloud_run_v2_job_iam_member.migration.name == "jayburd-prod-migrate"
    error_message = "No ambient federation or extra rollout resources."
  }
}
run "bounded" {
  command = plan
  variables {
    release = { sha = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", expires = timeadd(timestamp(), "1h") }
  }
  assert {
    condition     = length(google_service_account_iam_member.federated) == 2 && strcontains(google_iam_workload_identity_pool_provider.github["release"].attribute_condition, "promote-production.yml@refs/heads/main") && google_iam_workload_identity_pool_provider.github["build"].attribute_mapping["attribute.lane"] != "'release'"
    error_message = "Separate build and deploy trust required."
  }
}
