package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProvider_MissingToken(t *testing.T) {
	t.Setenv("OHDEAR_TOKEN", "")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccOhdearMonitorConfigBasic("x", "https://example.com/missing-token"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Missing Oh Dear API token`),
			},
		},
	})
}

func TestAccProvider_InvalidAPIURLFromTheEnvironment(t *testing.T) {
	t.Setenv("OHDEAR_API_URL", "ohdear.app")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccOhdearMonitorConfigBasic("x", "https://example.com/invalid-api-url"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must be an http:// or https:// URL with a host`),
			},
		},
	})
}

func TestAccProvider_MissingTeamID(t *testing.T) {
	t.Setenv("OHDEAR_TEAM_ID", "")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccOhdearMonitorConfigBasic("x", "https://example.com/missing-team"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Missing team_id`),
			},
		},
	})
}
