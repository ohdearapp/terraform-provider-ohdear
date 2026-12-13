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
	r.Schema["checks"].Description = "Set the checks enabled for the site. " +
		"If block is not present, it will enable all checks."

	return r
}
