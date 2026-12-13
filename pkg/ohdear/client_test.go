package ohdear

import (
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetUserAgent(t *testing.T) {
	_, reset := mocklog()
	t.Cleanup(reset)
	t.Cleanup(httpmock.DeactivateAndReset)

	httpmock.RegisterResponder("GET", "https://ohdear.test/ping",
		func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "application/json", req.Header.Get("Accept"))
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
			assert.Equal(t, "user-agent/test", req.Header.Get("User-Agent"))

			return httpmock.NewStringResponse(200, ""), nil
		})

	client := NewClient("https://ohdear.test", "")
	httpmock.ActivateNonDefault(client.GetClient())

	client.SetUserAgent("user-agent/test")
	_, err := client.R().Get("/ping")
	require.NoError(t, err)
}

func TestDebugLogLeavesOutTheToken(t *testing.T) {
	out, reset := mocklog()
	t.Cleanup(reset)
	t.Cleanup(httpmock.DeactivateAndReset)

	httpmock.RegisterResponder("GET", "https://ohdear.test/ping",
		func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "Bearer secret-token", req.Header.Get("Authorization"))

			return httpmock.NewStringResponse(200, ""), nil
		})

	client := NewClient("https://ohdear.test", "secret-token")
	httpmock.ActivateNonDefault(client.GetClient())

	_, err := client.R().Get("/ping")
	require.NoError(t, err)
	assert.Contains(t, out.String(), "GET  /ping")
	assert.NotContains(t, out.String(), "secret-token")
}
