# Terraform leaves the checks alone. A new monitor gets Oh Dear's default checks.
resource "ohdear_monitor" "example" {
  url = "https://example.com"
}

# Terraform turns the uptime check on and the other checks in the block off.
resource "ohdear_monitor" "uptime_only" {
  url = "https://example.org"

  checks {
    uptime = true
  }
}
