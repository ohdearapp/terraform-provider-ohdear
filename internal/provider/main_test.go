package provider

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/ohdearapp/terraform-provider-ohdear/internal/fakeohdear"
)

const fakeTeamID = 4242

var fakeAPI *fakeohdear.Server

// TestMain points every test at an in-memory fake of the Oh Dear API, so the
// acceptance tests never create monitors on ohdear.app.
func TestMain(m *testing.M) {
	fakeAPI = fakeohdear.New("fake-token", fakeTeamID)

	teamID = strconv.Itoa(fakeTeamID)
	os.Setenv("OHDEAR_API_URL", fakeAPI.URL)
	os.Setenv("OHDEAR_TOKEN", fakeAPI.Token)
	os.Setenv("OHDEAR_TEAM_ID", teamID)

	code := m.Run()

	fakeAPI.Close()

	if unexpected := fakeAPI.UnexpectedRequests(); len(unexpected) > 0 {
		fmt.Fprintf(os.Stderr, "the provider called endpoints the fake API does not implement: %v\n", unexpected)
		code = 1
	}

	os.Exit(code)
}
