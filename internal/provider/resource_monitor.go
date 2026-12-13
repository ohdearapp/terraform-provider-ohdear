package provider

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

var (
	_ resource.ResourceWithConfigure      = &monitorResource{}
	_ resource.ResourceWithImportState    = &monitorResource{}
	_ resource.ResourceWithModifyPlan     = &monitorResource{}
	_ resource.ResourceWithValidateConfig = &monitorResource{}
	_ resource.ResourceWithMoveState      = &monitorResource{}
)

type monitorResource struct {
	data *providerData
}

type monitorModel struct {
	ID     types.String  `tfsdk:"id"`
	URL    types.String  `tfsdk:"url"`
	TeamID types.Int64   `tfsdk:"team_id"`
	Checks []checksModel `tfsdk:"checks"`
}

type checksModel struct {
	Uptime            types.Bool `tfsdk:"uptime"`
	BrokenLinks       types.Bool `tfsdk:"broken_links"`
	CertificateHealth types.Bool `tfsdk:"certificate_health"`
	MixedContent      types.Bool `tfsdk:"mixed_content"`
	DNS               types.Bool `tfsdk:"dns"`
}

// enabled maps each check type the block manages to whether it should be on.
func (c checksModel) enabled() map[string]bool {
	return map[string]bool{
		ohdear.UptimeCheck:            c.Uptime.ValueBool(),
		ohdear.BrokenLinksCheck:       c.BrokenLinks.ValueBool(),
		ohdear.CertificateHealthCheck: c.CertificateHealth.ValueBool(),
		ohdear.MixedContentCheck:      c.MixedContent.ValueBool(),
		ohdear.DNSCheck:               c.DNS.ValueBool(),
	}
}

func checksFromMonitor(monitor *ohdear.Monitor) checksModel {
	enabled := map[string]bool{}
	for _, check := range monitor.Checks {
		enabled[check.Type] = check.Enabled
	}

	return checksModel{
		Uptime:            types.BoolValue(enabled[ohdear.UptimeCheck]),
		BrokenLinks:       types.BoolValue(enabled[ohdear.BrokenLinksCheck]),
		CertificateHealth: types.BoolValue(enabled[ohdear.CertificateHealthCheck]),
		MixedContent:      types.BoolValue(enabled[ohdear.MixedContentCheck]),
		DNS:               types.BoolValue(enabled[ohdear.DNSCheck]),
	}
}

func newMonitorResource() resource.Resource {
	return &monitorResource{}
}

func (r *monitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	check := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: description + " Defaults to `false`.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "`ohdear_monitor` manages an HTTP monitor in Oh Dear.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The ID of the monitor in Oh Dear.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "URL of the monitor to be checked. Changing it keeps the monitor and its history.",
				Required:            true,
				Validators:          []validator.String{urlValidator},
			},
			"team_id": schema.Int64Attribute{
				MarkdownDescription: "ID of the team for this monitor. If not set, uses the `team_id` of the provider. " +
					"Changing it replaces the monitor.",
				Optional: true,
				Computed: true,
				// Version 3 read 0 as "use the provider's team_id". Version 4
				// would plan to replace such a monitor, so 0 is refused.
				Validators: []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"checks": schema.ListNestedBlock{
				MarkdownDescription: "The checks Terraform manages. A check this block can set but does not is turned off. " +
					"Without this block, Terraform leaves every check alone, and a new monitor gets Oh Dear's default " +
					"checks. Checks this block cannot set, such as lighthouse, domain and cron, are always left as " +
					"they are in Oh Dear. Use at most one `checks` block.",
				Validators: []validator.List{listvalidator.SizeAtMost(1)},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						ohdear.UptimeCheck:            check("Enable the uptime check."),
						ohdear.BrokenLinksCheck:       check("Enable the broken links check."),
						ohdear.CertificateHealthCheck: check("Enable the certificate health check. Needs an https url."),
						ohdear.MixedContentCheck:      check("Enable the mixed content check. Needs an https url."),
						ohdear.DNSCheck:               check("Enable the DNS check."),
					},
				},
			},
		},
	}
}

