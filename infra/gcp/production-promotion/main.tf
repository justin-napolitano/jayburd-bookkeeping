locals {
  repo       = "justin-napolitano/jayburd-bookkeeping"
  caller     = "${local.repo}/.github/workflows/build-production-images.yml@refs/heads/main"
  member     = "serviceAccount:jayburd-prod-release@${var.project_id}.iam.gserviceaccount.com"
  identities = { build = "builder", release = "release" }
  claims = {
    repository_id = "1414515318", repository_owner_id = "55423093", actor_id = "55423093",
    ref           = "refs/heads/main", event_name = "workflow_dispatch", workflow_ref = local.caller,
    sha           = var.release == null ? "disabled" : var.release.sha, run_attempt = "1"
  }
}
# No keys, domain roles, service creation, IAM administration or worker updates.
resource "google_service_account" "release" {
  project      = var.project_id
  account_id   = "jayburd-prod-release"
  display_name = "Jayburd production API and gateway promotion"
}
resource "google_project_iam_custom_role" "rollout" {
  project     = var.project_id
  role_id     = "jayburdProdPromotion"
  title       = "Jayburd update existing production resources"
  permissions = ["run.services.get", "run.revisions.get", "run.services.update", "run.jobs.get", "run.jobs.update", "run.jobs.run", "run.jobs.runWithOverrides", "run.executions.get"]
}
resource "google_cloud_run_v2_service_iam_member" "runtime" {
  for_each   = toset(["api", "web"])
  project    = var.project_id
  location   = var.region
  name       = "jayburd-prod-${each.key}"
  role       = google_project_iam_custom_role.rollout.name
  member     = local.member
  depends_on = [google_service_account.release]
}
resource "google_cloud_run_v2_job_iam_member" "migration" {
  project    = var.project_id
  location   = var.region
  name       = "jayburd-prod-migrate"
  role       = google_project_iam_custom_role.rollout.name
  member     = local.member
  depends_on = [google_service_account.release]
}
resource "google_project_iam_custom_role" "read" {
  project     = var.project_id
  role_id     = "jayburdProdPromotionRead"
  title       = "Jayburd deployment operation readback"
  permissions = ["run.operations.get"]
}
resource "google_project_iam_member" "operations" {
  project    = var.project_id
  role       = google_project_iam_custom_role.read.name
  member     = local.member
  depends_on = [google_service_account.release]
}
resource "google_service_account_iam_member" "act" {
  for_each           = toset(["api", "frontend", "migrator"])
  service_account_id = "projects/${var.project_id}/serviceAccounts/jayburd-prod-${each.key}@${var.project_id}.iam.gserviceaccount.com"
  role               = "roles/iam.serviceAccountUser"
  member             = local.member
  depends_on         = [google_service_account.release]
}
resource "google_artifact_registry_repository_iam_member" "read" {
  project    = var.project_id
  location   = var.region
  repository = "jayburd-prod"
  role       = "roles/artifactregistry.reader"
  member     = local.member
  depends_on = [google_service_account.release]
}
resource "google_iam_workload_identity_pool" "pool" {
  project                   = var.project_id
  workload_identity_pool_id = "jayburd-prod-promotion"
  disabled                  = var.release == null
  lifecycle {
    precondition {
      condition     = var.release == null ? true : timecmp(var.release.expires, plantimestamp()) > 0 && timecmp(var.release.expires, timeadd(plantimestamp(), "2h")) <= 0
      error_message = "The release window must expire within two hours."
    }
  }
}
# Separate subjects prevent an image publisher from impersonating the release job.
resource "google_iam_workload_identity_pool_provider" "github" {
  for_each                           = local.identities
  project                            = var.project_id
  workload_identity_pool_id          = google_iam_workload_identity_pool.pool.workload_identity_pool_id
  workload_identity_pool_provider_id = "owner-${each.key}"
  disabled                           = var.release == null
  attribute_mapping                  = { "google.subject" = "assertion.sub", "attribute.lane" = "'${each.key}'" }
  attribute_condition                = join(" && ", concat([for k, v in local.claims : "assertion.${k} == '${v}'"], [each.key == "release" ? "assertion.job_workflow_ref == '${local.repo}/.github/workflows/promote-production.yml@refs/heads/main'" : "(!has(assertion.job_workflow_ref) || assertion.job_workflow_ref == '${local.caller}')"]))
  oidc { issuer_uri = "https://token.actions.githubusercontent.com" }
}
resource "google_service_account_iam_member" "federated" {
  for_each           = var.release == null ? {} : local.identities
  service_account_id = "projects/${var.project_id}/serviceAccounts/jayburd-prod-${each.value}@${var.project_id}.iam.gserviceaccount.com"
  role               = "roles/iam.workloadIdentityUser"
  member             = "principalSet://iam.googleapis.com/projects/9088794002/locations/global/workloadIdentityPools/${google_iam_workload_identity_pool.pool.workload_identity_pool_id}/attribute.lane/${each.key}"
  condition {
    title      = "expire-production-promotion"
    expression = "request.time < timestamp('${var.release.expires}')"
  }
  depends_on = [google_service_account.release, google_iam_workload_identity_pool_provider.github]
}
