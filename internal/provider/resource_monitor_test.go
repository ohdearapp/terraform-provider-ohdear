package provider

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

var teamID string

func TestAccOhdearMonitor(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name
	updatedURL := url + "/new"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IDRefreshName:     resourceName,
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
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
				Config: testAccOhdearMonitorConfigBasic(name, updatedURL),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureMonitorExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", updatedURL),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_EnableDisableChecks(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IDRefreshName:     resourceName,
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true, "broken_links": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureMonitorExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.certificate_health", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.mixed_content", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.performance", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.dns", "false"),
					testAccEnsureChecksEnabled(resourceName, []string{"uptime", "broken_links"}),
					testAccEnsureChecksDisabled(resourceName, []string{"mixed_content"}),
				),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.performance", "true"),
					testAccEnsureChecksEnabled(resourceName, []string{"uptime"}),
					testAccEnsureChecksDisabled(resourceName, []string{"broken_links"}),
				),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": false}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "false"),
					testAccEnsureChecksDisabled(resourceName, []string{"uptime", "broken_links"}),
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
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true, "broken_links": true}),
				Check:  testAccEnableChecksOutsideTerraform(resourceName, []string{"lighthouse", "domain", "cron"}),
			},
			{
				Config: testAccOhdearMonitorConfigChecks(name, url, map[string]bool{"uptime": true}),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureChecksDisabled(resourceName, []string{"broken_links"}),
					testAccEnsureChecksEnabled(resourceName, []string{"uptime", "lighthouse", "domain", "cron"}),
				),
			},
		},
	})
}

// A stale state, from -refresh=false or a change made in the UI between plan
// and apply, can say the performance check is on while uptime is off.
func TestMonitorUpdateLeavesThePerformanceCheckToUptime(t *testing.T) {
	testAccPreCheck(t)
	client := testAccProvider.Meta().(*Config).client

	monitor, err := client.AddMonitor("https://example.com/"+acctest.RandString(10), fakeTeamID, []string{"broken_links"})
	if err != nil {
		t.Fatal(err)
	}

	d := resourceOhdearMonitor().Data(&terraform.InstanceState{
		ID: strconv.Itoa(monitor.ID),
		Attributes: map[string]string{
			"url":                   monitor.URL,
			"team_id":               strconv.Itoa(fakeTeamID),
			"checks.#":              "1",
			"checks.0.uptime":       "false",
			"checks.0.performance":  "true",
			"checks.0.broken_links": "true",
		},
	})

	if diags := resourceOhdearMonitorUpdate(t.Context(), d, testAccProvider.Meta()); diags.HasError() {
		t.Fatalf("%s: %s", diags[0].Summary, diags[0].Detail)
	}
}

func TestAccOhdearMonitor_DeletedOutsideTerraform(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config:             testAccOhdearMonitorConfigBasic(name, url),
				Check:              testAccDeleteMonitorOutsideTerraform(resourceName),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check:  testAccEnsureMonitorExists(resourceName),
			},
		},
	})
}

func TestMonitorReadForgetsAMonitorTheAPIDoesNotKnow(t *testing.T) {
	testAccPreCheck(t)

	d := resourceOhdearMonitor().Data(&terraform.InstanceState{
		ID:         "999999",
		Attributes: map[string]string{"team_id": strconv.Itoa(fakeTeamID)},
	})
	if diags := resourceOhdearMonitorRead(t.Context(), d, testAccProvider.Meta()); diags.HasError() {
		t.Fatalf("%s: %s", diags[0].Summary, diags[0].Detail)
	}

	if d.Id() != "" {
		t.Fatalf("id is %q, want it removed from the state", d.Id())
	}
}

func TestMonitorReadKeepsAMonitorInATeamTheTokenCannotAccess(t *testing.T) {
	testAccPreCheck(t)

	d := resourceOhdearMonitor().Data(&terraform.InstanceState{
		ID:         "999999",
		Attributes: map[string]string{"team_id": "1"},
	})
	if diags := resourceOhdearMonitorRead(t.Context(), d, testAccProvider.Meta()); !diags.HasError() {
		t.Fatal("want an error for a monitor in a team the token cannot access")
	}

	if d.Id() != "999999" {
		t.Fatalf("id is %q, want it kept in the state", d.Id())
	}
}