func (r *monitorResource) Configure(
	_ context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	if req.ProviderData == nil {
		return
	}

	data, ok := req.ProviderData.(*providerData)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf(
			"Expected *providerData, got %T. Please report this to the provider developers.", req.ProviderData))

		return
	}

	r.data = data
}

// ValidateConfig refuses checks that only work on https for an http URL. The
// API would silently leave them off, so every plan would show a change.
func (r *monitorResource) ValidateConfig(
	ctx context.Context,
	req resource.ValidateConfigRequest,
	resp *resource.ValidateConfigResponse,
) {
	var url types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("url"), &url)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if url.IsUnknown() || strings.HasPrefix(url.ValueString(), "https://") {
		return
	}

	// A checks block that is missing, or unknown until apply, reads as null here.
	for _, name := range []string{ohdear.CertificateHealthCheck, ohdear.MixedContentCheck} {
		checkPath := path.Root("checks").AtListIndex(0).AtName(name)

		var enabled types.Bool
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, checkPath, &enabled)...)
		if enabled.ValueBool() {
			resp.Diagnostics.AddAttributeError(checkPath, "Check needs an https url",
				fmt.Sprintf("Oh Dear can only run the %s check on an https url.", name))
		}
	}
}

// ModifyPlan fills in the provider's team_id for a new monitor that sets none.
func (r *monitorResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var configTeamID types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("team_id"), &configTeamID)...)
	if !configTeamID.IsNull() {
		return
	}

	var planTeamID types.Int64
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("team_id"), &planTeamID)...)
	if !planTeamID.IsUnknown() {
		return
	}

	if r.data == nil {
		return
	}

	if r.data.teamID == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("team_id"), "Missing team_id",
			"Set team_id on the monitor, or on the provider, or in the OHDEAR_TEAM_ID environment variable.")

		return
	}

	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("team_id"), r.data.teamID)...)
}

func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Without a checks block the API picks its own default checks.
	var checks []string
	if len(plan.Checks) > 0 {
		checks = []string{}
		wanted := plan.Checks[0].enabled()
		for _, check := range slices.Sorted(maps.Keys(wanted)) {
			if wanted[check] {
				checks = append(checks, check)
			}
		}
	}

	monitor, err := r.data.client.AddMonitor(ctx, plan.URL.ValueString(), int(plan.TeamID.ValueInt64()), checks)
	if err != nil {
		resp.Diagnostics.AddError("Could not add the monitor to Oh Dear", err.Error())
		return
	}

	plan.ID = types.StringValue(strconv.Itoa(monitor.ID))
	setFromMonitor(&plan, monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, diags := monitorID(state.ID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	monitor, err := r.data.client.GetMonitor(ctx, id)
	if ohdear.IsNotFound(err) {
		r.forgetIfDeleted(ctx, resp, id, state.TeamID.ValueInt64())
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not read monitor %d from Oh Dear", id), err.Error())
		return
	}

	if monitor.MarkedForDeletionAt != "" {
		tflog.Warn(ctx, "The monitor is being deleted in Oh Dear, removing it from the state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)

		return
	}

	setFromMonitor(&state, monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// forgetIfDeleted removes a monitor the API answered 404 for from the state.
// The API gives the same 404 for a monitor in a team the token cannot access,
// so it does not reveal which monitors exist. Forgetting that one would leave
// it running without Terraform, so it is an error instead.
func (r *monitorResource) forgetIfDeleted(
	ctx context.Context,
	resp *resource.ReadResponse,
	id int,
	teamID int64,
) {
	// Right after an import, the state only holds the ID.
	if teamID == 0 {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not find monitor %d in Oh Dear", id),
			"Oh Dear answered 404. Check the monitor ID, and that api_token belongs to the monitor's team.")

		return
	}

	me, err := r.data.client.GetMe(ctx)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not check access to monitor %d in Oh Dear", id), err.Error())
		return
	}

	if !me.CanAccessMonitor(int(teamID), id) {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not read monitor %d from Oh Dear", id), fmt.Sprintf(
			"Oh Dear answered 404, and the API token cannot access the monitor in team %d. "+
				"Check that api_token belongs to that team.", teamID))

		return
	}

	tflog.Warn(ctx, "The monitor was not found in Oh Dear, removing it from the state", map[string]any{"id": id})
	resp.State.RemoveResource(ctx)
}

