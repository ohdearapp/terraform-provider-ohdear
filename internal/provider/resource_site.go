package provider

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// resourceOhdearSite is the deprecated name of ohdear_monitor. It makes the same
// API calls and stores the same state. Only its documentation says "site".
func resourceOhdearSite() *schema.Resource {
	r := resourceOhdearMonitor()
	r.Description = "`ohdear_site` manages a site in Oh Dear."
	r.DeprecationMessage = "`ohdear_site` is deprecated and will be removed in a future major release. " +
		"Please use `ohdear_monitor` instead, which now supports all site functionality."
	r.Schema["url"].Description = "URL of the site to be checked."
	r.Schema["team_id"].Description = "ID of the team for this site. " +
		"If not set, will use `team_id` configured in provider."
	r.Schema["checks"].Description = "Set the checks enabled for the site. Without this block, a new site gets the " +
		"uptime and broken_links checks, plus certificate_health and mixed_content for an https url. " +
		"Checks this block cannot set, such as lighthouse, domain and cron, are left as they are in Oh Dear."

	return r
}
