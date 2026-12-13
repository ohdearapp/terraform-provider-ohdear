package provider

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

func TestAccOhdearMonitor(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name
	updatedURL := url + "/new"
	var id string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "checks.#", "0"),
					testAccEnsureChecks(resourceName, map[string]bool{
						"uptime": true, "broken_links": true, "certificate_health": true, "mixed_content": true,
						"lighthouse": true, "dns": true, "domain": true, "dns_blocklist": true,
						"cron": false, "sitemap": false,
					}),
					testAccCaptureID(resourceName, &id),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccOhdearMonitorConfigBasic(name, updatedURL),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "url", updatedURL),
					resource.TestCheckResourceAttrPtr(resourceName, "id", &id),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_ManagedChecks(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true, "broken_links": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.certificate_health", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.mixed_content", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.dns", "false"),
					testAccEnsureChecks(resourceName, map[string]bool{
						"uptime": true, "performance": true, "broken_links": true,
						"certificate_health": false, "mixed_content": false, "dns": false,
					}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"checks"},
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "false"),
					testAccEnsureChecks(resourceName, map[string]bool{"uptime": true, "broken_links": false}),
				),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": false}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "false"),
					testAccEnsureChecks(resourceName, map[string]bool{"uptime": false, "performance": false}),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_KeepsUnmanagedChecks(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true, "broken_links": true}),
				Check:  testAccSetChecksOutsideTerraform(resourceName, map[string]bool{"lighthouse": true, "domain": true, "cron": true}),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true}),
				Check: testAccEnsureChecks(resourceName, map[string]bool{
					"broken_links": false, "uptime": true, "lighthouse": true, "domain": true, "cron": true,
				}),
			},
		},
	})
}

func TestAccOhdearMonitor_RemovingTheChecksBlockLeavesChecksAlone(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true}),
			},
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check:  testAccSetChecksOutsideTerraform(resourceName, map[string]bool{"broken_links": true}),
			},
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "checks.#", "0"),
					testAccEnsureChecks(resourceName, map[string]bool{"uptime": true, "broken_links": true, "dns": false}),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_URLChangeToHTTPSKeepsManagedChecks(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "ohdear_monitor." + name
	var id string

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, "http://example.com/"+name, map[string]bool{"uptime": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCaptureID(resourceName, &id),
					testAccSetReportRecipients(resourceName, []string{"ops@example.com"}),
				),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, "https://example.com/"+name, map[string]bool{"uptime": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr(resourceName, "id", &id),
					resource.TestCheckResourceAttr(resourceName, "checks.0.certificate_health", "false"),
					testAccEnsureChecks(resourceName, map[string]bool{"uptime": true, "certificate_health": false, "mixed_content": false}),
					testAccEnsureReportRecipients(resourceName, []string{"ops@example.com"}),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_HTTPSChecksNeedAnHTTPSURL(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccOhdearMonitorConfigChecks(name, "http://example.com/"+name, map[string]bool{"certificate_health": true}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Check needs an https url`),
			},
		},
	})
}

func TestAccOhdearMonitor_DynamicChecksBlock(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "terraform_data" "checks" {
  input = [{ uptime = true }]
}

resource "ohdear_monitor" "%s" {
  url = "http://example.com/%s"

  dynamic "checks" {
    for_each = terraform_data.checks.output
    content {
      uptime = checks.value.uptime
    }
  }
}
`, name, name),
				Check: testAccEnsureChecks(resourceName, map[string]bool{"uptime": true, "broken_links": false}),
			},
		},
	})
}

func TestAccOhdearMonitor_URLMustBeAnHTTPURLWithAHost(t *testing.T) {
	for _, url := range []string{"https://", `https://example.com/x\n`, "example.com"} {
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					Config:      testAccOhdearMonitorConfigBasic("x", url),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`must be an http:// or https:// URL with a host`),
				},
			},
		})
	}
}

func TestAccOhdearMonitor_ImportOfAnUnknownID(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:        testAccOhdearMonitorConfigBasic("x", "https://example.com/import"),
				ResourceName:  "ohdear_monitor.x",
				ImportState:   true,
				ImportStateId: "999999",
				ExpectError:   regexp.MustCompile(`Check the monitor ID`),
			},
		},
	})
}

func TestAccOhdearMonitor_DeletedOutsideTerraform(t *testing.T) {
	for _, purged := range []bool{false, true} {
		t.Run(fmt.Sprintf("purged=%t", purged), func(t *testing.T) {
			name := acctest.RandomWithPrefix("tf-acc-test")
			url := "https://example.com/" + name
			resourceName := "ohdear_monitor." + name

			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				CheckDestroy:             testAccCheckMonitorDestroy,
				Steps: []resource.TestStep{
					{
						Config:             testAccOhdearMonitorConfigBasic(name, url),
						Check:              testAccDeleteMonitorOutsideTerraform(resourceName, purged),
						ExpectNonEmptyPlan: true,
					},
					{
						Config: testAccOhdearMonitorConfigBasic(name, url),
						Check:  testAccEnsureChecks(resourceName, map[string]bool{"uptime": true}),
					},
				},
			})
		})
	}
}

