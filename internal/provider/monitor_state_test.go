package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testMonitorResource(t *testing.T) (*monitorResource, tfsdk.State) {
	t.Helper()

	r := &monitorResource{data: &providerData{client: testClient, teamID: fakeTeamID}}

	var schemaResp resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	return r, tfsdk.State{Schema: schemaResp.Schema}
}

func readMonitorState(t *testing.T, id string, team int64) *resource.ReadResponse {
	t.Helper()

	r, state := testMonitorResource(t)
	diags := state.Set(t.Context(), monitorModel{
		ID:     types.StringValue(id),
		URL:    types.StringValue("https://example.com"),
		TeamID: types.Int64Value(team),
		Checks: []checksModel{},
	})
	require.False(t, diags.HasError())

	resp := &resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, resp)

	return resp
}

func TestReadForgetsAMonitorTheTokenCouldSee(t *testing.T) {
	resp := readMonitorState(t, "999999", fakeTeamID)

	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	assert.True(t, resp.State.Raw.IsNull())
}

func TestReadKeepsAMonitorInATeamTheTokenCannotAccess(t *testing.T) {
	resp := readMonitorState(t, "999999", 1)

	require.True(t, resp.Diagnostics.HasError())
	assert.False(t, resp.State.Raw.IsNull())
}

func TestMoveStateTurnsAnOhdearSiteIntoAMonitor(t *testing.T) {
	// OpenTofu 1.10 up to 1.12.3 sends only the provider's local name.
	for _, address := range []string{"registry.terraform.io/ohdearapp/ohdear", "ohdear"} {
		testMoveState(t, address)
	}
}

func testMoveState(t *testing.T, address string) {
	t.Helper()

	r, state := testMonitorResource(t)

	req := resource.MoveStateRequest{
		SourceTypeName:        "ohdear_site",
		SourceProviderAddress: address,
		SourceRawState: &tfprotov6.RawState{JSON: []byte(`{
			"id": "12", "url": "https://example.com", "team_id": 4242,
			"checks": [{"uptime": true, "broken_links": false, "certificate_health": true,
				"certificate_transparency": false, "mixed_content": true, "performance": true, "dns": false}]
		}`)},
	}
	resp := &resource.MoveStateResponse{TargetState: state}

	r.MoveState(t.Context())[0].StateMover(t.Context(), req, resp)
	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)

	var moved monitorModel
	require.False(t, resp.TargetState.Get(t.Context(), &moved).HasError())
	assert.Equal(t, "12", moved.ID.ValueString())
	assert.Equal(t, int64(4242), moved.TeamID.ValueInt64())
	assert.True(t, moved.Checks[0].MixedContent.ValueBool())
	assert.False(t, moved.Checks[0].BrokenLinks.ValueBool())
}
