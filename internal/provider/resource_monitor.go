package provider

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

func resourceOhdearMonitor() *schema.Resource {
	return &schema.Resource{
		Description:   "`ohdear_monitor` manages a monitor in Oh Dear.",
		CreateContext: resourceOhdearMonitorCreate,
		ReadContext:   resourceOhdearMonitorRead,
		DeleteContext: resourceOhdearMonitorDelete,
		UpdateContext: resourceOhdearMonitorUpdate,
		Schema: map[string]*schema.Schema{
			"url": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				Description:  "URL of the monitor to be checked.",
				ValidateFunc: validation.IsURLWithHTTPorHTTPS,
			},
			"team_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				ForceNew:    true,
				Description: "ID of the team for this monitor. If not set, will use `team_id` configured in provider.",
			},
			"checks": {
				Type: schema.TypeList,
				Description: "Set the checks enabled for the monitor. Without this block, a new monitor gets the " +
					"uptime and broken_links checks, plus certificate_health and mixed_content for an https url. " +
					"Checks this block cannot set, such as lighthouse, domain and cron, are left as they are in Oh Dear.",
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						ohdear.UptimeCheck: {
							Type:        schema.TypeBool,
							Description: "Enable uptime checks.",
							Optional:    true,
						},
						ohdear.BrokenLinksCheck: {
							Type:        schema.TypeBool,
							Description: "Enable broken link checks.",
							Optional:    true,
						},
						ohdear.CertificateHealthCheck: {
							Type:        schema.TypeBool,
							Description: "Enable certificate health checks. Requires the url to use https.",
							Optional:    true,
						},
						ohdear.CertificateTransparencyCheck: {
							Type:        schema.TypeBool,
							Description: "Enable certificate transparency checks. Requires the url to use https.",
							Optional:    true,
							Deprecated: "This check was removed by OhDear and will be removed " +
								"in a future major release.",
							DiffSuppressFunc: func(_, _, _ string, _ *schema.ResourceData) bool {
								return true
							},
						},
						ohdear.MixedContentCheck: {
							Type:        schema.TypeBool,
							Description: "Enable mixed content checks.",
							Optional:    true,
						},
						ohdear.PerformanceCheck: {
							Type:        schema.TypeBool,
							Description: "Enable performance checks.",
							Optional:    true,
							Deprecated: "This check was merged with the 'uptime' check by OhDear and will be removed " +
								"in a future major release.",
							DiffSuppressFunc: func(_, _, _ string, _ *schema.ResourceData) bool {
								return true
							},
						},
						ohdear.DNSCheck: {
							Type:        schema.TypeBool,
							Description: "Enable DNS checks.",
							Default:     false,
							Optional:    true,
						},
					},
				},
			},
		},
		CustomizeDiff: resourceOhdearMonitorDiff,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

func getMonitorID(d *schema.ResourceData) (int, error) {
	id, err := strconv.Atoi(d.Id())
	if err != nil {
		return id, fmt.Errorf("corrupted resource ID in terraform state, OhDear only supports integer IDs. Err: %w", err)
	}
	return id, nil
}

func resourceOhdearMonitorDiff(_ context.Context, d *schema.ResourceDiff, meta any) error {
	// Use the provider's team_id when none is set. A team_id that is only known
	// at apply time is set, so it must not get the default.
	if d.Get("team_id") == 0 && d.GetRawConfig().GetAttr("team_id").IsKnown() {
		if err := d.SetNew("team_id", meta.(*Config).teamID); err != nil {
			return fmt.Errorf("could not set team_id: %w", err)
		}
	}

	checks := d.Get("checks").([]any)
	if len(checks) == 0 {
		// The default checks depend on the URL scheme. A URL that is only known
		// at apply time leaves them unknown until then.
		if !d.NewValueKnown("url") {
			if err := d.SetNewComputed("checks"); err != nil {
				return fmt.Errorf("could not set checks: %w", err)
			}

			return nil
		}

		isHTTPS := strings.HasPrefix(d.Get("url").(string), "https")
		checks = append(checks, map[string]bool{
			ohdear.UptimeCheck:            true,
			ohdear.BrokenLinksCheck:       true,
			ohdear.CertificateHealthCheck: isHTTPS,
			ohdear.MixedContentCheck:      isHTTPS,
			ohdear.DNSCheck:               false, // TODO: turn to true on next major release (breaking change)
		})

		if err := d.SetNew("checks", checks); err != nil {
			return fmt.Errorf("could not set checks: %w", err)
		}
	}

	return nil
}

func resourceOhdearMonitorCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	log.Println("[DEBUG] Calling Create lifecycle function for monitor")

	client := meta.(*Config).client
	monitor, err := client.AddMonitor(d.Get("url").(string), d.Get("team_id").(int), checksWanted(d))
	if err != nil {
		return diagErrorf(err, "Could not add monitor to Oh Dear")
	}

	d.SetId(strconv.Itoa(monitor.ID))

	return resourceOhdearMonitorRead(ctx, d, meta)
}

func resourceOhdearMonitorRead(_ context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	log.Printf("[DEBUG] Calling Read lifecycle function for monitor %s\n", d.Id())

	id, err := getMonitorID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	client := meta.(*Config).client
	monitor, err := client.GetMonitor(id)
	if ohdear.IsNotFound(err) {
		return forgetMonitorIfDeleted(d, client, id)
	}
	if err != nil {
		return diagErrorf(err, "Could not find monitor %d in Oh Dear", id)
	}

	if monitor.MarkedForDeletionAt != "" {
		log.Printf("[WARN] Monitor %d is being deleted in Oh Dear, removing it from the state\n", id)
		d.SetId("")

		return nil
	}

	checks := checkStateMapFromMonitor(monitor)
	if err := d.Set("checks", []any{checks}); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("url", monitor.URL); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("team_id", monitor.TeamID); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// forgetMonitorIfDeleted removes a monitor the API answered 404 for from the
// state. The API gives the same 404 for a monitor in a team the token cannot
// access. Forgetting that one would leave it running without Terraform, so it
// is an error instead.
func forgetMonitorIfDeleted(d *schema.ResourceData, client *ohdear.Client, id int) diag.Diagnostics {
	me, err := client.GetMe()
	if err != nil {
		return diagErrorf(err, "Could not check access to monitor %d in Oh Dear", id)
	}

	teamID := d.Get("team_id").(int)
	if !me.CanAccessMonitor(teamID, id) {
		return diag.Errorf("Oh Dear answered 404 for monitor %d, and the API token cannot access it in team %d. "+
			"Check that api_token belongs to that team.", id, teamID)
	}

	log.Printf("[WARN] Monitor %d was not found in Oh Dear, removing it from the state\n", id)
	d.SetId("")

	return nil
}

func resourceOhdearMonitorDelete(_ context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	log.Printf("[DEBUG] Calling Delete lifecycle function for monitor %s\n", d.Id())

	id, err := getMonitorID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	client := meta.(*Config).client
	if err = client.RemoveMonitor(id); err != nil {
		return diagErrorf(err, "Could not remove monitor %d from Oh Dear", id)
	}

	return nil
}

func resourceOhdearMonitorUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	log.Printf("[DEBUG] Calling Update lifecycle function for monitor %s\n", d.Id())

	id, err := getMonitorID(d)
	if err != nil {
		return diag.FromErr(err)
	}

	client := meta.(*Config).client
	monitor, err := client.GetMonitor(id)
	if err != nil {
		return diagErrorf(err, "Could not find monitor in Oh Dear")
	}

	// Sync downstream checks with config
	checksWanted := checksWanted(d)
	for _, check := range monitor.Checks {
		// The checks block cannot express every check type, such as lighthouse,
		// domain or cron. Leave those as the user set them in Oh Dear.
		if !slices.Contains(ohdear.AllChecks, check.Type) {
			continue
		}

		// The performance check follows the uptime check. The API refuses to
		// enable or disable it directly.
		if check.Type == ohdear.PerformanceCheck {
			continue
		}

		wanted := slices.Contains(checksWanted, check.Type)
		if check.Enabled == wanted {
			continue
		}

		toggle := client.DisableCheck
		if wanted {
			toggle = client.EnableCheck
		}
		if err := toggle(check.ID); err != nil {
			return diagErrorf(err, "Could not update the %s check of monitor %d in Oh Dear", check.Type, id)
		}
	}

	return resourceOhdearMonitorRead(ctx, d, meta)
}

func checkStateMapFromMonitor(monitor *ohdear.Monitor) map[string]bool {
	result := make(map[string]bool)
	for _, check := range monitor.Checks {
		if slices.Contains(ohdear.AllChecks, check.Type) {
			result[check.Type] = check.Enabled
		}
	}

	return result
}

func checksWanted(d *schema.ResourceData) []string {
	checks := []string{}
	schema := d.Get("checks").([]any)[0].(map[string]any)
	for check, enabled := range schema {
		if enabled.(bool) {
			checks = append(checks, check)
		}
	}

	return checks
}
