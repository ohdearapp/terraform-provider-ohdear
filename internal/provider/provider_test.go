package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

// TestProviderSchema runs without TF_ACC, so plain go test still catches an
// invalid schema.
func TestProviderSchema(t *testing.T) {
	server := providerserver.NewProtocol6(New("test")())()

	resp, err := server.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	require.NoError(t, err)
	require.Empty(t, resp.Diagnostics)
}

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

func TestAccProvider_SettingKnownOnlyAtApply(t *testing.T) {
	for attribute, value := range map[string]string{"api_token": `"fake-token"`, "api_url": `"https://ohdear.app"`, "team_id": "4242"} {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					Config: fmt.Sprintf(`
resource "terraform_data" "setting" {
  input = %s
}

provider "ohdear" {
  %s = terraform_data.setting.output
}
`, value, attribute) + testAccOhdearMonitorConfigBasic("x", "https://example.com/unknown-"+attribute),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`Unknown Oh Dear provider setting`),
				},
			},
		})
	}
}
