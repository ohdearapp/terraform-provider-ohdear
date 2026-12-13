package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccOhdearSite(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_site." + name
	updatedURL := url + "/new"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IDRefreshName:     resourceName,
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearSiteConfigBasic(name, url),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureMonitorExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", url),
					testAccEnsureChecksEnabled(resourceName, []string{
						"uptime", "broken_links", "certificate_health",
						"mixed_content", "performance",
					}),
					testAccEnsureChecksDisabled(resourceName, []string{"dns"}),
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.certificate_health", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.mixed_content", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.performance", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.dns", "false"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccOhdearSiteConfigBasic(name, updatedURL),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureMonitorExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", updatedURL),
				),
			},
		},
	})
}

// Configs

func testAccOhdearSiteConfigBasic(name, url string) string {
	return fmt.Sprintf(`
resource "ohdear_site" "%s" {
  url = "%s"
}
`, name, url)
}