func TestAccOhdearMonitor_KnownOnlyAtApply(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "terraform_data" "monitor" {
  input = { url = "%s", team_id = %s }
}

resource "ohdear_monitor" "%s" {
  url     = terraform_data.monitor.output.url
  team_id = terraform_data.monitor.output.team_id

  checks {
    uptime        = true
    mixed_content = true
  }
}
`, url, teamID, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					testAccEnsureChecks(resourceName, map[string]bool{"uptime": true, "mixed_content": true}),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_TeamIDZeroIsRefused(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccOhdearMonitorConfigTeamID("x", "https://example.com/team-zero", "0"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`value must be at least 1`),
			},
		},
	})
}

func TestAccOhdearMonitor_TeamID(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check:  resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
			},
			{
				Config:             testAccOhdearMonitorConfigTeamID(name, url, "1"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// Checks

func testAccCheckMonitorDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "ohdear_monitor" {
			continue
		}

		id, _ := strconv.Atoi(rs.Primary.ID)
		monitor, err := testClient.GetMonitor(context.Background(), id)
		if ohdear.IsNotFound(err) {
			continue
		}
		if err != nil {
			return err
		}

		if monitor.MarkedForDeletionAt == "" {
			return fmt.Errorf("monitor still exists in Oh Dear: %s", rs.Primary.ID)
		}
	}

	return nil
}

func testAccCaptureID(name string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		*id = s.RootModule().Resources[name].Primary.ID
		return nil
	}
}

func testAccMonitor(s *terraform.State, name string) (*ohdear.Monitor, error) {
	rs, ok := s.RootModule().Resources[name]
	if !ok {
		return nil, fmt.Errorf("resource not found: %s", name)
	}

	id, _ := strconv.Atoi(rs.Primary.ID)

	return testClient.GetMonitor(context.Background(), id)
}

// testAccEnsureChecks compares the checks of the monitor in Oh Dear with the
// wanted state. A check the monitor does not have counts as disabled.
func testAccEnsureChecks(name string, wanted map[string]bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		monitor, err := testAccMonitor(s, name)
		if err != nil {
			return err
		}

		enabled := map[string]bool{}
		for _, check := range monitor.Checks {
			enabled[check.Type] = check.Enabled
		}

		for _, check := range slices.Sorted(maps.Keys(wanted)) {
			if enabled[check] != wanted[check] {
				return fmt.Errorf("check %s on %s: enabled is %t, want %t", check, name, enabled[check], wanted[check])
			}
		}

		return nil
	}
}

// testAccSetChecksOutsideTerraform switches checks through the API, the way a
// user does in the Oh Dear UI.
func testAccSetChecksOutsideTerraform(name string, wanted map[string]bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		monitor, err := testAccMonitor(s, name)
		if err != nil {
			return err
		}

		for _, check := range monitor.Checks {
			enable, ok := wanted[check.Type]
			if !ok {
				continue
			}

			toggle := testClient.DisableCheck
			if enable {
				toggle = testClient.EnableCheck
			}
			if err := toggle(context.Background(), check.ID); err != nil {
				return err
			}
		}

		return nil
	}
}

// testAccDeleteMonitorOutsideTerraform deletes a monitor through the API. The
// API first marks it for deletion; purged also runs the queued job that
// removes it, after which the API answers 404.
func testAccDeleteMonitorOutsideTerraform(name string, purged bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id, _ := strconv.Atoi(s.RootModule().Resources[name].Primary.ID)
		if err := testClient.RemoveMonitor(context.Background(), id); err != nil {
			return err
		}

		if purged {
			fakeAPI.Purge(id)
		}

		return nil
	}
}

func testAccSetReportRecipients(name string, emails []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id, _ := strconv.Atoi(s.RootModule().Resources[name].Primary.ID)
		fakeAPI.SetReportRecipients(id, emails)

		return nil
	}
}

func testAccEnsureReportRecipients(name string, want []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id, _ := strconv.Atoi(s.RootModule().Resources[name].Primary.ID)
		if got := fakeAPI.ReportRecipients(id); !slices.Equal(got, want) {
			return fmt.Errorf("report recipients of %s are %v, want %v", name, got, want)
		}

		return nil
	}
}

// Configs

func testAccOhdearMonitorConfigBasic(name, url string) string {
	return fmt.Sprintf(`
resource "ohdear_monitor" "%s" {
  url = "%s"
}
`, name, url)
}

func testAccOhdearMonitorConfigTeamID(name, url, team string) string {
	return fmt.Sprintf(`
resource "ohdear_monitor" "%s" {
  team_id = %s
  url     = "%s"
}
`, name, team, url)
}

func testAccOhdearMonitorConfigChecks(name, url string, checks map[string]bool) string {
	block := make([]string, 0, len(checks))
	for _, check := range slices.Sorted(maps.Keys(checks)) {
		block = append(block, fmt.Sprintf("%s = %t", check, checks[check]))
	}

	return fmt.Sprintf(`
resource "ohdear_monitor" "%s" {
  url = "%s"

  checks {
    %s
  }
}
`, name, url, strings.Join(block, "\n    "))
}
