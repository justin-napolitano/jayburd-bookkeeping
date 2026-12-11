output "release_deadline" {
  value = var.release == null ? "disabled" : var.release.expires
}
