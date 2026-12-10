output "metric_name" { value = try(google_logging_metric.health[0].name, null) }
output "alert_policy" { value = try(google_monitoring_alert_policy.health[0].name, null) }
output "observation_query" { value = local.query }