func TestAccOhdearMonitor_KnownOnlyAtApply(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "terraform_data" "monitor" {
  input = { url = "%s", team_id = %s }
}

resource "ohdear_monitor" "%s" {
  url     = terraform_data.monitor.output.url
  team_id = terraform_data.monitor.output.team_id
}
`, url, teamID, name),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "url", url),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "checks.0.mixed_content", "true"),
					testAccEnsureChecksEnabled(resourceName, []string{"uptime", "mixed_content"}),
				),
			},
		},
	})
}

func TestAccOhdearMonitor_TeamID(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "https://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IDRefreshName:     resourceName,
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccEnsureMonitorExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "team_id", teamID),
					resource.TestCheckResourceAttr(resourceName, "url", url),
				),
			},
			{
				Config:             testAccOhdearMonitorConfigTeamID(name, url, "1"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccOhdearMonitor_HTTPDefaults(t *testing.T) {
	name := acctest.RandomWithPrefix("tf-acc-test")
	url := "http://example.com/" + name
	resourceName := "ohdear_monitor." + name

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IDRefreshName:     resourceName,
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckMonitorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccOhdearMonitorConfigBasic(name, url),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "checks.0.uptime", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.broken_links", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.certificate_health", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.mixed_content", "false"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.performance", "true"),
					resource.TestCheckResourceAttr(resourceName, "checks.0.dns", "false"),
				),
			},
		},
	})
}

// Checks

func doesMonitorExist(strID string) (bool, error) {
	client := testAccProvider.Meta().(*Config).client
	id, _ := strconv.Atoi(strID)
	monitor, err := client.GetMonitor(id)
	if ohdear.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return monitor.MarkedForDeletionAt == "", nil
}

func testAccCheckMonitorDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if !strings.HasPrefix(rs.Type, "ohdear_") {
			continue
		}

		exists, err := doesMonitorExist(rs.Primary.ID)
		if err != nil {
			return err
		}

		if exists {
			return fmt.Errorf("monitor still exists in Oh Dear: %s", rs.Primary.ID)
		}
	}
	return nil
}

func testAccEnsureMonitorExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}

		exists, err := doesMonitorExist(rs.Primary.ID)
		if err != nil {
			return err
		}

		if !exists {
			return fmt.Errorf("resource not found: %s", name)
		}

		return nil
	}
}

func testAccEnsureChecksEnabled(name string, checksWanted []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*Config).client

		missingErr := fmt.Errorf("resource not found: %s", name)
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return missingErr
		}
		monitorID, _ := strconv.Atoi(rs.Primary.ID)
		monitor, _ := client.GetMonitor(monitorID)

		for _, check := range checksWanted {
			enabled := isCheckEnabled(monitor, check)
			if !enabled {
				return fmt.Errorf("Check %s not enabled for monitor %s", check, name)
			}
		}

		return nil
	}
}

// TODO: merge with enabled (take map of boolean to check all at once)
func testAccEnsureChecksDisabled(name string, checksWanted []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*Config).client

		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}

		monitorID, _ := strconv.Atoi(rs.Primary.ID)
		monitor, err := client.GetMonitor(monitorID)
		if err != nil {
			return err
		}

		for _, check := range checksWanted {
			if isCheckEnabled(monitor, check) {
				return fmt.Errorf("check %s not enabled for monitor %s", check, name)
			}
		}

		return nil
	}
}

func testAccDeleteMonitorOutsideTerraform(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*Config).client
		monitorID, _ := strconv.Atoi(s.RootModule().Resources[name].Primary.ID)

		return client.RemoveMonitor(monitorID)
	}
}

// testAccEnableChecksOutsideTerraform switches checks on through the API, the
// way a user does in the Oh Dear UI.
func testAccEnableChecksOutsideTerraform(name string, checkTypes []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccProvider.Meta().(*Config).client

		monitorID, _ := strconv.Atoi(s.RootModule().Resources[name].Primary.ID)
		monitor, err := client.GetMonitor(monitorID)
		if err != nil {
			return err
		}

		for _, check := range monitor.Checks {
			if !slices.Contains(checkTypes, check.Type) {
				continue
			}
			if err := client.EnableCheck(check.ID); err != nil {
				return err
			}
		}

		return nil
	}
}

// isCheckEnabled checks the monitor retrieved from OhDear to see whether the
// specified check is present and enabled
func isCheckEnabled(monitor *ohdear.Monitor, checkName string) bool {
	for _, aCheck := range monitor.Checks {
		if aCheck.Type == checkName && aCheck.Enabled == true {
			return true
		}
	}

	return false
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
	for check, enabled := range checks {
		block = append(block, fmt.Sprintf("%s = %t", check, enabled))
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
