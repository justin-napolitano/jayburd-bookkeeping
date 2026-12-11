variable "project_id" {
  type    = string
  default = "jayburd-bookkeeping-dev"
  validation {
    condition     = var.project_id == "jayburd-bookkeeping-dev"
    error_message = "Only the existing shared Production project is eligible."
  }
}
variable "region" {
  type    = string
  default = "us-central1"
  validation {
    condition     = var.region == "us-central1"
    error_message = "Only the existing region is eligible."
  }
}
variable "release" {
  description = "Null disables both providers. Authorize a single exact source until its reviewed UTC deadline."
  type        = object({ sha = string, expires = string })
  default     = null
  validation {
    condition     = var.release == null ? true : can(regex("^[a-f0-9]{40}$", var.release.sha)) && can(regex("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$", var.release.expires)) && can(timecmp(var.release.expires, var.release.expires))
    error_message = "Expected exact main commit and canonical UTC expiry."
  }
}
