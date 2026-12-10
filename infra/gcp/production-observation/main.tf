locals {
  health_selector    = "{\"logging.googleapis.com/user/jayburd_observation_health\",monitored_resource=\"cloud_run_revision\",service_name=\"jayburd-prod-acquisition-publisher\"}"
  unhealthy_selector = "{\"logging.googleapis.com/user/jayburd_observation_health\",monitored_resource=\"cloud_run_revision\",service_name=\"jayburd-prod-acquisition-publisher\",status=~\"expired|blocked|quarantined|backlog|stale\"}"
  # Log counters contain nonnegative DELTA counts; sum samples instead of differentiating them.
  query = var.observation == null ? "" : "(((sum(sum_over_time(${local.health_selector}[10m])) or vector(0)) < 1) or (sum(sum_over_time(${local.unhealthy_selector}[10m])) > 0)) and on() (vector(time()) >= ${var.observation.start_epoch + 600}) and on() (vector(time()) < ${var.observation.end_epoch})"
}
resource "google_logging_metric" "health" {
  count       = var.observation == null ? 0 : 1
  project     = var.project_id
  name        = "jayburd_observation_health"
  description = "Closed operational observation heartbeat/status; no financial rows or identities."
  filter      = "resource.type=\"cloud_run_revision\" AND resource.labels.service_name=\"jayburd-prod-acquisition-publisher\" AND jsonPayload.event=\"jayburd_observation_health\""
  metric_descriptor {
    metric_kind = "DELTA"
    value_type  = "INT64"
    unit        = "1"
    labels {
      key         = "status"
      value_type  = "STRING"
      description = "Closed healthy/paused/expired/blocked/quarantined/backlog/stale/ended state."
    }
  }
  label_extractors = { status = "EXTRACT(jsonPayload.status)" }
}
resource "google_monitoring_alert_policy" "health" {
  count                 = var.observation == null ? 0 : 1
  project               = var.project_id
  display_name          = "Jayburd finite observation532: stalled or unhealthy sync"
  combiner              = "OR"
  enabled               = true
  notification_channels = var.observation.notification_channels
  user_labels           = { application = "jayburd", observation = "532", environment = "production" }
  conditions {
    display_name = "Missing10min heartbeat or unhealthy stream; bounded observation interval"
    condition_prometheus_query_language {
      query                     = local.query
      duration                  = "60s"
      evaluation_interval       = "60s"
      disable_metric_validation = false
    }
  }
  alert_strategy { auto_close = "1800s" }
  documentation {
    mime_type = "text/markdown"
    content   = "Existing one-stream Production observation only. Inspect publisher/sync status through normal CLI, current source approval, quarantine and queue age. No automatic reauthorization, SQL edits, replay of unknown outcomes, relink or financial data in incident notes. Expected observation end is gated in the query. Runbook: https://github.com/justin-napolitano/jayburd-bookkeeping/blob/main/docs/runbooks/observation-run.md"
  }
  depends_on = [google_logging_metric.health]
}