func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state monitorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, diags := monitorID(state.ID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.data.client
	if !plan.URL.Equal(state.URL) {
		if err := client.UpdateMonitorURL(ctx, id, plan.URL.ValueString()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Could not change the url of monitor %d in Oh Dear", id), err.Error())
			return
		}
	}

	monitor, err := client.GetMonitor(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not read monitor %d from Oh Dear", id), err.Error())
		return
	}

	if len(plan.Checks) > 0 {
		resp.Diagnostics.Append(syncChecks(ctx, client, monitor, plan.Checks[0].enabled())...)
		if resp.Diagnostics.HasError() {
			return
		}

		if monitor, err = client.GetMonitor(ctx, id); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Could not read monitor %d from Oh Dear", id), err.Error())
			return
		}
	}

	setFromMonitor(&plan, monitor)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// syncChecks switches each check the block manages on or off. Other check
// types, such as lighthouse, domain or cron, are left as they are. So is the
// performance check: it follows the uptime check, and the API refuses to
// enable or disable it directly.
func syncChecks(
	ctx context.Context,
	client *ohdear.Client,
	monitor *ohdear.Monitor,
	wanted map[string]bool,
) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, check := range monitor.Checks {
		want, managed := wanted[check.Type]
		if !managed {
			continue
		}

		if check.Enabled == want {
			continue
		}

		toggle := client.DisableCheck
		if want {
			toggle = client.EnableCheck
		}
		if err := toggle(ctx, check.ID); err != nil {
			summary := fmt.Sprintf("Could not update the %s check of monitor %d in Oh Dear", check.Type, monitor.ID)
			diags.AddError(summary, err.Error())
			return diags
		}
	}

	return diags
}

func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, diags := monitorID(state.ID)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.data.client.RemoveMonitor(ctx, id); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Could not remove monitor %d from Oh Dear", id), err.Error())
	}
}

func (r *monitorResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// MoveState lets a moved block turn a v3 ohdear_site into an ohdear_monitor.
// The two stored the same attributes, except for the performance and
// certificate_transparency checks. IgnoreUndefinedAttributes drops those two.
func (r *monitorResource) MoveState(_ context.Context) []resource.StateMover {
	return []resource.StateMover{{
		StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
			if req.SourceTypeName != "ohdear_site" {
				return
			}

			raw, err := req.SourceRawState.UnmarshalWithOpts(resp.TargetState.Schema.Type().TerraformType(ctx),
				tfprotov6.UnmarshalOpts{ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}})
			if err != nil {
				resp.Diagnostics.AddError("Could not read the ohdear_site state", err.Error())
				return
			}

			resp.TargetState.Raw = raw
		},
	}}
}

// setFromMonitor copies what the API returned into the model. It only fills
// the checks block when Terraform manages checks.
func setFromMonitor(model *monitorModel, monitor *ohdear.Monitor) {
	model.URL = types.StringValue(monitor.URL)
	model.TeamID = types.Int64Value(int64(monitor.TeamID))

	if len(model.Checks) == 0 {
		model.Checks = []checksModel{}
		return
	}

	model.Checks = []checksModel{checksFromMonitor(monitor)}
}

func monitorID(id types.String) (int, diag.Diagnostics) {
	var diags diag.Diagnostics

	parsed, err := strconv.Atoi(id.ValueString())
	if err != nil {
		diags.AddError("Invalid monitor ID", fmt.Sprintf("Oh Dear monitor IDs are numbers, got %q.", id.ValueString()))
	}

	return parsed, diags
}
