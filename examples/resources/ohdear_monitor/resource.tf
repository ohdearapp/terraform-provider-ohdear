# Uptime and broken links, plus certificate health and mixed content for https.
resource "ohdear_monitor" "example" {
  url = "https://example.com"
}

# Only the uptime check is on.
resource "ohdear_monitor" "uptime_only" {
  url = "https://example.org"

  checks {
    uptime = true
  }
}
