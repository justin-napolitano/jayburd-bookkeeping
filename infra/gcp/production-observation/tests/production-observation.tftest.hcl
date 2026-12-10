mock_provider "google" {}
variables { project_id = "jayburd-bookkeeping-dev" }
run "inert_default" {
  command = plan
  assert {
    condition     = length(google_logging_metric.health) == 0 && length(google_monitoring_alert_policy.health) == 0
    error_message = "Monitoring requires an explicit finite observation mandate."
  }
}
run "finite_console_observation" {
  command = plan
  variables {
    observation = { start_epoch = 1796919114, end_epoch = 1802103114 }
  }
  assert {
    condition     = length(google_logging_metric.health) == 1 && length(google_monitoring_alert_policy.health) == 1 && length(google_monitoring_alert_policy.health[0].notification_channels) == 0
    error_message = "Console monitoring creates only a scoped counter/policy, no implicit external messaging."
  }
  assert {
    condition     = strcontains(local.query, "vector(time()) < 1802103114") && strcontains(local.query, "vector(time()) >= 1796919714") && strcontains(local.query, "or vector(0)") && strcontains(local.query, "sum_over_time(") && !strcontains(local.query, "increase(") && strcontains(local.query, "[10m]") && strcontains(local.query, "quarantined|backlog|stale")
    error_message = "No-data/unhealthy monitoring must total DELTA samples and be gated at both campaign boundaries."
  }
  assert {
    condition     = google_monitoring_alert_policy.health[0].conditions[0].condition_prometheus_query_language[0].disable_metric_validation == false
    error_message = "Never bypass metric/query validation."
  }
}
run "reject_unbounded_interval" {
  command = plan
  variables { observation = { start_epoch = 1796919114, end_epoch = 1802189514 } }
  expect_failures = [var.observation]
}
run "reject_foreign_channel" {
  command = plan
  variables { observation = { start_epoch = 1796919114, end_epoch = 1802103114, notification_channels = ["projects/other/notificationChannels/1"] } }
  expect_failures = [var.observation]
}
