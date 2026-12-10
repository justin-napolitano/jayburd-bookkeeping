variable "project_id" {
  type = string
  validation {
    condition     = var.project_id == "jayburd-bookkeeping-dev"
    error_message = "Observation532 is restricted to the existing personal Production project."
  }
}
variable "observation" {
  description = "Explicit finite observation interval in UTC epoch seconds; null creates no monitoring resources."
  type = object({
    start_epoch           = number
    end_epoch             = number
    notification_channels = optional(list(string), [])
  })
  default = null
  validation {
    condition = var.observation == null ? true : (
      floor(var.observation.start_epoch) == var.observation.start_epoch && floor(var.observation.end_epoch) == var.observation.end_epoch &&
      var.observation.start_epoch > 0 && var.observation.end_epoch > var.observation.start_epoch && var.observation.end_epoch - var.observation.start_epoch <= 5184000 &&
      try(timecmp(timeadd("1970-01-01T00:00:00Z", "${var.observation.end_epoch}s"), timeadd(plantimestamp(), "1440h")) <= 0, false) &&
      alltrue([for channel in var.observation.notification_channels : can(regex("^projects/${var.project_id}/notificationChannels/[0-9]+$", channel))])
    )
    error_message = "Require an explicit end at most60days ahead (retained expired windows are inert), ordered whole-second interval and same-project channels."
  }
}
