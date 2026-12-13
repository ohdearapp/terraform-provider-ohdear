package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/ohdearapp/terraform-provider-ohdear/pkg/ohdear"
)

const urlMessage = "must be an http:// or https:// URL with a host"

// urlPattern also refuses whitespace. The API trims the url, so a trailing
// newline would make every apply see a changed url.
var (
	urlPattern   = regexp.MustCompile(`^https?://[^\s/]+(/\S*)?$`)
	urlValidator = stringvalidator.RegexMatches(urlPattern, urlMessage)
)

type ohdearProvider struct {
	version string
}

type providerModel struct {
	APIToken types.String `tfsdk:"api_token"`
	APIURL   types.String `tfsdk:"api_url"`
	TeamID   types.Int64  `tfsdk:"team_id"`
}

// providerData is what Configure hands to every resource.
type providerData struct {
	client *ohdear.Client
	teamID int64
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ohdearProvider{version: version}
	}
}

func (p *ohdearProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ohdear"
	resp.Version = p.version
}

func (p *ohdearProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_token": schema.StringAttribute{
				MarkdownDescription: "Oh Dear API token. If not set, uses the `OHDEAR_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"api_url": schema.StringAttribute{
				MarkdownDescription: "Oh Dear API URL. If not set, uses the `OHDEAR_API_URL` environment variable, " +
					"and then `https://ohdear.app`.",
				Optional:   true,
				Validators: []validator.String{urlValidator},
			},
			"team_id": schema.Int64Attribute{
				MarkdownDescription: "The team for monitors that set no `team_id`. If not set, uses the " +
					"`OHDEAR_TEAM_ID` environment variable.",
				Optional: true,
			},
		},
	}
}

func (p *ohdearProvider) Configure(
	ctx context.Context,
	req provider.ConfigureRequest,
	resp *provider.ConfigureResponse,
) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A setting taken from another resource is unknown until that resource
	// exists. The API client cannot be built without it.
	for attribute, unknown := range map[string]bool{
		"api_token": config.APIToken.IsUnknown(),
		"api_url":   config.APIURL.IsUnknown(),
		"team_id":   config.TeamID.IsUnknown(),
	} {
		if unknown {
			resp.Diagnostics.AddAttributeError(path.Root(attribute), "Unknown Oh Dear provider setting", fmt.Sprintf(
				"%s is only known after apply. Set it to a value that does not depend on another resource.", attribute))
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	token := stringOrEnv(config.APIToken, "OHDEAR_TOKEN", "")
	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_token"), "Missing Oh Dear API token",
			"Set api_token in the provider block, or the OHDEAR_TOKEN environment variable.")
	}

	teamID, err := int64OrEnv(config.TeamID, "OHDEAR_TEAM_ID")
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("team_id"), "Invalid team_id", err.Error())
	}

	if resp.Diagnostics.HasError() {
		return
	}

	apiURL := stringOrEnv(config.APIURL, "OHDEAR_API_URL", "https://ohdear.app")
	if !urlPattern.MatchString(apiURL) {
		resp.Diagnostics.AddAttributeError(path.Root("api_url"), "Invalid api_url", "OHDEAR_API_URL "+urlMessage+".")

		return
	}

	client := ohdear.NewClient(apiURL, token)
	client.SetUserAgent(fmt.Sprintf(
		"terraform-provider-ohdear/%s (https://github.com/ohdearapp/terraform-provider-ohdear)",
		p.version,
	))

	resp.ResourceData = &providerData{client: client, teamID: teamID}
}

func (p *ohdearProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newMonitorResource,
	}
}

func (p *ohdearProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func stringOrEnv(value types.String, env, fallback string) string {
	if !value.IsNull() {
		return value.ValueString()
	}

	if fromEnv := os.Getenv(env); fromEnv != "" {
		return fromEnv
	}

	return fallback
}

func int64OrEnv(value types.Int64, env string) (int64, error) {
	if !value.IsNull() {
		return value.ValueInt64(), nil
	}

	fromEnv := os.Getenv(env)
	if fromEnv == "" {
		return 0, nil
	}

	parsed, err := strconv.ParseInt(fromEnv, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s is not a number: %w", env, err)
	}

	return parsed, nil
}
